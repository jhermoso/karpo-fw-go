package mcp

import (
	"encoding/json"
	"net/http"
)

// Era de saludo (2025-06-18 y 2025-11-25): initialize, notifications/initialized, ping, tools/list
// y tools/call. El servidor no guarda sesión: initialize contesta y no deja nada, y los demás
// métodos se atienden sin exigir que haya habido saludo.

// initialize contesta al saludo. Nunca es error: si la versión pedida es una de las dos de esta
// era, se contesta ésa; cualquier otra (o ninguna), la más reciente de la era, y el cliente decide.
func (h *handler) initialize(params json.RawMessage) map[string]any {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &p)
	version := Version20251125
	if p.ProtocolVersion == Version20250618 {
		version = Version20250618
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    h.capabilities(),
		"serverInfo":      h.serverInfo(),
	}
}

// capabilities son las del servidor: sólo herramientas, sin listChanged.
func (h *handler) capabilities() map[string]any {
	return map[string]any{"tools": map[string]any{}}
}

func (h *handler) serverInfo() map[string]any {
	return map[string]any{"name": h.opts.ServerName, "version": h.opts.ServerVersion}
}

// legacy atiende los métodos de la era de saludo. Los errores JSON-RPC de esta era viajan con 200.
func (h *handler) legacy(r *http.Request, method string, params map[string]json.RawMessage) (any, *failure) {
	switch method {
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return h.toolsList(), nil
	case "tools/call":
		return h.callTool(r, params, http.StatusOK)
	}
	return nil, fail(http.StatusOK, CodeMethodNotFound, "method not found: "+method)
}
