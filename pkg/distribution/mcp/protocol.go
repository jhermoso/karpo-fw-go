package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jhermoso/karpo-fw-go/pkg/application"
	"github.com/jhermoso/karpo-fw-go/pkg/log"
)

// Versiones del protocolo que se hablan. Las dos primeras son la era de saludo (initialize); la
// tercera, la era sin estado (server/discover, sin initialize ni ping).
const (
	Version20250618 = "2025-06-18"
	Version20251125 = "2025-11-25"
	Version20260728 = "2026-07-28"
)

// SupportedVersions son las versiones que se hablan, de la más reciente a la más antigua.
func SupportedVersions() []string {
	return []string{Version20260728, Version20251125, Version20250618}
}

// Códigos de error JSON-RPC que emite el servidor.
const (
	CodeParseError         = -32700
	CodeInvalidRequest     = -32600
	CodeMethodNotFound     = -32601
	CodeInvalidParams      = -32602
	CodeHeaderMismatch     = -32020 // era sin estado: una cabecera Mcp-* falta o no casa con el cuerpo
	CodeUnsupportedVersion = -32022 // versión del protocolo que no se habla
)

// Cabeceras del transporte.
const (
	HeaderProtocolVersion = "MCP-Protocol-Version"
	HeaderMethod          = "Mcp-Method"
	HeaderName            = "Mcp-Name"
)

// Valores por omisión de Options.
const (
	DefaultMaxBody = 1 << 20
	DefaultListTTL = 5 * time.Minute
)

// Options configura NewHandler.
type Options struct {
	// ServerName y ServerVersion se publican como serverInfo.
	ServerName, ServerVersion string
	// AllowedOrigins son los valores de Origin que se admiten. Una petición con Origin fuera de la
	// lista recibe 403 (protección contra DNS rebinding); sin Origin, pasa. Con la lista vacía,
	// toda petición con Origin se rechaza.
	AllowedOrigins []string
	// Auth se aplica después de comprobar el método y el Origin (un GET sin token es 405, no 401) y
	// antes de leer el cuerpo; nil: sin autenticación. Lo normal es distribution.Authorize con
	// distribution.WithChallenge(mcp.Challenge(…)).
	Auth func(http.Handler) http.Handler
	// MaxBody es el tope del cuerpo de la petición; por omisión, 1 MiB. Un cuerpo mayor: 413.
	MaxBody int64
	// ListTTL es el ttlMs de server/discover y tools/list en la era sin estado; por omisión, 5 min.
	ListTTL time.Duration
	// Logger recibe los fallos de las herramientas (error devuelto o pánico), que quien llama sólo
	// ve como un isError con la correlación; nil: log.Default().
	Logger log.Logger
}

type handler struct {
	registry *Registry
	opts     Options
	origins  map[string]bool
	logger   log.Logger
}

// NewHandler devuelve el endpoint MCP: un solo POST, sin estado, que contesta siempre
// application/json (nunca SSE ni Mcp-Session-Id).
//
// Orden: método (cualquiera que no sea POST: 405 con Allow: POST) → Origin (403) → Auth → tope de
// cuerpo (413) → JSON-RPC. Quien monta decide la ruta; se registra sin método
// (mux.Handle("/mcp", h)) para que el 405 lo dé este manejador.
func NewHandler(r *Registry, o Options) http.Handler {
	if r == nil {
		r, _ = NewRegistry()
	}
	if o.MaxBody <= 0 {
		o.MaxBody = DefaultMaxBody
	}
	if o.ListTTL <= 0 {
		o.ListTTL = DefaultListTTL
	}
	h := &handler{registry: r, opts: o, origins: map[string]bool{}, logger: o.Logger}
	if h.logger == nil {
		h.logger = log.Default()
	}
	for _, origin := range o.AllowedOrigins {
		h.origins[origin] = true
	}
	var inner http.Handler = http.HandlerFunc(h.serve)
	if o.Auth != nil {
		inner = o.Auth(inner)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeError(w, http.StatusMethodNotAllowed, CodeInvalidRequest, "method not allowed: use POST")
			return
		}
		if origin := req.Header.Get("Origin"); origin != "" && !h.origins[origin] {
			writeError(w, http.StatusForbidden, CodeInvalidRequest, "origin not allowed")
			return
		}
		inner.ServeHTTP(w, req)
	})
}

