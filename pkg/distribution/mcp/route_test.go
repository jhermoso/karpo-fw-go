package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/jhermoso/karpo-fw-go/pkg/application"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution/mcp"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
	"github.com/jhermoso/karpo-fw-go/pkg/log"
)

// seen es lo que la ruta de prueba vio de la petición en memoria.
type seen struct {
	method, path, rawQuery, body, uri string
	query                             map[string][]string
	header                            http.Header
	correlation                       string
	id                                string
}

type ctxKey struct{}

func testMux(last *seen) *http.ServeMux {
	record := func(r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*last = seen{method: r.Method, path: r.URL.Path, rawQuery: r.URL.RawQuery, body: string(body), uri: r.RequestURI,
			query: r.URL.Query(), header: r.Header.Clone(), correlation: application.CorrelationID(r.Context()),
			id: r.PathValue("id")}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/carriers", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		distribution.WriteJSON(w, http.StatusOK, []map[string]any{{"id": "1"}, {"id": "2"}})
	})
	mux.HandleFunc("GET /api/carriers/{id}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		if r.PathValue("id") == "missing" {
			distribution.WriteError(w, r, domain.ErrNotFound)
			return
		}
		distribution.WriteJSON(w, http.StatusOK, map[string]any{"id": r.PathValue("id"), "who": r.Context().Value(ctxKey{})})
	})
	mux.HandleFunc("POST /api/carriers", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		distribution.WriteJSON(w, http.StatusCreated, map[string]any{"id": "new"})
	})
	mux.HandleFunc("PUT /api/carriers/{id}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/accepted", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		distribution.WriteJSON(w, http.StatusAccepted, map[string]any{"pending": true})
	})
	mux.HandleFunc("GET /api/scalar", func(w http.ResponseWriter, _ *http.Request) { distribution.WriteJSON(w, 200, 7) })
	mux.HandleFunc("GET /api/silent", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /api/early", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusEarlyHints)
		w.WriteHeader(http.StatusOK)
		w.WriteHeader(http.StatusTeapot) // el segundo estado final no cuenta
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("GET /api/text", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hello")) })
	mux.HandleFunc("GET /api/conflict", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte("  plain conflict\n"))
	})
	mux.HandleFunc("GET /api/gone", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) })
	mux.HandleFunc("GET /api/broken", func(w http.ResponseWriter, r *http.Request) {
		distribution.WriteError(w, r, errors.New("secret cause"))
	})
	mux.HandleFunc("GET /api/moved", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	})
	mux.HandleFunc("GET /api/huge", func(w http.ResponseWriter, _ *http.Request) {
		chunk := []byte(`"` + strings.Repeat("x", 1<<20-2) + `"`)
		for i := 0; i < 9; i++ {
			_, _ = w.Write(chunk)
		}
	})
	mux.HandleFunc("GET /api/limit", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`"` + strings.Repeat("x", mcp.MaxRouteResponse-2) + `"`))
	})
	return mux
}

func args(t *testing.T, raw string) mcp.Call {
	t.Helper()
	var a map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		t.Fatal(err)
	}
	return mcp.Call{Arguments: a, Header: http.Header{}}
}

