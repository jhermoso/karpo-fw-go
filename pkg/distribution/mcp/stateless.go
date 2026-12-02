package mcp

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Era sin estado (2026-07-28): server/discover, tools/list y tools/call; sin initialize ni ping.
// Según el texto normativo de esa revisión (basic/versioning, basic/transports/streamable-http,
// server/discover y el esquema):
//
//   - la versión viaja en la cabecera MCP-Protocol-Version y en params._meta; las capacidades del
//     cliente, en params._meta. Si falta alguna de las dos en _meta: 400 con -32602;
//   - la cabecera Mcp-Method repite el método y, en tools/call, Mcp-Name repite params.name. Si
//     faltan o no casan con el cuerpo: 400 con -32020;
//   - un método desconocido: 404 con -32601; el resto de errores de protocolo, 400;
//   - todo resultado lleva resultType: "complete"; server/discover y tools/list llevan además
//     ttlMs y cacheScope.

// Claves de _meta de la era sin estado.
const (
	metaProtocolVersion    = "io.modelcontextprotocol/protocolVersion"
	metaClientCapabilities = "io.modelcontextprotocol/clientCapabilities"
	metaServerInfo         = "io.modelcontextprotocol/serverInfo"
)

func (h *handler) stateless(r *http.Request, method string, params, meta map[string]json.RawMessage) (any, *failure) {
	// Primero el transporte: las dos cabeceras que toda petición de esta era lleva.
	if got := strings.TrimSpace(r.Header.Get(HeaderProtocolVersion)); got == "" {
		return nil, mismatch(HeaderProtocolVersion, got, Version20260728)
	}
	if got := headerValue(r.Header.Get(HeaderMethod)); got != method {
		return nil, mismatch(HeaderMethod, got, method)
	}
	switch method {
	case "server/discover", "tools/list", "tools/call":
	default:
		return nil, fail(http.StatusNotFound, CodeMethodNotFound, "method not found: "+method)
	}
	if _, ok := meta[metaProtocolVersion]; !ok {
		return nil, fail(http.StatusBadRequest, CodeInvalidParams, "params._meta must carry "+metaProtocolVersion)
	}
	if raw, ok := meta[metaClientCapabilities]; !ok || len(raw) == 0 || raw[0] != '{' {
		return nil, fail(http.StatusBadRequest, CodeInvalidParams, "params._meta must carry "+metaClientCapabilities)
	}
	var result map[string]any
	switch method {
	case "server/discover":
		result = h.cacheable(map[string]any{
			"supportedVersions": SupportedVersions(),
			"capabilities":      h.capabilities(),
		})
	case "tools/list":
		result = h.cacheable(h.toolsList())
	case "tools/call":
		// La cabecera se comprueba antes de buscar la herramienta: es del transporte.
		var name string
		_ = json.Unmarshal(params["name"], &name)
		if got := headerValue(r.Header.Get(HeaderName)); name != "" && got != name {
			return nil, mismatch(HeaderName, got, name)
		}
		var f *failure
		if result, f = h.callTool(r, params, http.StatusBadRequest); f != nil {
			return nil, f
		}
	}
	result["resultType"] = "complete"
	result["_meta"] = map[string]any{metaServerInfo: h.serverInfo()}
	return result, nil
}

// cacheable añade lo que dice a un cliente cuánto y con quién puede guardar el resultado. La lista
// es la misma para todo llamante, pero con autenticación sólo la ve quien se ha autenticado: se
// declara "private" (no se comparte entre contextos de autorización) y, sin ella, "public".
func (h *handler) cacheable(result map[string]any) map[string]any {
	result["ttlMs"] = h.opts.ListTTL.Milliseconds()
	result["cacheScope"] = "public"
	if h.opts.Auth != nil {
		result["cacheScope"] = "private"
	}
	return result
}

func mismatch(header, got, want string) *failure {
	if got == "" {
		return fail(http.StatusBadRequest, CodeHeaderMismatch,
			fmt.Sprintf("Header mismatch: %s header is required and must be %q", header, want))
	}
	return fail(http.StatusBadRequest, CodeHeaderMismatch,
		fmt.Sprintf("Header mismatch: %s header value %q does not match body value %q", header, got, want))
}

// headerValue lee el valor de una cabecera Mcp-*: tal cual o, si no es ASCII, en la forma
// =?base64?…?= que pide el transporte.
func headerValue(v string) string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "=?base64?") && strings.HasSuffix(v, "?=") && len(v) >= len("=?base64??=") {
		if raw, err := base64.StdEncoding.DecodeString(v[len("=?base64?") : len(v)-2]); err == nil {
			return string(raw)
		}
	}
	return v
}
