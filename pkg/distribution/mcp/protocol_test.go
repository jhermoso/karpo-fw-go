package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jhermoso/karpo-fw-go/pkg/application"
	"github.com/jhermoso/karpo-fw-go/pkg/log"
)

// capture es un log.Logger que guarda las líneas de error.
type capture struct {
	mu    sync.Mutex
	lines []string
}

func (c *capture) Debug(string, ...any) {}
func (c *capture) Info(string, ...any)  {}
func (c *capture) Warn(string, ...any)  {}
func (c *capture) Error(msg string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	raw, _ := json.Marshal(args)
	c.lines = append(c.lines, msg+" "+string(raw))
}
func (c *capture) With(...any) log.Logger                 { return c }
func (c *capture) WithContext(context.Context) log.Logger { return c }

type reply struct {
	status int
	header http.Header
	raw    string
	ID     json.RawMessage `json:"id"`
	Result map[string]any  `json:"result"`
	Error  *struct {
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	} `json:"error"`
}

func post(t *testing.T, h http.Handler, body string, headers ...string) reply {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	return do(t, h, req)
}

func do(t *testing.T, h http.Handler, req *http.Request) reply {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(application.WithCorrelationID(req.Context(), "corr-1")))
	r := reply{status: rec.Code, header: rec.Header(), raw: rec.Body.String()}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
			t.Fatalf("response is not JSON: %q", rec.Body.String())
		}
	}
	return r
}

func (r reply) code() int {
	if r.Error == nil {
		return 0
	}
	return r.Error.Code
}

// meta es el _meta que la era sin estado exige en toda petición.
const meta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

func modern(method string, extra ...string) []string {
	return append([]string{HeaderProtocolVersion, Version20260728, HeaderMethod, method}, extra...)
}

func testHandler(t *testing.T, o Options) (http.Handler, *capture) {
	t.Helper()
	echo := object(map[string]any{"text": map[string]any{"type": "string"}}, "text")
	reg, err := NewRegistry(
		Tool{Name: "zeta_delete", Title: "Delete", Description: "deletes", InputSchema: object(nil), Destructive: true,
			Handler: func(context.Context, Call) (Result, error) { return Result{}, nil }},
		Tool{Name: "echo", Description: "echoes", InputSchema: echo, ReadOnly: true, Destructive: true,
			Handler: func(_ context.Context, c Call) (Result, error) {
				var text string
				_ = json.Unmarshal(c.Arguments["text"], &text)
				return Result{Structured: map[string]any{"text": text, "language": c.Header.Get("Accept-Language")}}, nil
			}},
		Tool{Name: "fails", Description: "fails", InputSchema: object(nil),
			Handler: func(context.Context, Call) (Result, error) { return Result{}, errors.New("secret database password") }},
		Tool{Name: "panics", Description: "panics", InputSchema: object(nil),
			Handler: func(context.Context, Call) (Result, error) { panic("secret panic detail") }},
		Tool{Name: "aborts", Description: "aborts", InputSchema: object(nil),
			Handler: func(context.Context, Call) (Result, error) { panic(http.ErrAbortHandler) }},
		Tool{Name: "says", Description: "says", InputSchema: object(nil),
			Handler: func(context.Context, Call) (Result, error) {
				return Result{Text: "not found", IsError: true, Structured: map[string]any{"status": 404}}, nil
			}},
		Tool{Name: "unencodable", Description: "returns what JSON cannot carry", InputSchema: object(map[string]any{"text": map[string]any{"type": "boolean"}}),
			Handler: func(_ context.Context, c Call) (Result, error) {
				res := Result{Structured: map[string]any{"c": make(chan int)}}
				if c.Arguments["text"] != nil {
					res.Text = "said"
				}
				return res, nil
			}},
	)
	if err != nil {
		t.Fatal(err)
	}
	logger := &capture{}
	o.Logger = logger
	if o.ServerName == "" {
		o.ServerName, o.ServerVersion = "test-server", "1.2.3"
	}
	return NewHandler(reg, o), logger
}