// request es un mensaje JSON-RPC entrante.
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// failure es un error de protocolo con el estado HTTP que le corresponde.
type failure struct {
	status int
	err    rpcError
}

func fail(status, code int, message string) *failure {
	return &failure{status: status, err: rpcError{Code: code, Message: message}}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError contesta un error que no se puede atribuir a una petición: su id es null.
func writeError(w http.ResponseWriter, status, code int, message string) {
	writeJSON(w, status, response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: code, Message: message}})
}

func (h *handler) serve(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.opts.MaxBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, CodeInvalidRequest, "request body too large")
			return
		}
		writeError(w, http.StatusBadRequest, CodeParseError, "could not read the request body")
		return
	}
	body = bytes.TrimSpace(body)
	if len(body) > 0 && body[0] == '[' {
		writeError(w, http.StatusBadRequest, CodeInvalidRequest, "batches are not supported")
		return
	}
	var req request
	if err := json.Unmarshal(body, &req); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) || len(body) == 0 {
			writeError(w, http.StatusBadRequest, CodeParseError, "parse error")
			return
		}
		writeError(w, http.StatusBadRequest, CodeInvalidRequest, "invalid request")
		return
	}
	id := bytes.TrimSpace(req.ID)
	// El id es un texto o un número; null no vale (y no se devuelve tal cual lo que no lo sea).
	validID := len(id) > 0 && (id[0] == '"' || id[0] == '-' || (id[0] >= '0' && id[0] <= '9'))
	if req.JSONRPC != "2.0" || req.Method == "" || (len(id) > 0 && !validID) {
		writeError(w, http.StatusBadRequest, CodeInvalidRequest, "invalid request")
		return
	}
	if len(id) == 0 {
		// Una notificación (notifications/initialized, por ejemplo): se acepta y no se contesta.
		w.WriteHeader(http.StatusAccepted)
		return
	}

	result, f := h.dispatch(r, req)
	if f != nil {
		writeJSON(w, f.status, response{JSONRPC: "2.0", ID: id, Error: &f.err})
		return
	}
	writeJSON(w, http.StatusOK, response{JSONRPC: "2.0", ID: id, Result: result})
}

// dispatch decide la era de la petición y la atiende. La regla es una sola:
//
//   - initialize lleva su versión en params.protocolVersion y nunca es error (legacy.go);
//   - cualquier otro método: la versión es la de la cabecera MCP-Protocol-Version o, en su falta,
//     la de _meta. Sin versión: era de saludo. Una de las que se hablan: su era. Cualquier otra:
//     400 con -32022 y las versiones que se hablan. Cabecera y _meta que no coinciden: 400, -32020.
//     La era sin estado exige además la cabecera (stateless.go): declararla sólo en _meta es -32020.
func (h *handler) dispatch(r *http.Request, req request) (any, *failure) {
	if req.Method == "initialize" {
		return h.initialize(req.Params), nil
	}
	var params map[string]json.RawMessage
	if p := bytes.TrimSpace(req.Params); len(p) > 0 && !bytes.Equal(p, []byte("null")) {
		if err := json.Unmarshal(p, &params); err != nil {
			return nil, fail(http.StatusBadRequest, CodeInvalidParams, "params must be an object")
		}
	}
	var meta map[string]json.RawMessage
	if raw, ok := params["_meta"]; ok {
		if err := json.Unmarshal(raw, &meta); err != nil {
			return nil, fail(http.StatusBadRequest, CodeInvalidParams, "_meta must be an object")
		}
	}
	metaVersion := ""
	if raw, ok := meta[metaProtocolVersion]; ok {
		if err := json.Unmarshal(raw, &metaVersion); err != nil {
			return nil, fail(http.StatusBadRequest, CodeInvalidParams, metaProtocolVersion+" must be a string")
		}
	}
	version := strings.TrimSpace(r.Header.Get(HeaderProtocolVersion))
	if version != "" && metaVersion != "" && version != metaVersion {
		return nil, fail(http.StatusBadRequest, CodeHeaderMismatch, fmt.Sprintf(
			"Header mismatch: %s header value %q does not match body value %q", HeaderProtocolVersion, version, metaVersion))
	}
	if version == "" {
		version = metaVersion
	}
	switch version {
	case "", Version20250618, Version20251125:
		return h.legacy(r, req.Method, params)
	case Version20260728:
		return h.stateless(r, req.Method, params, meta)
	}
	return nil, &failure{status: http.StatusBadRequest, err: rpcError{Code: CodeUnsupportedVersion,
		Message: "Unsupported protocol version",
		Data:    map[string]any{"supported": SupportedVersions(), "requested": version}}}
}