func TestRouteHandler_GetPathAndQuery(t *testing.T) {
	var last seen
	mux := testMux(&last)
	get := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/carriers/{id}", Target: mux})
	ctx := context.WithValue(application.WithCorrelationID(context.Background(), "corr-9"), ctxKey{}, "ana")

	call := args(t, `{"id":"a/b c","name":"x y&z","limit":5,"ratio":1.5,"active":true,"off":false,"ids":["a","b",3],"none":[],"gone":null}`)
	call.Header.Set("Accept-Language", "es-ES")
	call.Header.Set("X-Correlation-ID", "corr-9")
	call.Header.Set("Authorization", "Bearer secret")
	call.Header.Set("Cookie", "session=1")
	call.Header.Set("X-Organization-Scope", "x")
	res, err := get(ctx, call)
	if err != nil || res.IsError {
		t.Fatalf("got %+v, %v", res, err)
	}
	// El comodín va a la ruta, escapado: una barra no cambia de ruta.
	if last.id != "a/b c" || last.uri != "/api/carriers/a%2Fb%20c?"+last.rawQuery {
		t.Errorf("path: id %q uri %q", last.id, last.uri)
	}
	want := map[string][]string{"name": {"x y&z"}, "limit": {"5"}, "ratio": {"1.5"}, "active": {"true"}, "off": {"false"},
		"ids": {"a,b,3"}, "none": {""}}
	if !reflect.DeepEqual(last.query, want) {
		t.Errorf("query %v, want %v", last.query, want)
	}
	// Lista vacía: la clave va presente y vacía. null: se omite.
	if !strings.Contains("&"+last.rawQuery+"&", "&none=&") || strings.Contains(last.rawQuery, "gone") {
		t.Errorf("raw query %q", last.rawQuery)
	}
	// Hereda el contexto; copia sólo Accept-Language y X-Correlation-ID; nunca Authorization.
	if !reflect.DeepEqual(res.Structured, map[string]any{"id": "a/b c", "who": "ana"}) || last.correlation != "corr-9" {
		t.Errorf("context not inherited: %v, correlation %q", res.Structured, last.correlation)
	}
	wantHeader := http.Header{"Accept-Language": {"es-ES"}, "X-Correlation-Id": {"corr-9"}}
	if !reflect.DeepEqual(last.header, wantHeader) {
		t.Errorf("headers %v, want %v", last.header, wantHeader)
	}
	if last.body != "" {
		t.Errorf("a GET carries no body: %q", last.body)
	}

	// Argumento ausente: la clave se omite; sin argumentos no hay query.
	list := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/carriers", Target: mux})
	res, err = list(ctx, args(t, `{}`))
	if err != nil || last.uri != "/api/carriers" || last.rawQuery != "" {
		t.Errorf("no arguments: uri %q, %v", last.uri, err)
	}
	// 2xx con lista: {"items": […]}.
	wantItems := map[string]any{"items": []any{map[string]any{"id": "1"}, map[string]any{"id": "2"}}}
	if !reflect.DeepEqual(res.Structured, wantItems) || res.IsError {
		t.Errorf("list: %v", res.Structured)
	}
	if _, err = list(ctx, args(t, `{"ids":[]}`)); err != nil || last.rawQuery != "ids=" {
		t.Errorf("empty list: raw query %q", last.rawQuery)
	}
	if _, err = list(ctx, args(t, `{"ids":null}`)); err != nil || last.rawQuery != "" {
		t.Errorf("null: raw query %q", last.rawQuery)
	}
	// Una llamada sin cabeceras no envía ninguna.
	if len(last.header) != 0 {
		t.Errorf("headers %v", last.header)
	}
}

func TestRouteHandler_ArgumentsThatCannotTravel(t *testing.T) {
	var last seen
	mux := testMux(&last)
	get := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/carriers/{id}", Target: mux})
	post := mcp.RouteHandler(mcp.Route{Method: "POST", Pattern: "/api/carriers", Target: mux, IdempotencyArg: "key"})
	cases := []struct {
		name    string
		handler mcp.ToolHandler
		args    string
		path    string
	}{
		{"missing wildcard", get, `{}`, "id"},
		{"null wildcard", get, `{"id":null}`, "id"},
		{"empty wildcard", get, `{"id":""}`, "id"},
		{"dot wildcard", get, `{"id":"."}`, "id"},
		{"dot-dot wildcard", get, `{"id":".."}`, "id"},
		{"list wildcard", get, `{"id":["a"]}`, "id"},
		{"object wildcard", get, `{"id":{}}`, "id"},
		{"object in the query", get, `{"id":"1","filter":{}}`, "filter"},
		{"list of lists in the query", get, `{"id":"1","ids":[["a"]]}`, "ids"},
		{"list with null in the query", get, `{"id":"1","ids":[null]}`, "ids"},
		{"list with object in the query", get, `{"id":"1","ids":[{}]}`, "ids"},
		{"list element with a comma in the query", get, `{"id":"1","ids":["a,b","c"]}`, "ids"},
		{"object as idempotency key", post, `{"key":{}}`, "key"},
		{"list as idempotency key", post, `{"key":[]}`, "key"},
	}
	for _, tc := range cases {
		last = seen{}
		res, err := tc.handler(context.Background(), args(t, tc.args))
		want := map[string]any{"errors": []mcp.ArgumentError{{Path: tc.path, Reason: mcp.ReasonType}}}
		if err != nil || !res.IsError || res.Text != "Invalid arguments: "+tc.path+": type" || !reflect.DeepEqual(res.Structured, want) {
			t.Errorf("%s: %+v, %v", tc.name, res, err)
		}
		if last.method != "" {
			t.Errorf("%s: the route was called", tc.name)
		}
	}
	// Un número y un booleano sí valen de comodín.
	for arg, want := range map[string]string{`7`: "7", `true`: "true", `"..."`: "..."} {
		if res, err := get(context.Background(), args(t, `{"id":`+arg+`}`)); err != nil || res.IsError || last.id != want {
			t.Errorf("wildcard %s: id %q, %+v, %v", arg, last.id, res, err)
		}
	}
}

