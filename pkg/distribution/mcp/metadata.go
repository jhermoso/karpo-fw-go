package mcp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// ProtectedResource describe un servidor de recursos OAuth (RFC 9728) una sola vez, para que el
// desafío del 401 y los metadatos anuncien lo mismo:
//
//   - Resource es el identificador del recurso (por ejemplo, https://erp.example/mcp);
//   - MetadataURL es la URL donde se sirven sus metadatos;
//   - AuthorizationServers son los emisores de tokens para el recurso;
//   - Scopes son los scopes que el cliente debería pedir. Es opcional: sin scopes, Challenge y
//     Metadata dan los mismos bytes que las funciones Challenge y ResourceMetadata.
//
// Anunciar scopes no los exige: el framework no comprueba el scope del token ni contesta
// insufficient_scope. Challenge y Metadata dan pánico si un scope no es un scope-token
// (RFC 6749, sección 3.3: ASCII visible sin espacio, comillas ni barra invertida) o si se repite,
// igual que RouteHandler con una ruta mal formada: es un error de programa y sale al arrancar.
type ProtectedResource struct {
	Resource             string
	MetadataURL          string
	AuthorizationServers []string
	Scopes               []string
}

// Challenge devuelve el valor de WWW-Authenticate de los 401 (RFC 9728, sección 5.1, y RFC 6750,
// sección 3): Bearer resource_metadata="<url>" y, si hay scopes, , scope="a b". Se pasa a
// distribution.WithChallenge. Da pánico si MetadataURL lleva comillas, barra invertida o
// caracteres de control, que romperían la cabecera (una URL válida no los lleva).
func (p ProtectedResource) Challenge() string {
	p.checkScopes()
	if strings.ContainsFunc(p.MetadataURL, func(r rune) bool { return r < 0x20 || r == 0x7F || r == '"' || r == '\\' }) {
		panic(fmt.Sprintf("mcp: metadata URL %q cannot go in a quoted-string", p.MetadataURL))
	}
	value := `Bearer resource_metadata="` + p.MetadataURL + `"`
	if len(p.Scopes) > 0 {
		value += `, scope="` + strings.Join(p.Scopes, " ") + `"`
	}
	return value
}

// Metadata sirve los metadatos del recurso protegido (RFC 9728): resource, authorization_servers,
// bearer_methods_supported y, si hay scopes, scopes_supported. Quien monta decide las rutas
// (/.well-known/oauth-protected-resource y su variante con la ruta del recurso). Es público: no
// lleva autenticación. El cuerpo se fija al llamar a Metadata.
func (p ProtectedResource) Metadata() http.Handler {
	p.checkScopes()
	servers := p.AuthorizationServers
	if servers == nil {
		servers = []string{}
	}
	doc := map[string]any{
		"resource":                 p.Resource,
		"authorization_servers":    servers,
		"bearer_methods_supported": []string{"header"},
	}
	if len(p.Scopes) > 0 {
		doc["scopes_supported"] = p.Scopes
	}
	body, _ := json.Marshal(doc)
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(body)
	})
}

// checkScopes da pánico si un scope no es un scope-token o si se repite.
func (p ProtectedResource) checkScopes() {
	seen := make(map[string]bool, len(p.Scopes))
	for _, scope := range p.Scopes {
		if !isScopeToken(scope) {
			panic(fmt.Sprintf("mcp: scope %q is not a scope-token (RFC 6749, section 3.3)", scope))
		}
		if seen[scope] {
			panic(fmt.Sprintf("mcp: scope %q is repeated", scope))
		}
		seen[scope] = true
	}
}

// isScopeToken dice si s cumple scope-token = 1*( %x21 / %x23-5B / %x5D-7E ).
func isScopeToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x21 || c > 0x7E || c == '"' || c == '\\' {
			return false
		}
	}
	return true
}

// Challenge devuelve el valor de WWW-Authenticate de un servidor de recursos OAuth que apunta a sus
// metadatos (RFC 9728, sección 5.1): Bearer resource_metadata="<url>". Se pasa a
// distribution.WithChallenge. Equivale a ProtectedResource sin scopes.
func Challenge(metadataURL string) string {
	return ProtectedResource{MetadataURL: metadataURL}.Challenge()
}

// ResourceMetadata sirve los metadatos del recurso protegido (RFC 9728): el identificador del
// recurso, los servidores de autorización que emiten tokens para él y cómo se presenta el token.
// Quien monta decide las rutas (/.well-known/oauth-protected-resource y su variante con la ruta del
// recurso). Es público: no lleva autenticación. Equivale a ProtectedResource sin scopes; para
// anunciarlos, ProtectedResource.
func ResourceMetadata(resource string, authorizationServers ...string) http.Handler {
	return ProtectedResource{Resource: resource, AuthorizationServers: authorizationServers}.Metadata()
}
