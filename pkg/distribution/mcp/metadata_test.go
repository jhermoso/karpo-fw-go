package mcp_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jhermoso/karpo-fw-go/pkg/distribution/mcp"
)

func serveMetadata(h http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource/mcp", nil))
	return rec
}

// Sin scopes, los bytes son los de la v0.4.0: quien no configura scopes no ve ningún cambio.
func TestProtectedResourceWithoutScopesKeepsTheBytes(t *testing.T) {
	const url = "https://erp.example/.well-known/oauth-protected-resource/mcp"
	const challenge = `Bearer resource_metadata="https://erp.example/.well-known/oauth-protected-resource/mcp"`
	if got := mcp.Challenge(url); got != challenge {
		t.Errorf("Challenge: got %q", got)
	}
	for _, scopes := range [][]string{nil, {}} {
		if got := (mcp.ProtectedResource{MetadataURL: url, Scopes: scopes}).Challenge(); got != challenge {
			t.Errorf("scopes %#v: got %q", scopes, got)
		}
	}

	const withServer = `{"authorization_servers":["https://id.example/realms/a"],"bearer_methods_supported":["header"],"resource":"https://erp.example/mcp"}`
	const withoutServer = `{"authorization_servers":[],"bearer_methods_supported":["header"],"resource":"https://erp.example/mcp"}`
	cases := []struct {
		name string
		h    http.Handler
		want string
	}{
		{"ResourceMetadata", mcp.ResourceMetadata("https://erp.example/mcp", "https://id.example/realms/a"), withServer},
		{"ResourceMetadata without servers", mcp.ResourceMetadata("https://erp.example/mcp"), withoutServer},
		{"nil scopes", mcp.ProtectedResource{Resource: "https://erp.example/mcp",
			AuthorizationServers: []string{"https://id.example/realms/a"}}.Metadata(), withServer},
		{"empty scopes", mcp.ProtectedResource{Resource: "https://erp.example/mcp", Scopes: []string{}}.Metadata(), withoutServer},
	}
	for _, c := range cases {
		rec := serveMetadata(c.h)
		if rec.Code != http.StatusOK || rec.Body.String() != c.want {
			t.Errorf("%s: status %d body %s", c.name, rec.Code, rec.Body)
		}
		if rec.Header().Get("Content-Type") != "application/json" || rec.Header().Get("Cache-Control") != "public, max-age=300" {
			t.Errorf("%s: headers %v", c.name, rec.Header())
		}
	}
}

func TestProtectedResourceAnnouncesScopes(t *testing.T) {
	scopes := []string{"karpo-mcp", "offline_access", "!#[]~:/"}
	p := mcp.ProtectedResource{
		Resource:             "https://erp.example/mcp",
		MetadataURL:          "https://erp.example/.well-known/oauth-protected-resource/mcp",
		AuthorizationServers: []string{"https://id.example/realms/a"},
		Scopes:               scopes,
	}
	want := `Bearer resource_metadata="https://erp.example/.well-known/oauth-protected-resource/mcp", scope="karpo-mcp offline_access !#[]~:/"`
	if got := p.Challenge(); got != want {
		t.Errorf("Challenge: got %q, want %q", got, want)
	}

	h := p.Metadata()
	scopes[0] = "changed" // el cuerpo se fija al llamar a Metadata
	rec := serveMetadata(h)
	wantBody := `{"authorization_servers":["https://id.example/realms/a"],"bearer_methods_supported":["header"],` +
		`"resource":"https://erp.example/mcp","scopes_supported":["karpo-mcp","offline_access","!#[]~:/"]}`
	if rec.Code != http.StatusOK || rec.Body.String() != wantBody {
		t.Errorf("status %d body %s", rec.Code, rec.Body)
	}
}

func TestProtectedResourceRejectsBadScopes(t *testing.T) {
	cases := map[string][]string{
		"empty":     {""},
		"space":     {"a b"},
		"quote":     {`a"b`},
		"backslash": {`a\b`},
		"non ascii": {"año"},
		"control":   {"a\tb"},
		"delete":    {"a\x7f"},
		"repeated":  {"a", "b", "a"},
	}
	for name, scopes := range cases {
		for _, call := range []struct {
			name string
			f    func(mcp.ProtectedResource)
		}{
			{"Challenge", func(p mcp.ProtectedResource) { _ = p.Challenge() }},
			{"Metadata", func(p mcp.ProtectedResource) { _ = p.Metadata() }},
		} {
			func() {
				defer func() {
					s, ok := recover().(string)
					if !ok || !strings.HasPrefix(s, "mcp: scope ") {
						t.Errorf("%s, %s: panic %q", name, call.name, s)
					}
				}()
				call.f(mcp.ProtectedResource{MetadataURL: "https://x/m", Scopes: scopes})
			}()
		}
	}

	// Una URL de metadatos que rompería la cabecera también da pánico.
	for _, url := range []string{`https://x/"m`, `https://x/\m`, "https://x/m\r\n"} {
		func() {
			defer func() {
				s, ok := recover().(string)
				if !ok || !strings.HasPrefix(s, "mcp: metadata URL ") {
					t.Errorf("url %q: panic %q", url, s)
				}
			}()
			_ = mcp.ProtectedResource{MetadataURL: url}.Challenge()
		}()
	}

	// La coma es un scope-token válido: no separa scopes, sólo el espacio lo hace.
	if got := (mcp.ProtectedResource{MetadataURL: "u", Scopes: []string{"a,b"}}).Challenge(); got != `Bearer resource_metadata="u", scope="a,b"` {
		t.Errorf("comma: got %q", got)
	}
}