func TestRouteHandler_Body(t *testing.T) {
	var last seen
	mux := testMux(&last)
	create := mcp.RouteHandler(mcp.Route{Method: "POST", Pattern: "/api/carriers", Target: mux, IdempotencyArg: "idempotencyKey"})
	call := args(t, `{"name":"x","notes":null,"tags":[],"address":{"city":"M"},"count":3,"idempotencyKey":"k-1"}`)
	call.Header.Set("Authorization", "Bearer secret")
	res, err := create(context.Background(), call)
	if err != nil || res.IsError || !reflect.DeepEqual(res.Structured, map[string]any{"id": "new"}) {
		t.Fatalf("create: %+v, %v", res, err)
	}
	// El cuerpo viaja sin transformar: null como null, lista vacía como lista; la clave de idempotencia, en su cabecera.
	if last.body != `{"address":{"city":"M"},"count":3,"name":"x","notes":null,"tags":[]}` {
		t.Errorf("body %s", last.body)
	}
	wantHeader := http.Header{"Content-Type": {"application/json"}, "Idempotency-Key": {"k-1"}}
	if !reflect.DeepEqual(last.header, wantHeader) || last.rawQuery != "" {
		t.Errorf("headers %v query %q", last.header, last.rawQuery)
	}
	// Sin clave de idempotencia (ausente o null) no hay cabecera, y el argumento no llega al cuerpo.
	for _, a := range []string{`{"name":"x"}`, `{"name":"x","idempotencyKey":null}`} {
		if _, err := create(context.Background(), args(t, a)); err != nil || last.body != `{"name":"x"}` || last.header.Get("Idempotency-Key") != "" {
			t.Errorf("%s: body %s headers %v", a, last.body, last.header)
		}
	}
	// Sin argumentos el cuerpo es {}.
	plain := mcp.RouteHandler(mcp.Route{Method: "POST", Pattern: "/api/carriers", Target: mux})
	if _, err := plain(context.Background(), args(t, `{}`)); err != nil || last.body != `{}` || last.header.Get("Content-Type") != "application/json" {
		t.Errorf("empty body: %q %v", last.body, last.header)
	}
	// Sin IdempotencyArg, un argumento que se llame así es un campo más.
	if _, err := plain(context.Background(), args(t, `{"idempotencyKey":"k"}`)); err != nil || last.body != `{"idempotencyKey":"k"}` || last.header.Get("Idempotency-Key") != "" {
		t.Errorf("body %q", last.body)
	}

	// PUT: el comodín a la ruta, el resto al cuerpo; 204 sin cuerpo es {}.
	update := mcp.RouteHandler(mcp.Route{Method: "PUT", Pattern: "/api/carriers/{id}", Target: mux})
	res, err = update(context.Background(), args(t, `{"id":"c1","version":4,"name":null}`))
	if err != nil || res.IsError || res.Structured == nil || len(res.Structured) != 0 {
		t.Fatalf("update: %+v, %v", res, err)
	}
	if last.method != "PUT" || last.id != "c1" || last.body != `{"name":null,"version":4}` {
		t.Errorf("update saw %+v", last)
	}

	// Un 202 con cuerpo es un resultado correcto.
	accepted := mcp.RouteHandler(mcp.Route{Method: "POST", Pattern: "/api/accepted", Target: mux})
	res, err = accepted(context.Background(), args(t, `{}`))
	if err != nil || res.IsError || !reflect.DeepEqual(res.Structured, map[string]any{"pending": true}) {
		t.Errorf("202: %+v, %v", res, err)
	}
}