func TestHandler_MethodOriginAuthOrder(t *testing.T) {
	authCalls := 0
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authCalls++
			if r.Header.Get("Authorization") == "" {
				w.Header().Set("WWW-Authenticate", "Bearer")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	h, _ := testHandler(t, Options{Auth: auth, AllowedOrigins: []string{"https://ok.example"}, MaxBody: 64})

	for _, method := range []string{http.MethodGet, http.MethodDelete, http.MethodPut, http.MethodOptions, "BREW"} {
		r := do(t, h, httptest.NewRequest(method, "/mcp", nil))
		if r.status != http.StatusMethodNotAllowed || r.header.Get("Allow") != "POST" {
			t.Errorf("%s without token: status %d, Allow %q; want 405 with Allow: POST", method, r.status, r.header.Get("Allow"))
		}
	}
	// Un GET con un Origin prohibido sigue siendo 405: el método va antes.
	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("Origin", "https://evil.example")
	if r := do(t, h, req); r.status != http.StatusMethodNotAllowed {
		t.Errorf("GET with a bad origin: status %d, want 405", r.status)
	}
	if authCalls != 0 {
		t.Fatalf("auth ran %d times before the method check", authCalls)
	}

	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	// Origin fuera de la lista: 403 antes de autenticar, con o sin token.
	if r := post(t, h, ping, "Origin", "https://evil.example", "Authorization", "Bearer x"); r.status != http.StatusForbidden {
		t.Errorf("bad origin: status %d, want 403", r.status)
	}
	if authCalls != 0 {
		t.Fatalf("auth ran before the origin check")
	}
	// Origin admitido o ausente: decide la autenticación.
	if r := post(t, h, ping, "Origin", "https://ok.example"); r.status != http.StatusUnauthorized || r.header.Get("WWW-Authenticate") == "" {
		t.Errorf("allowed origin without token: status %d, want 401 with a challenge", r.status)
	}
	if r := post(t, h, ping); r.status != http.StatusUnauthorized {
		t.Errorf("no origin, no token: status %d, want 401", r.status)
	}
	if r := post(t, h, ping, "Origin", "https://ok.example", "Authorization", "Bearer x"); r.status != http.StatusOK || r.Result == nil {
		t.Errorf("allowed origin with token: status %d %s", r.status, r.raw)
	}
	// El tope de cuerpo va después de autenticar: sin token, un cuerpo enorme es 401.
	big := `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":"` + strings.Repeat("x", 100) + `"}}`
	if r := post(t, h, big); r.status != http.StatusUnauthorized {
		t.Errorf("large body without token: status %d, want 401", r.status)
	}
	if r := post(t, h, big, "Authorization", "Bearer x"); r.status != http.StatusRequestEntityTooLarge {
		t.Errorf("large body with token: status %d, want 413", r.status)
	}
}

func TestHandler_EmptyAllowListRejectsAnyOrigin(t *testing.T) {
	h, _ := testHandler(t, Options{})
	if r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"ping"}`, "Origin", "https://any.example"); r.status != http.StatusForbidden {
		t.Fatalf("status %d, want 403", r.status)
	}
}

func TestHandler_DefaultBodyLimit(t *testing.T) {
	h, _ := testHandler(t, Options{})
	pad := func(n int) string {
		head := `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":"`
		return head + strings.Repeat("x", n-len(head)-3) + `"}}`
	}
	if r := post(t, h, pad(DefaultMaxBody)); r.status != http.StatusOK {
		t.Errorf("a body of exactly 1 MiB: status %d, want 200", r.status)
	}
	if r := post(t, h, pad(DefaultMaxBody+1)); r.status != http.StatusRequestEntityTooLarge {
		t.Errorf("a body of 1 MiB + 1: status %d, want 413", r.status)
	}
}

