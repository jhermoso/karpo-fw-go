package mcp_test

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/jhermoso/karpo-fw-go/pkg/distribution"
	"github.com/jhermoso/karpo-fw-go/pkg/distribution/mcp"
)

// hits cuenta qué patrón del mux atendió cada petición.
type hits struct {
	patterns []string
	last     *http.Request
	body     string
}

func (h *hits) handle(mux *http.ServeMux, pattern string, status int) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		h.patterns, h.last, h.body = append(h.patterns, r.Pattern), r, string(b)
		if status == http.StatusNoContent {
			w.WriteHeader(status)
			return
		}
		distribution.WriteJSON(w, status, map[string]any{"pattern": r.Pattern, "id": r.PathValue("id")})
	})
}

func TestRouteHandler_DeleteAndPatch(t *testing.T) {
	var h hits
	mux := http.NewServeMux()
	h.handle(mux, "DELETE /api/carriers/{id}", http.StatusNoContent)
	h.handle(mux, "PATCH /api/carriers/{id}", http.StatusOK)

	// DELETE: el comodín a la ruta, el resto a la query como en GET, sin cuerpo; 204 es {}.
	del := mcp.RouteHandler(mcp.Route{Method: "DELETE", Pattern: "/api/carriers/{id}", Target: mux, IdempotencyArg: "idempotencyKey"})
	res, err := del(context.Background(), args(t, `{"id":"c 1","reason":"dup","ids":["a","b"],"gone":null,"idempotencyKey":"k-9"}`))
	if err != nil || res.IsError || res.Structured == nil || len(res.Structured) != 0 {
		t.Fatalf("delete: %+v, %v", res, err)
	}
	r := h.last
	if r.Method != "DELETE" || r.PathValue("id") != "c 1" || h.body != "" || r.Header.Get("Content-Type") != "" {
		t.Errorf("delete saw %s %s body %q headers %v", r.Method, r.RequestURI, h.body, r.Header)
	}
	if want := map[string][]string{"reason": {"dup"}, "ids": {"a,b"}}; !reflect.DeepEqual(map[string][]string(r.URL.Query()), want) {
		t.Errorf("delete query %v, want %v", r.URL.Query(), want)
	}
	if r.Header.Get("Idempotency-Key") != "k-9" {
		t.Errorf("delete idempotency key %q", r.Header.Get("Idempotency-Key"))
	}
	// Un objeto no viaja en la query.
	if res, err := del(context.Background(), args(t, `{"id":"c1","filter":{"a":1}}`)); err != nil || !res.IsError {
		t.Errorf("object in a DELETE query: %+v, %v", res, err)
	}

	// PATCH: el comodín a la ruta, el resto al cuerpo JSON, sin transformar.
	patch := mcp.RouteHandler(mcp.Route{Method: "PATCH", Pattern: "/api/carriers/{id}", Target: mux})
	res, err = patch(context.Background(), args(t, `{"id":"c2","name":null,"tags":[]}`))
	if err != nil || res.IsError || res.Structured["id"] != "c2" {
		t.Fatalf("patch: %+v, %v", res, err)
	}
	if h.last.Method != "PATCH" || h.body != `{"name":null,"tags":[]}` || h.last.URL.RawQuery != "" ||
		h.last.Header.Get("Content-Type") != "application/json" {
		t.Errorf("patch saw %s %s body %q", h.last.Method, h.last.RequestURI, h.body)
	}
}

// guardMux es el caso de la petición de Theros: la ruta de la herramienta y una literal hermana.
func guardMux(h *hits) *http.ServeMux {
	mux := http.NewServeMux()
	h.handle(mux, "GET /api/v1/carriers/{id}", http.StatusOK)
	h.handle(mux, "GET /api/v1/carriers/export", http.StatusOK)
	h.handle(mux, "DELETE /api/v1/carriers/{id}", http.StatusNoContent)
	h.handle(mux, "DELETE /api/v1/carriers/purge", http.StatusNoContent)
	h.handle(mux, "GET /api/v1/carriers/{id}/", http.StatusOK)
	return mux
}

// wantNotFound comprueba el 404 del framework y que no se ejecutó ninguna ruta.
func wantNotFound(t *testing.T, name string, h *hits, res mcp.Result, err error) {
	t.Helper()
	if err != nil || !res.IsError || !strings.HasPrefix(res.Text, "HTTP 404 ") || res.Structured["status"] != float64(404) {
		t.Errorf("%s: got %+v, %v; want the framework's 404", name, res, err)
	}
	if len(h.patterns) != 0 {
		t.Errorf("%s: routes ran: %v", name, h.patterns)
	}
}