// toolsList es el resultado de tools/list común a las dos eras: todas las herramientas, por nombre,
// sin paginar.
func (h *handler) toolsList() map[string]any {
	return map[string]any{"tools": h.registry.listed}
}

// callTool atiende tools/call. paramsStatus es el estado HTTP de un -32602 en la era que llama.
func (h *handler) callTool(r *http.Request, params map[string]json.RawMessage, paramsStatus int) (map[string]any, *failure) {
	name, args, f := callParams(params, paramsStatus)
	if f != nil {
		return nil, f
	}
	tool := h.registry.tools[name]
	if tool == nil {
		return nil, fail(paramsStatus, CodeInvalidParams, "unknown tool: "+name)
	}
	if errs := tool.schema.validateArguments(args); len(errs) > 0 {
		parts := make([]string, len(errs))
		for i, e := range errs {
			parts[i] = e.String()
		}
		return encodeResult(Result{IsError: true, Text: "Invalid arguments: " + strings.Join(parts, "; "),
			Structured: map[string]any{"errors": errs}}), nil
	}
	res, err := h.invoke(r.Context(), tool.handler, Call{Arguments: args, Header: r.Header.Clone()})
	if err != nil {
		correlation := application.CorrelationID(r.Context())
		h.logger.WithContext(r.Context()).Error("mcp tool failed", "tool", name, "error", err.Error(),
			"correlation_id", correlation)
		res = Result{IsError: true, Text: "Internal error. Correlation ID: " + correlation,
			Structured: map[string]any{"correlationId": correlation}}
	}
	return encodeResult(res), nil
}

// callParams lee {name, arguments} de los params de tools/call.
func callParams(params map[string]json.RawMessage, status int) (string, map[string]json.RawMessage, *failure) {
	var name string
	if raw, ok := params["name"]; !ok || json.Unmarshal(raw, &name) != nil || name == "" {
		return "", nil, fail(status, CodeInvalidParams, "params.name must be the name of a tool")
	}
	args := map[string]json.RawMessage{}
	if raw, ok := params["arguments"]; ok {
		raw = bytes.TrimSpace(raw)
		if len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &args) != nil {
			return "", nil, fail(status, CodeInvalidParams, "params.arguments must be an object")
		}
	}
	return name, args, nil
}

// invoke llama al manejador y convierte un pánico en error. http.ErrAbortHandler no es un fallo de
// la herramienta: se vuelve a lanzar, como hace net/http.
func (h *handler) invoke(ctx context.Context, handle ToolHandler, call Call) (res Result, err error) {
	defer func() {
		if p := recover(); p != nil {
			if p == http.ErrAbortHandler { //nolint:errorlint // the sentinel is compared by identity, as net/http does
				panic(p)
			}
			res, err = Result{}, fmt.Errorf("panic: %v", p)
		}
	}()
	return handle(ctx, call)
}

// encodeResult da a un Result la forma de un resultado de tools/call: structuredContent siempre es
// un objeto, y el bloque de texto lleva el mismo JSON salvo que la herramienta diga otro texto.
func encodeResult(res Result) map[string]any {
	structured := res.Structured
	if structured == nil {
		structured = map[string]any{}
	}
	text := res.Text
	if text == "" {
		raw, err := json.Marshal(structured)
		if err != nil {
			raw = []byte("{}")
			structured = map[string]any{}
		}
		text = string(raw)
	} else if _, err := json.Marshal(structured); err != nil {
		structured = map[string]any{}
	}
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": text}},
		"structuredContent": structured,
		"isError":           res.IsError,
	}
}