func TestHandler_JSONRPCEnvelope(t *testing.T) {
	h, _ := testHandler(t, Options{})
	cases := []struct {
		name   string
		body   string
		status int
		code   int
	}{
		{"malformed JSON", `{"jsonrpc":`, 400, CodeParseError},
		{"empty body", ``, 400, CodeParseError},
		{"batch", `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`, 400, CodeInvalidRequest},
		{"batch after spaces", "  \n[]", 400, CodeInvalidRequest},
		{"not an object", `"ping"`, 400, CodeInvalidRequest},
		{"wrong field type", `{"jsonrpc":"2.0","id":1,"method":7}`, 400, CodeInvalidRequest},
		{"wrong jsonrpc", `{"jsonrpc":"1.0","id":1,"method":"ping"}`, 400, CodeInvalidRequest},
		{"no method", `{"jsonrpc":"2.0","id":1}`, 400, CodeInvalidRequest},
		{"null id", `{"jsonrpc":"2.0","id":null,"method":"ping"}`, 400, CodeInvalidRequest},
		{"object id", `{"jsonrpc":"2.0","id":{},"method":"ping"}`, 400, CodeInvalidRequest},
		{"boolean id", `{"jsonrpc":"2.0","id":true,"method":"ping"}`, 400, CodeInvalidRequest},
		{"params is a list", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":[]}`, 400, CodeInvalidParams},
		{"_meta is a string", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":"x"}}`, 400, CodeInvalidParams},
		{"_meta version is a number", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":7}}}`, 400, CodeInvalidParams},
	}
	for _, tc := range cases {
		r := post(t, h, tc.body)
		if r.status != tc.status || r.code() != tc.code {
			t.Errorf("%s: status %d code %d, want %d %d (%s)", tc.name, r.status, r.code(), tc.status, tc.code, r.raw)
		}
		if got := r.header.Get("Content-Type"); got != "application/json" {
			t.Errorf("%s: Content-Type %q", tc.name, got)
		}
		if tc.code != CodeInvalidParams && string(r.ID) != "null" {
			t.Errorf("%s: id %s, want null", tc.name, r.ID)
		}
	}
	// El id vuelve tal cual: texto, número, negativo.
	for _, id := range []string{`"abc"`, `42`, `-7`, `0`, `9`} {
		r := post(t, h, `{"jsonrpc":"2.0","id":`+id+`,"method":"ping"}`)
		if r.status != 200 || string(r.ID) != id || r.Result == nil {
			t.Errorf("id %s: status %d id %s", id, r.status, r.ID)
		}
		if r.header.Get("Mcp-Session-Id") != "" || r.header.Get("Content-Type") != "application/json" {
			t.Errorf("id %s: headers %v", id, r.header)
		}
	}
	// params null es lo mismo que sin params.
	if r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"ping","params":null}`); r.status != 200 || r.Result == nil {
		t.Errorf("null params: %d %s", r.status, r.raw)
	}
}

func TestHandler_NotificationIsAcceptedWithoutBody(t *testing.T) {
	h, _ := testHandler(t, Options{})
	for _, body := range []string{
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"notifications/whatever","params":{}}`,
	} {
		r := post(t, h, body)
		if r.status != http.StatusAccepted || r.raw != "" {
			t.Errorf("%s: status %d body %q, want 202 without body", body, r.status, r.raw)
		}
	}
}

// Las cinco combinaciones de la regla de versión.
func TestHandler_VersionRule(t *testing.T) {
	h, _ := testHandler(t, Options{})

	// 1 y 2: initialize con versión hablada (la devuelve) y sin hablar (la más reciente de la era); nunca error.
	for requested, want := range map[string]string{
		Version20250618: Version20250618,
		Version20251125: Version20251125,
		Version20260728: Version20251125,
		"2027-01-01":    Version20251125,
		"2024-11-05":    Version20251125,
		"":              Version20251125,
	} {
		r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"`+requested+`","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`)
		if r.status != 200 || r.Error != nil || r.Result["protocolVersion"] != want {
			t.Errorf("initialize %q: status %d result %v, want version %s", requested, r.status, r.raw, want)
		}
	}
	// initialize no mira la cabecera, y sin params tampoco es error.
	r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`, HeaderProtocolVersion, "1999-01-01")
	if r.status != 200 || r.Result["protocolVersion"] != Version20251125 {
		t.Errorf("initialize without params: %d %s", r.status, r.raw)
	}
	wantCaps := map[string]any{"tools": map[string]any{}}
	wantInfo := map[string]any{"name": "test-server", "version": "1.2.3"}
	if !reflect.DeepEqual(r.Result["capabilities"], wantCaps) || !reflect.DeepEqual(r.Result["serverInfo"], wantInfo) {
		t.Errorf("initialize result: %s", r.raw)
	}

	list := `{"jsonrpc":"2.0","id":"a","method":"tools/list"}`
	// 3: otro método sin versión: era de saludo.
	if r := post(t, h, list); r.status != 200 || r.Result["tools"] == nil || r.Result["resultType"] != nil {
		t.Errorf("no version: %d %s", r.status, r.raw)
	}
	// 4: con versión hablada: su era.
	for _, v := range []string{Version20250618, Version20251125} {
		if r := post(t, h, list, HeaderProtocolVersion, v); r.status != 200 || r.Result["tools"] == nil || r.Result["resultType"] != nil {
			t.Errorf("%s: %d %s", v, r.status, r.raw)
		}
	}
	modernList := `{"jsonrpc":"2.0","id":"a","method":"tools/list","params":{` + meta + `}}`
	if r := post(t, h, modernList, modern("tools/list")...); r.status != 200 || r.Result["resultType"] != "complete" {
		t.Errorf("modern: %d %s", r.status, r.raw)
	}
	// La versión sólo en _meta decide la era sin estado, y esa era exige la cabecera: -32020.
	for _, headers := range [][]string{nil, {HeaderMethod, "tools/list"}} {
		r := post(t, h, modernList, headers...)
		if r.status != 400 || r.code() != CodeHeaderMismatch ||
			r.Error.Message != `Header mismatch: MCP-Protocol-Version header is required and must be "2026-07-28"` {
			t.Errorf("version only in _meta (%v): %d %s", headers, r.status, r.raw)
		}
	}
	// 5: con una versión que no se habla: 400, -32022, las versiones habladas y el id de la petición.
	for _, v := range []string{"2027-01-01", "2024-11-05", "2025-03-26", "bogus"} {
		r := post(t, h, list, HeaderProtocolVersion, v)
		if r.status != 400 || r.code() != CodeUnsupportedVersion || string(r.ID) != `"a"` {
			t.Errorf("%s: status %d code %d id %s", v, r.status, r.code(), r.ID)
			continue
		}
		want := []any{Version20260728, Version20251125, Version20250618}
		if !reflect.DeepEqual(r.Error.Data["supported"], want) || r.Error.Data["requested"] != v {
			t.Errorf("%s: data %v", v, r.Error.Data)
		}
	}
	// Una versión no hablada sólo en _meta también es -32022.
	r = post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2030-01-01"}}}`)
	if r.status != 400 || r.code() != CodeUnsupportedVersion || r.Error.Data["requested"] != "2030-01-01" {
		t.Errorf("unsupported version in _meta: %d %s", r.status, r.raw)
	}
	// Cabecera y _meta que no coinciden: -32020.
	r = post(t, h, modernList, HeaderProtocolVersion, Version20251125)
	if r.status != 400 || r.code() != CodeHeaderMismatch {
		t.Errorf("header and _meta disagree: %d %s", r.status, r.raw)
	}
}