func TestRouteHandler_MuxGuard(t *testing.T) {
	var h hits
	mux := guardMux(&h)
	// Target envuelto, como en una aplicación: la guarda mira Mux, no Target.
	target := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { mux.ServeHTTP(w, r) })
	get := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: target, Mux: mux})

	// Un valor normal ejecuta la ruta de la herramienta.
	res, err := get(context.Background(), args(t, `{"id":"7"}`))
	if err != nil || res.IsError || res.Structured["pattern"] != "GET /api/v1/carriers/{id}" || res.Structured["id"] != "7" {
		t.Fatalf("id 7: %+v, %v", res, err)
	}
	// Una barra escapada sigue siendo un valor del comodín de la herramienta.
	h.patterns = nil
	res, err = get(context.Background(), args(t, `{"id":"a/b"}`))
	if err != nil || res.IsError || res.Structured["id"] != "a/b" || !reflect.DeepEqual(h.patterns, []string{"GET /api/v1/carriers/{id}"}) {
		t.Errorf("id a/b: %+v, %v, ran %v", res, err, h.patterns)
	}

	// El valor igual al literal registrado: 404 y no se ejecuta ninguna ruta.
	h.patterns = nil
	res, err = get(context.Background(), args(t, `{"id":"export"}`))
	wantNotFound(t, "id export", &h, res, err)

	// Lo mismo con DELETE y su literal.
	del := mcp.RouteHandler(mcp.Route{Method: "DELETE", Pattern: "/api/v1/carriers/{id}", Target: target, Mux: mux})
	res, err = del(context.Background(), args(t, `{"id":"purge"}`))
	wantNotFound(t, "delete purge", &h, res, err)
	if res, err = del(context.Background(), args(t, `{"id":"7"}`)); err != nil || res.IsError {
		t.Errorf("delete 7: %+v, %v", res, err)
	}

	// Sin Mux no hay guarda: es el comportamiento de siempre, documentado.
	h.patterns = nil
	unguarded := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: target})
	if res, err = unguarded(context.Background(), args(t, `{"id":"export"}`)); err != nil || res.Structured["pattern"] != "GET /api/v1/carriers/export" {
		t.Errorf("unguarded: %+v, %v", res, err)
	}
}

func TestRouteHandler_MuxGuardTrailingSlash(t *testing.T) {
	// El patrón con barra final es otra ruta: la guarda lo distingue en los dos sentidos.
	var h hits
	mux := guardMux(&h)
	slash := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/v1/carriers/{id}/", Target: mux, Mux: mux})
	res, err := slash(context.Background(), args(t, `{"id":"7"}`))
	if err != nil || res.IsError || res.Structured["pattern"] != "GET /api/v1/carriers/{id}/" {
		t.Errorf("trailing slash pattern: %+v, %v", res, err)
	}

	// Una barra final no se puede añadir desde los argumentos: viaja escapada dentro del valor.
	h.patterns = nil
	get := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: mux, Mux: mux})
	res, err = get(context.Background(), args(t, `{"id":"7/"}`))
	if err != nil || res.IsError || res.Structured["id"] != "7/" || !reflect.DeepEqual(h.patterns, []string{"GET /api/v1/carriers/{id}"}) {
		t.Errorf("id 7/: %+v, %v, ran %v", res, err, h.patterns)
	}

	// Un mux que sólo tiene la ruta con barra final no tiene la de la herramienta: pánico al construir.
	only := http.NewServeMux()
	only.HandleFunc("GET /api/v1/carriers/{id}/", func(http.ResponseWriter, *http.Request) {})
	wantPanic(t, "only the trailing slash route", mcp.Route{Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: only, Mux: only})
}

func wantPanic(t *testing.T, name string, route mcp.Route) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: want a panic", name)
		}
	}()
	mcp.RouteHandler(route)
}

func TestRouteHandler_MuxGuardPanicsOnAnUnregisteredPattern(t *testing.T) {
	var h hits
	mux := guardMux(&h)
	noMethod := http.NewServeMux()
	noMethod.HandleFunc("/api/v1/carriers/{id}", func(http.ResponseWriter, *http.Request) {})
	subtree := http.NewServeMux()
	subtree.HandleFunc("GET /api/", func(http.ResponseWriter, *http.Request) {})
	host := http.NewServeMux()
	host.HandleFunc("GET example.com/api/v1/carriers/{id}", func(http.ResponseWriter, *http.Request) {})
	for name, route := range map[string]mcp.Route{
		"not registered":            {Method: "GET", Pattern: "/api/v1/other/{id}", Target: mux, Mux: mux},
		"other method":              {Method: "PUT", Pattern: "/api/v1/carriers/{id}", Target: mux, Mux: mux},
		"other wildcard name":       {Method: "GET", Pattern: "/api/v1/carriers/{key}", Target: mux, Mux: mux},
		"the literal":               {Method: "GET", Pattern: "/api/v1/carriers/{export}", Target: mux, Mux: mux},
		"registered without method": {Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: noMethod, Mux: noMethod},
		"only a subtree":            {Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: subtree, Mux: subtree},
		"host pattern":              {Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: host, Mux: host},
		"empty segment":             {Method: "GET", Pattern: "/api//carriers/{id}", Target: mux, Mux: mux},
		"dot segment":               {Method: "GET", Pattern: "/api/./carriers/{id}", Target: mux, Mux: mux},
		"dot dot segment":           {Method: "GET", Pattern: "/api/v1/../v1/carriers/{id}", Target: mux, Mux: mux},
	} {
		wantPanic(t, name, route)
	}
	if len(h.patterns) != 0 {
		t.Errorf("building ran routes: %v", h.patterns)
	}
}

func TestRouteHandler_MuxGuardIgnoresSpacingInTheRegistration(t *testing.T) {
	var h hits
	mux := http.NewServeMux()
	h.handle(mux, "GET  /api/v1/carriers/{id}", http.StatusOK)
	h.handle(mux, "GET	/api/v1/carriers/export", http.StatusOK)
	get := mcp.RouteHandler(mcp.Route{Method: "GET", Pattern: "/api/v1/carriers/{id}", Target: mux, Mux: mux})
	if res, err := get(context.Background(), args(t, `{"id":"7"}`)); err != nil || res.IsError {
		t.Errorf("id 7: %+v, %v", res, err)
	}
	h.patterns = nil
	res, err := get(context.Background(), args(t, `{"id":"export"}`))
	wantNotFound(t, "id export", &h, res, err)
}