func TestRouteHandler_Conversion(t *testing.T) {
	var last seen
	mux := testMux(&last)
	run := func(pattern, a string) (mcp.Result, error) {
		return mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: pattern, Target: mux})(context.Background(), args(t, a))
	}
	ok := []struct {
		pattern string
		want    map[string]any
	}{
		{"/api/scalar", map[string]any{"value": float64(7)}},
		{"/api/silent", map[string]any{}},
		{"/api/early", map[string]any{"ok": true}},
	}
	for _, tc := range ok {
		res, err := run(tc.pattern, `{}`)
		if err != nil || res.IsError || res.Text != "" || !reflect.DeepEqual(res.Structured, tc.want) {
			t.Errorf("%s: %+v, %v", tc.pattern, res, err)
		}
	}
	if res, err := run("/api/limit", `{}`); err != nil || len(res.Structured["value"].(string)) != mcp.MaxRouteResponse-2 {
		t.Errorf("a response of exactly the limit is accepted: %v", err)
	}

	// 4xx: isError, el cuerpo del error como structured y «HTTP <estado>» más el cuerpo como texto.
	res, err := run("/api/carriers/{id}", `{"id":"missing"}`)
	if err != nil || !res.IsError || res.Structured["status"] != float64(404) || res.Structured["title"] != "Resource Not Found" {
		t.Fatalf("404: %+v, %v", res, err)
	}
	if !strings.HasPrefix(res.Text, `HTTP 404 {"title":"Resource Not Found"`) || strings.HasSuffix(res.Text, "\n") {
		t.Errorf("404 text %q", res.Text)
	}
	res, err = run("/api/conflict", `{}`)
	if err != nil || !res.IsError || res.Text != "HTTP 409 plain conflict" || res.Structured != nil {
		t.Errorf("409 with text: %+v, %v", res, err)
	}
	res, err = run("/api/gone", `{}`)
	if err != nil || !res.IsError || res.Text != "HTTP 410" || res.Structured != nil {
		t.Errorf("410 without body: %+v, %v", res, err)
	}
	// Una ruta que no existe en el destino es el 404 del mux.
	res, err = run("/api/nowhere", `{}`)
	if err != nil || !res.IsError || !strings.HasPrefix(res.Text, "HTTP 404") {
		t.Errorf("unrouted: %+v, %v", res, err)
	}

	// 5xx, redirección, cuerpo que no es JSON y respuesta enorme: error, sin cuerpo para quien llama.
	for pattern, want := range map[string]string{
		"/api/broken": "mcp: route GET /api/broken answered status 500",
		"/api/moved":  "mcp: route GET /api/moved answered status 302",
		"/api/text":   "mcp: route GET /api/text: status 200 with a body that is not JSON",
		"/api/huge":   "mcp: route GET /api/huge: response larger than 8388608 bytes",
	} {
		res, err := run(pattern, `{}`)
		if err == nil || err.Error() != want || res.IsError || res.Structured != nil || res.Text != "" {
			t.Errorf("%s: %+v, %v", pattern, res, err)
		}
	}
}

func TestRouteHandler_PanicsOnAMalformedRoute(t *testing.T) {
	target := http.NewServeMux()
	for name, route := range map[string]mcp.Route{
		"TRACE":              {Method: "TRACE", Pattern: "/a", Target: target},
		"no method":          {Pattern: "/a", Target: target},
		"lowercase method":   {Method: "get", Pattern: "/a", Target: target},
		"no target":          {Method: "GET", Pattern: "/a"},
		"empty pattern":      {Method: "GET", Target: target},
		"relative pattern":   {Method: "GET", Pattern: "a/b", Target: target},
		"pattern with query": {Method: "GET", Pattern: "/a?b=1", Target: target},
		"pattern with space": {Method: "GET", Pattern: "GET /a", Target: target},
		"pattern with hash":  {Method: "GET", Pattern: "/a#b", Target: target},
		"empty wildcard":     {Method: "GET", Pattern: "/a/{}", Target: target},
		"rest wildcard":      {Method: "GET", Pattern: "/a/{path...}", Target: target},
		"repeated wildcard":  {Method: "GET", Pattern: "/a/{id}/b/{id}", Target: target},
		"end anchor":         {Method: "GET", Pattern: "/a/{$}", Target: target},
		"host in the path":   {Method: "GET", Pattern: "//evil.example/a", Target: target},
		"partial wildcard":   {Method: "GET", Pattern: "/a/x{id}", Target: target},
		"wildcard and text":  {Method: "GET", Pattern: "/a/{id}x", Target: target},
		"nested braces":      {Method: "GET", Pattern: "/a/{{id}}", Target: target},
		"stray brace":        {Method: "GET", Pattern: "/a/id}", Target: target},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: want a panic", name)
				}
			}()
			mcp.RouteHandler(route)
		}()
	}
	for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		mcp.RouteHandler(mcp.Route{Method: m, Pattern: "/a/{id}/b/{other}", Target: target})
	}
}

// lines es un log.Logger que guarda cada línea con sus campos.
type lines struct {
	mu   sync.Mutex
	all  []map[string]any
	base []any
}