func TestHandler_LegacyEra(t *testing.T) {
	h, _ := testHandler(t, Options{})
	if r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"ping"}`); r.status != 200 || r.Result == nil || len(r.Result) != 0 {
		t.Errorf("ping: %d %s", r.status, r.raw)
	}
	// Método desconocido (también los de la otra era): -32601 con 200.
	for _, m := range []string{"server/discover", "resources/list", "nope"} {
		r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"`+m+`"}`, HeaderProtocolVersion, Version20251125)
		if r.status != 200 || r.code() != CodeMethodNotFound {
			t.Errorf("%s: status %d code %d", m, r.status, r.code())
		}
	}
	// Herramienta desconocida y params que no son {name, arguments}: -32602 con 200.
	for name, params := range map[string]string{
		"unknown tool":      `{"name":"nope"}`,
		"no name":           `{"arguments":{}}`,
		"name is a number":  `{"name":7}`,
		"empty name":        `{"name":""}`,
		"arguments a list":  `{"name":"echo","arguments":[]}`,
		"arguments null":    `{"name":"echo","arguments":null}`,
		"arguments a text":  `{"name":"echo","arguments":"x"}`,
		"arguments garbage": `{"name":"echo","arguments":{"a":1}}`,
	} {
		r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":`+params+`}`)
		if name == "arguments garbage" { // un objeto bien formado pasa al validador: isError, no -32602
			if r.status != 200 || r.Error != nil || r.Result["isError"] != true {
				t.Errorf("%s: %d %s", name, r.status, r.raw)
			}
			continue
		}
		if r.status != 200 || r.code() != CodeInvalidParams {
			t.Errorf("%s: status %d code %d (%s)", name, r.status, r.code(), r.raw)
		}
	}
	if r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call"}`); r.code() != CodeInvalidParams {
		t.Errorf("tools/call without params: %s", r.raw)
	}
}

