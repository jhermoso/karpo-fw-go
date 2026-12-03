package mcp

import (
	"encoding/json"
	"net/http"
)

// Challenge devuelve el valor de WWW-Authenticate de un servidor de recursos OAuth que apunta a sus
// metadatos (RFC 9728, sección 5.1): Bearer resource_metadata="<url>". Se pasa a
// distribution.WithChallenge.
func Challenge(metadataURL string) string {
	return `Bearer resource_metadata="` + metadataURL + `"`
}

// ResourceMetadata sirve los metadatos del recurso protegido (RFC 9728): el identificador del
// recurso, los servidores de autorización que emiten tokens para él y cómo se presenta el token.
// Quien monta decide las rutas (/.well-known/oauth-protected-resource y su variante con la ruta del
// recurso). Es público: no lleva autenticación.
func ResourceMetadata(resource string, authorizationServers ...string) http.Handler {
	if authorizationServers == nil {
		authorizationServers = []string{}
	}
	body, _ := json.Marshal(map[string]any{
		"resource":                 resource,
		"authorization_servers":    authorizationServers,
		"bearer_methods_supported": []string{"header"},
	})
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(body)
	})
}