func (l *lines) add(level, msg string, args []any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	line := map[string]any{"level": level, "msg": msg}
	args = append(append([]any(nil), l.base...), args...)
	for i := 0; i+1 < len(args); i += 2 {
		line[args[i].(string)] = args[i+1]
	}
	l.all = append(l.all, line)
}
func (l *lines) Debug(msg string, args ...any)          { l.add("debug", msg, args) }
func (l *lines) Info(msg string, args ...any)           { l.add("info", msg, args) }
func (l *lines) Warn(msg string, args ...any)           { l.add("warn", msg, args) }
func (l *lines) Error(msg string, args ...any)          { l.add("error", msg, args) }
func (l *lines) With(...any) log.Logger                 { return l }
func (l *lines) WithContext(context.Context) log.Logger { return l }

// Una ruta interna que contesta 404 (o 500) no cambia el patrón, el estado ni el error que Observe
// registra para POST /mcp.
func TestRouteHandler_DoesNotWriteOnTheOuterObservation(t *testing.T) {
	var last seen
	inner := testMux(&last)
	schema := map[string]any{"type": "object", "additionalProperties": false,
		"properties": map[string]any{"id": map[string]any{"type": "string"}}}
	reg, err := mcp.NewRegistry(
		mcp.Tool{Name: "carriers_get", Description: "gets", InputSchema: schema,
			Handler: mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/carriers/{id}", Target: inner})},
		mcp.Tool{Name: "broken", Description: "breaks", InputSchema: schema,
			Handler: mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/broken", Target: inner})},
	)
	if err != nil {
		t.Fatal(err)
	}
	toolLog, requestLog := &lines{}, &lines{}
	outer := http.NewServeMux()
	outer.Handle("/mcp", mcp.NewHandler(reg, mcp.Options{Logger: toolLog}))
	h := distribution.Chain(outer, distribution.Correlation(), distribution.Observe(requestLog, nil, nil, distribution.ObserveRoutes(outer)))

	call := func(body string) map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
		req.Header.Set("X-Correlation-ID", "corr-7")
		h.ServeHTTP(rec, req)
		var out struct {
			Result map[string]any `json:"result"`
		}
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatalf("status %d body %s", rec.Code, rec.Body)
		}
		return out.Result
	}

	res := call(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"carriers_get","arguments":{"id":"missing"}}}`)
	if res["isError"] != true || last.correlation != "corr-7" {
		t.Fatalf("result %v, inner correlation %q", res, last.correlation)
	}
	res = call(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"broken"}}`)
	content := res["content"].([]any)[0].(map[string]any)["text"]
	if res["isError"] != true || content != "Internal error. Correlation ID: corr-7" {
		t.Fatalf("5xx result %v", res)
	}

	if len(requestLog.all) != 2 {
		t.Fatalf("want two request lines, got %v", requestLog.all)
	}
	for _, line := range requestLog.all {
		if line["route"] != "/mcp" || line["status"] != 200 || line["level"] != "info" || line["error"] != nil {
			t.Errorf("the inner route leaked into the outer observation: %v", line)
		}
	}
	// El 5xx interno queda en el log de la herramienta, con la correlación.
	if len(toolLog.all) != 1 || toolLog.all[0]["tool"] != "broken" || toolLog.all[0]["correlation_id"] != "corr-7" ||
		toolLog.all[0]["error"] != "mcp: route GET /api/broken answered status 500" {
		t.Errorf("tool log %v", toolLog.all)
	}
}

func TestChallenge(t *testing.T) {
	got := mcp.Challenge("https://erp.example/.well-known/oauth-protected-resource/mcp")
	if want := `Bearer resource_metadata="https://erp.example/.well-known/oauth-protected-resource/mcp"`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestResourceMetadata(t *testing.T) {
	rec := httptest.NewRecorder()
	mcp.ResourceMetadata("https://erp.example/mcp", "https://id.example/realms/a", "https://id2.example").
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil))
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"resource": "https://erp.example/mcp",
		"authorization_servers":    []any{"https://id.example/realms/a", "https://id2.example"},
		"bearer_methods_supported": []any{"header"}}
	if rec.Code != 200 || !reflect.DeepEqual(got, want) {
		t.Errorf("status %d body %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Content-Type") != "application/json" || rec.Header().Get("Cache-Control") != "public, max-age=300" {
		t.Errorf("headers %v", rec.Header())
	}

	rec = httptest.NewRecorder()
	mcp.ResourceMetadata("r").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(rec.Body.String(), `"authorization_servers":[]`) {
		t.Errorf("without servers the list is empty, not null: %s", rec.Body)
	}
}