func TestHandler_ToolsList(t *testing.T) {
	h, _ := testHandler(t, Options{})
	r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools, _ := r.Result["tools"].([]any)
	var names []string
	byName := map[string]map[string]any{}
	for _, raw := range tools {
		tl := raw.(map[string]any)
		names = append(names, tl["name"].(string))
		byName[tl["name"].(string)] = tl
	}
	if want := []string{"aborts", "echo", "fails", "panics", "says", "unencodable", "zeta_delete"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("names %v, want %v (sorted, complete)", names, want)
	}
	if r.Result["nextCursor"] != nil {
		t.Error("the list is never paginated")
	}
	echo := byName["echo"]
	if echo["description"] != "echoes" || echo["title"] != nil {
		t.Errorf("echo: %v", echo)
	}
	// Sólo lectura: sin destructiveHint aunque la herramienta lo diga; nunca idempotentHint.
	if want := map[string]any{"readOnlyHint": true, "openWorldHint": false}; !reflect.DeepEqual(echo["annotations"], want) {
		t.Errorf("echo annotations %v, want %v", echo["annotations"], want)
	}
	wantSchema := map[string]any{"type": "object", "additionalProperties": false, "required": []any{"text"},
		"properties": map[string]any{"text": map[string]any{"type": "string"}}}
	if !reflect.DeepEqual(echo["inputSchema"], wantSchema) {
		t.Errorf("echo schema %v", echo["inputSchema"])
	}
	del := byName["zeta_delete"]
	if want := map[string]any{"readOnlyHint": false, "destructiveHint": true, "openWorldHint": false}; !reflect.DeepEqual(del["annotations"], want) || del["title"] != "Delete" {
		t.Errorf("zeta_delete: %v", del)
	}
	if want := map[string]any{"readOnlyHint": false, "destructiveHint": false, "openWorldHint": false}; !reflect.DeepEqual(byName["fails"]["annotations"], want) {
		t.Errorf("fails annotations %v", byName["fails"]["annotations"])
	}
}

func TestHandler_EmptyRegistryListsNoTools(t *testing.T) {
	for _, h := range []http.Handler{NewHandler(nil, Options{}), func() http.Handler { r, _ := NewRegistry(); return NewHandler(r, Options{}) }()} {
		r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
		if !strings.Contains(r.raw, `"tools":[]`) {
			t.Errorf("want an empty list, got %s", r.raw)
		}
	}
}

func TestRegistry_Names(t *testing.T) {
	reg, err := NewRegistry(tool("b", object(nil)), tool("a", object(nil)))
	if err != nil {
		t.Fatal(err)
	}
	if got := reg.Names(); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("names %v", got)
	}
}

func TestRegistry_SchemaIsFrozenAtRegistration(t *testing.T) {
	schema := object(map[string]any{"a": map[string]any{"type": "string"}})
	reg, err := NewRegistry(tool("t", schema))
	if err != nil {
		t.Fatal(err)
	}
	schema["properties"].(map[string]any)["b"] = map[string]any{"type": "string"}
	r := post(t, NewHandler(reg, Options{}), `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if strings.Contains(r.raw, `"b"`) {
		t.Fatalf("the published schema changed after registration: %s", r.raw)
	}
}

func call(name, args string) string {
	return `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
}

func text(t *testing.T, r reply) string {
	t.Helper()
	content, _ := r.Result["content"].([]any)
	if len(content) != 1 {
		t.Fatalf("want one content block: %s", r.raw)
	}
	block := content[0].(map[string]any)
	if block["type"] != "text" {
		t.Fatalf("want a text block: %s", r.raw)
	}
	return block["text"].(string)
}

func TestHandler_ToolsCall(t *testing.T) {
	h, logger := testHandler(t, Options{})

	// Resultado correcto: isError false, structuredContent y el mismo JSON en el bloque de texto.
	r := post(t, h, call("echo", `{"text":"hola"}`), "Accept-Language", "es")
	want := map[string]any{"text": "hola", "language": "es"}
	if r.status != 200 || r.Result["isError"] != false || !reflect.DeepEqual(r.Result["structuredContent"], want) {
		t.Fatalf("echo: %d %s", r.status, r.raw)
	}
	var fromText map[string]any
	if err := json.Unmarshal([]byte(text(t, r)), &fromText); err != nil || !reflect.DeepEqual(fromText, want) {
		t.Errorf("the text block must carry the same JSON: %q", text(t, r))
	}
	if r.Result["resultType"] != nil {
		t.Errorf("the handshake era has no resultType: %s", r.raw)
	}

	// Sin argumentos y resultado vacío: structuredContent es {} (nunca null).
	r = post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"zeta_delete"}}`)
	if !strings.Contains(r.raw, `"structuredContent":{}`) || text(t, r) != "{}" || r.Result["isError"] != false {
		t.Errorf("empty result: %s", r.raw)
	}

	// Argumentos que no cumplen el esquema: isError con ruta y motivo, no error JSON-RPC.
	r = post(t, h, call("echo", `{"extra":1}`))
	if r.status != 200 || r.Error != nil || r.Result["isError"] != true {
		t.Fatalf("invalid arguments: %s", r.raw)
	}
	if got := text(t, r); got != "Invalid arguments: extra: unknown; text: required" {
		t.Errorf("text %q", got)
	}
	wantErrs := map[string]any{"errors": []any{
		map[string]any{"path": "extra", "reason": "unknown"}, map[string]any{"path": "text", "reason": "required"}}}
	if !reflect.DeepEqual(r.Result["structuredContent"], wantErrs) {
		t.Errorf("structured %v", r.Result["structuredContent"])
	}

	// Lo que la herramienta dice se respeta: texto propio e isError.
	r = post(t, h, call("says", `{}`))
	if text(t, r) != "not found" || r.Result["isError"] != true || !reflect.DeepEqual(r.Result["structuredContent"], map[string]any{"status": float64(404)}) {
		t.Errorf("says: %s", r.raw)
	}

	// Error o pánico: isError sin detalles internos, con la correlación, y el error en el log.
	for _, name := range []string{"fails", "panics"} {
		r = post(t, h, call(name, `{}`))
		if r.status != 200 || r.Error != nil || r.Result["isError"] != true {
			t.Fatalf("%s: %s", name, r.raw)
		}
		if strings.Contains(r.raw, "secret") {
			t.Errorf("%s leaks internal detail: %s", name, r.raw)
		}
		if got := text(t, r); got != "Internal error. Correlation ID: corr-1" {
			t.Errorf("%s: text %q", name, got)
		}
		if !reflect.DeepEqual(r.Result["structuredContent"], map[string]any{"correlationId": "corr-1"}) {
			t.Errorf("%s: structured %v", name, r.Result["structuredContent"])
		}
	}
	logger.mu.Lock()
	lines := strings.Join(logger.lines, "\n")
	count := len(logger.lines)
	logger.mu.Unlock()
	if count != 2 || !strings.Contains(lines, "secret database password") || !strings.Contains(lines, "panic: secret panic detail") ||
		!strings.Contains(lines, `"tool","fails"`) || !strings.Contains(lines, `"correlation_id","corr-1"`) {
		t.Errorf("log lines: %s", lines)
	}

	// Un structuredContent que no se puede codificar no rompe la respuesta.
	r = post(t, h, call("unencodable", `{}`))
	if r.status != 200 || !strings.Contains(r.raw, `"structuredContent":{}`) || text(t, r) != "{}" {
		t.Errorf("unencodable: %d %s", r.status, r.raw)
	}
	r = post(t, h, call("unencodable", `{"text":true}`))
	if r.status != 200 || !strings.Contains(r.raw, `"structuredContent":{}`) || text(t, r) != "said" {
		t.Errorf("unencodable with text: %d %s", r.status, r.raw)
	}
}

func TestHandler_AbortIsNotSwallowed(t *testing.T) {
	h, logger := testHandler(t, Options{})
	defer func() {
		if p := recover(); p != http.ErrAbortHandler { //nolint:errorlint // identity
			t.Fatalf("recovered %v, want http.ErrAbortHandler", p)
		}
		if len(logger.lines) != 0 {
			t.Errorf("an abort is not a tool failure: %v", logger.lines)
		}
	}()
	post(t, h, call("aborts", `{}`))
	t.Fatal("the abort must propagate")
}

func TestHandler_CallHeaderIsACopy(t *testing.T) {
	reg, _ := NewRegistry(Tool{Name: "t", Description: "d", InputSchema: object(nil),
		Handler: func(_ context.Context, c Call) (Result, error) {
			c.Header.Set("X-Seen", "changed")
			return Result{}, nil
		}})
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(call("t", `{}`)))
	req.Header.Set("X-Seen", "original")
	NewHandler(reg, Options{}).ServeHTTP(httptest.NewRecorder(), req)
	if got := req.Header.Get("X-Seen"); got != "original" {
		t.Fatalf("the tool changed the request header: %q", got)
	}
}

func TestHandler_NilLoggerFallsBackToDefault(t *testing.T) {
	reg, _ := NewRegistry(Tool{Name: "t", Description: "d", InputSchema: object(nil),
		Handler: func(context.Context, Call) (Result, error) { return Result{}, errors.New("boom") }})
	r := post(t, NewHandler(reg, Options{}), call("t", `{}`))
	if r.Result["isError"] != true {
		t.Fatalf("got %s", r.raw)
	}
}

func TestHandler_StatelessEra(t *testing.T) {
	h, _ := testHandler(t, Options{})
	serverInfo := map[string]any{metaServerInfo: map[string]any{"name": "test-server", "version": "1.2.3"}}

	// server/discover
	r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{`+meta+`}}`, modern("server/discover")...)
	want := map[string]any{
		"resultType":        "complete",
		"supportedVersions": []any{Version20260728, Version20251125, Version20250618},
		"capabilities":      map[string]any{"tools": map[string]any{}},
		"ttlMs":             float64(300000),
		"cacheScope":        "public",
		"_meta":             serverInfo,
	}
	if r.status != 200 || !reflect.DeepEqual(r.Result, want) {
		t.Errorf("discover: %d %s", r.status, r.raw)
	}

	// tools/list
	r = post(t, h, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+meta+`}}`, modern("tools/list")...)
	if r.status != 200 || r.Result["resultType"] != "complete" || r.Result["ttlMs"] != float64(300000) ||
		r.Result["cacheScope"] != "public" || len(r.Result["tools"].([]any)) != 7 || !reflect.DeepEqual(r.Result["_meta"], serverInfo) {
		t.Errorf("tools/list: %d %s", r.status, r.raw)
	}

	// tools/call
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"text":"x"},` + meta + `}}`
	r = post(t, h, body, modern("tools/call", HeaderName, "echo")...)
	if r.status != 200 || r.Result["resultType"] != "complete" || r.Result["isError"] != false ||
		r.Result["ttlMs"] != nil || r.Result["cacheScope"] != nil || !reflect.DeepEqual(r.Result["_meta"], serverInfo) {
		t.Errorf("tools/call: %d %s", r.status, r.raw)
	}
	// Mcp-Name en base64, como pide el transporte para lo que no es ASCII.
	r = post(t, h, body, modern("tools/call", HeaderName, "=?base64?ZWNobw==?=")...)
	if r.status != 200 || r.Result["isError"] != false {
		t.Errorf("base64 Mcp-Name: %d %s", r.status, r.raw)
	}
	// Argumentos inválidos: isError con 200 y resultType.
	bad := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{},` + meta + `}}`
	r = post(t, h, bad, modern("tools/call", HeaderName, "echo")...)
	if r.status != 200 || r.Result["isError"] != true || r.Result["resultType"] != "complete" {
		t.Errorf("invalid arguments: %d %s", r.status, r.raw)
	}

	errs := []struct {
		name    string
		body    string
		headers []string
		status  int
		code    int
	}{
		{"Mcp-Method missing", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + meta + `}}`,
			[]string{HeaderProtocolVersion, Version20260728}, 400, CodeHeaderMismatch},
		{"Mcp-Method differs", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + meta + `}}`,
			modern("tools/call"), 400, CodeHeaderMismatch},
		{"Mcp-Name missing", body, modern("tools/call"), 400, CodeHeaderMismatch},
		{"Mcp-Name differs", body, modern("tools/call", HeaderName, "says"), 400, CodeHeaderMismatch},
		{"Mcp-Name differs in case", body, modern("tools/call", HeaderName, "Echo"), 400, CodeHeaderMismatch},
		{"Mcp-Name with broken base64", body, modern("tools/call", HeaderName, "=?base64?!!!?="), 400, CodeHeaderMismatch},
		{"no _meta", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, modern("tools/list"), 400, CodeInvalidParams},
		{"_meta without version", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/clientCapabilities":{}}}}`,
			modern("tools/list"), 400, CodeInvalidParams},
		{"_meta without client capabilities", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`,
			modern("tools/list"), 400, CodeInvalidParams},
		{"null client capabilities", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":null}}}`,
			modern("tools/list"), 400, CodeInvalidParams},
		{"client capabilities that are not an object", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":"x"}}}`,
			modern("tools/list"), 400, CodeInvalidParams},
		{"unknown method without _meta", `{"jsonrpc":"2.0","id":1,"method":"resources/list"}`, modern("resources/list"), 404, CodeMethodNotFound},
		{"unknown method without Mcp-Method", `{"jsonrpc":"2.0","id":1,"method":"resources/list"}`,
			[]string{HeaderProtocolVersion, Version20260728}, 400, CodeHeaderMismatch},
		{"unknown method", `{"jsonrpc":"2.0","id":1,"method":"resources/list","params":{` + meta + `}}`, modern("resources/list"), 404, CodeMethodNotFound},
		{"ping is gone", `{"jsonrpc":"2.0","id":1,"method":"ping","params":{` + meta + `}}`, modern("ping"), 404, CodeMethodNotFound},
		{"unknown tool", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"nope",` + meta + `}}`,
			modern("tools/call", HeaderName, "nope"), 400, CodeInvalidParams},
		{"no tool name", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{` + meta + `}}`, modern("tools/call"), 400, CodeInvalidParams},
		{"arguments a list", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":[],` + meta + `}}`,
			modern("tools/call", HeaderName, "echo"), 400, CodeInvalidParams},
	}
	for _, tc := range errs {
		r := post(t, h, tc.body, tc.headers...)
		if r.status != tc.status || r.code() != tc.code || string(r.ID) != "1" {
			t.Errorf("%s: status %d code %d id %s, want %d %d (%s)", tc.name, r.status, r.code(), r.ID, tc.status, tc.code, r.raw)
		}
	}
	// El mensaje de -32020 dice qué cabecera y qué valores.
	r = post(t, h, body, modern("tools/call", HeaderName, "says")...)
	if r.Error == nil || r.Error.Message != `Header mismatch: Mcp-Name header value "says" does not match body value "echo"` {
		t.Errorf("message: %s", r.raw)
	}
	r = post(t, h, body, modern("tools/call")...)
	if r.Error == nil || r.Error.Message != `Header mismatch: Mcp-Name header is required and must be "echo"` {
		t.Errorf("message: %s", r.raw)
	}
}

func TestHandler_CacheScopeAndTTL(t *testing.T) {
	pass := func(next http.Handler) http.Handler { return next }
	h, _ := testHandler(t, Options{Auth: pass, ListTTL: 90 * time.Second})
	for _, m := range []string{"server/discover", "tools/list"} {
		r := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"`+m+`","params":{`+meta+`}}`, modern(m)...)
		if r.Result["cacheScope"] != "private" || r.Result["ttlMs"] != float64(90000) {
			t.Errorf("%s: %s", m, r.raw)
		}
	}
}

func TestHeaderValue(t *testing.T) {
	for in, want := range map[string]string{
		"echo":                 "echo",
		"  echo ":              "echo",
		"=?base64?ZWNobw==?=":  "echo",
		"=?base64??=":          "",
		"=?base64?=":           "=?base64?=",
		"=?base64?ZWNobw==":    "=?base64?ZWNobw==",
		"=?base64?not base?=":  "=?base64?not base?=",
		"x=?base64?ZWNobw==?=": "x=?base64?ZWNobw==?=",
	} {
		if got := headerValue(in); got != want {
			t.Errorf("headerValue(%q) = %q, want %q", in, got, want)
		}
	}
}
