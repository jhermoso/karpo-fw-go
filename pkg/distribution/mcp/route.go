package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/jhermoso/karpo-fw-go/pkg/distribution"
	"github.com/jhermoso/karpo-fw-go/pkg/domain"
)

// MaxRouteResponse es el tope de la respuesta de una ruta que RouteHandler captura.
const MaxRouteResponse = 8 << 20

// Route describe una ruta HTTP de la aplicación que una herramienta ejecuta en memoria.
type Route struct {
	// Method es GET, POST, PUT, PATCH o DELETE.
	Method string
	// Pattern es la ruta, con comodines de un segmento: "/api/v1/carriers/{id}".
	Pattern string
	// Target atiende la petición: el mux de la aplicación, ya detrás de su autorización (el
	// contexto de la llamada lleva la autorización resuelta; Target no vuelve a autenticar).
	Target http.Handler
	// IdempotencyArg es, si se da, el nombre del argumento que viaja como cabecera Idempotency-Key
	// y no como parte de la query ni del cuerpo.
	IdempotencyArg string
	// Mux es, si se da, el mux en el que está registrada la ruta con Method + " " + Pattern, y tiene
	// que ser el que decide la ruta de toda petición que recibe Target: si Target tiene otro mux por
	// encima con rutas propias, o reescribe la ruta, la guarda no ve lo que se ejecuta. Antes de llamar a Target, RouteHandler
	// comprueba que Mux lleva la petición a ese patrón; si la lleva a otro (el valor de un comodín
	// coincide con una ruta literal) o a ninguno, contesta el 404 del framework sin llamar a nada.
	// Se compara con Mux y no con Target porque Target suele estar envuelto (Authorize, trazas): con
	// el dato explícito, la guarda está o no está a la vista.
	Mux *http.ServeMux
}

// RouteHandler devuelve el manejador de una herramienta que llama en memoria a una ruta: así la
// herramienta pasa por donde pasa la REST (permisos, validación, unidad de trabajo, auditoría) y no
// hay una segunda implementación.
//
//   - Los argumentos que se llaman como un comodín de Pattern van a la ruta. Con GET, el resto va a
//     la query: un texto tal cual, un número o un booleano con su forma JSON y una lista unida por
//     comas; una lista vacía deja la clave presente y vacía (?ids=), y null o la ausencia la omiten.
//     DELETE reparte como GET y no lleva cuerpo. Con POST, PUT y PATCH, el resto es el cuerpo JSON,
//     sin transformar (un null viaja como null).
//   - Con Route.Mux, la petición sólo llega a Target si Mux la lleva al patrón de la ruta; si no,
//     el resultado es el 404 del framework (IsError) y no se ejecuta ninguna ruta.
//   - La petición hereda el contexto (autorización, actor, correlación, idioma) y de las cabeceras
//     de la llamada sólo copia Accept-Language y X-Correlation-ID; nunca Authorization. No escribe
//     en el registro de Observe de la petición exterior (distribution.WithoutObservation).
//   - 2xx con objeto: ese objeto; con lista: {"items": […]}; con otro valor: {"value": …}; sin
//     cuerpo: {}. 4xx: IsError con el cuerpo del error. 5xx (o una respuesta que no se entiende):
//     un error, que el servidor convierte en un isError con la correlación y deja en el log.
//
// Una Route mal formada es un error de programación: RouteHandler entra en pánico al construir,
// como http.ServeMux al registrar un patrón inválido. Con Mux, también si el patrón tiene un
// segmento vacío, "." o "..", o si Mux no lo tiene registrado tal cual.
func RouteHandler(route Route) ToolHandler {
	switch route.Method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		panic(fmt.Sprintf("mcp: route method %q must be GET, POST, PUT, PATCH or DELETE", route.Method))
	}
	inQuery := route.Method == http.MethodGet || route.Method == http.MethodDelete
	if route.Target == nil {
		panic("mcp: route " + route.Pattern + " has no target")
	}
	if !strings.HasPrefix(route.Pattern, "/") || strings.HasPrefix(route.Pattern, "//") || strings.ContainsAny(route.Pattern, "?# ") {
		panic(fmt.Sprintf("mcp: route pattern %q must be a path starting with a single /", route.Pattern))
	}
	segments := strings.Split(route.Pattern, "/")
	wildcards := map[string]bool{}
	for _, seg := range segments {
		name, ok := wildcard(seg)
		if !ok {
			if strings.ContainsAny(seg, "{}") {
				panic(fmt.Sprintf("mcp: route pattern %q: a wildcard must be a whole segment, got %q", route.Pattern, seg))
			}
			continue
		}
		if name == "" || strings.ContainsAny(name, "{}$.") || wildcards[name] {
			panic(fmt.Sprintf("mcp: route pattern %q has an invalid wildcard %q", route.Pattern, seg))
		}
		wildcards[name] = true
	}
	registered := route.Method + " " + route.Pattern
	if route.Mux != nil {
		route.checkMux(segments, registered)
	}

	return func(ctx context.Context, call Call) (Result, error) {
		rest := make(map[string]json.RawMessage, len(call.Arguments))
		for name, raw := range call.Arguments {
			rest[name] = raw
		}
		invalid := func(name string) (Result, error) {
			e := ArgumentError{Path: name, Reason: ReasonType}
			return Result{IsError: true, Text: "Invalid arguments: " + e.String(),
				Structured: map[string]any{"errors": []ArgumentError{e}}}, nil
		}

		path := make([]string, len(segments))
		for i, seg := range segments {
			name, ok := wildcard(seg)
			if !ok {
				path[i] = seg
				continue
			}
			value, ok := scalar(rest[name])
			// "." y ".." no son identificadores: el mux los leería como otra ruta.
			if !ok || value == "" || value == "." || value == ".." {
				return invalid(name)
			}
			path[i] = url.PathEscape(value)
			delete(rest, name)
		}
		target := strings.Join(path, "/")

		idempotencyKey := ""
		if route.IdempotencyArg != "" {
			if raw, present := rest[route.IdempotencyArg]; present && !isNull(raw) {
				value, ok := scalar(raw)
				if !ok {
					return invalid(route.IdempotencyArg)
				}
				idempotencyKey = value
			}
			delete(rest, route.IdempotencyArg)
		}

		var body []byte
		if inQuery {
			query := url.Values{}
			for name, raw := range rest {
				if isNull(raw) {
					continue
				}
				value, ok := queryValue(raw)
				if !ok {
					return invalid(name)
				}
				query.Set(name, value)
			}
			if len(query) > 0 {
				target += "?" + query.Encode()
			}
		} else {
			var err error
			if body, err = json.Marshal(rest); err != nil {
				return Result{}, fmt.Errorf("mcp: route %s %s: body: %w", route.Method, route.Pattern, err)
			}
		}

		req, err := http.NewRequestWithContext(distribution.WithoutObservation(ctx), route.Method, target, bytes.NewReader(body))
		if err != nil {
			return Result{}, fmt.Errorf("mcp: route %s %s: %w", route.Method, route.Pattern, err)
		}
		req.RequestURI = target
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for _, h := range []string{"Accept-Language", distribution.CorrelationHeader} {
			if v := call.Header.Get(h); v != "" {
				req.Header.Set(h, v)
			}
		}
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}

		rec := &recorder{header: http.Header{}}
		if route.Mux != nil {
			if _, matched := route.Mux.Handler(req); !samePattern(matched, registered) {
				distribution.WriteError(rec, req, domain.ErrNotFound)
				return route.convert(rec)
			}
		}
		route.Target.ServeHTTP(rec, req)
		return route.convert(rec)
	}
}

// samePattern compara el patrón que devuelve el mux (tal como se registró) con el de la ruta: igual
// salvo por los espacios entre el método y la ruta ("GET  /a" o "GET	/a" son "GET /a").
func samePattern(matched, registered string) bool {
	return strings.Join(strings.Fields(matched), " ") == registered
}

// checkMux comprueba al construir que Mux tiene la ruta registrada tal cual. La sonda lleva en
// cada comodín su propio nombre entre llaves: ninguna ruta literal puede contener una llave, así
// que sólo casa el patrón de la herramienta (o uno más general, que se rechaza igual).
// El patrón tiene que estar limpio: con un segmento vacío, "." o "..", el mux contestaría una
// redirección y no la ruta.
func (route Route) checkMux(segments []string, registered string) {
	probe := make([]string, len(segments))
	for i, seg := range segments {
		if seg == "." || seg == ".." || (seg == "" && i > 0 && i < len(segments)-1) {
			panic(fmt.Sprintf("mcp: route pattern %q must be a clean path to be checked against its mux", route.Pattern))
		}
		if _, ok := wildcard(seg); ok {
			probe[i] = url.PathEscape(seg)
			continue
		}
		probe[i] = seg
	}
	req, err := http.NewRequest(route.Method, strings.Join(probe, "/"), nil)
	if err != nil {
		panic(fmt.Sprintf("mcp: route %s: %v", registered, err))
	}
	if _, matched := route.Mux.Handler(req); !samePattern(matched, registered) {
		panic(fmt.Sprintf("mcp: route %s is not registered as such in its mux (it matches %q)", registered, matched))
	}
}

// convert traduce la respuesta capturada de la ruta al resultado de la herramienta.
func (route Route) convert(rec *recorder) (Result, error) {
	status := rec.status
	if status == 0 {
		status = http.StatusOK
	}
	if rec.overflow {
		return Result{}, fmt.Errorf("mcp: route %s %s: response larger than %d bytes", route.Method, route.Pattern, MaxRouteResponse)
	}
	body := bytes.TrimSpace(rec.body.Bytes())
	switch {
	case status >= 200 && status < 300:
		if len(body) == 0 {
			return Result{Structured: map[string]any{}}, nil
		}
		var v any
		if err := json.Unmarshal(body, &v); err != nil {
			return Result{}, fmt.Errorf("mcp: route %s %s: status %d with a body that is not JSON", route.Method, route.Pattern, status)
		}
		switch t := v.(type) {
		case map[string]any:
			return Result{Structured: t}, nil
		case []any:
			return Result{Structured: map[string]any{"items": t}}, nil
		}
		return Result{Structured: map[string]any{"value": v}}, nil
	case status >= 400 && status < 500:
		res := Result{IsError: true, Text: "HTTP " + strconv.Itoa(status)}
		if len(body) > 0 {
			res.Text += " " + string(body)
			var obj map[string]any
			if json.Unmarshal(body, &obj) == nil {
				res.Structured = obj
			}
		}
		return res, nil
	}
	return Result{}, fmt.Errorf("mcp: route %s %s answered status %d", route.Method, route.Pattern, status)
}

// wildcard dice si un segmento de un patrón es un comodín y cómo se llama.
func wildcard(segment string) (string, bool) {
	if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
		return segment[1 : len(segment)-1], true
	}
	return "", false
}

func isNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

// scalar da el texto de un valor escalar: un texto tal cual; un número o un booleano, con su forma
// JSON. Lo demás (ausente, null, objeto, lista) no es un escalar.
func scalar(raw json.RawMessage) (string, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return "", false
	}
	switch raw[0] {
	case '"':
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", false
		}
		return s, true
	case '{', '[', 'n':
		return "", false
	}
	return string(raw), true
}

// queryValue da el valor de un argumento en la query: un escalar, o una lista de escalares unida
// por comas (vacía: valor vacío). Un elemento con una coma no puede viajar.
func queryValue(raw json.RawMessage) (string, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '[' {
		return scalar(raw)
	}
	var list []json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return "", false
	}
	parts := make([]string, len(list))
	for i, item := range list {
		value, ok := scalar(item)
		// Una coma dentro de un elemento lo partiría en dos al otro lado.
		if !ok || strings.Contains(value, ",") {
			return "", false
		}
		parts[i] = value
	}
	return strings.Join(parts, ","), true
}

// recorder captura la respuesta de la ruta, con tope.
type recorder struct {
	header   http.Header
	status   int
	body     bytes.Buffer
	overflow bool
}

func (r *recorder) Header() http.Header { return r.header }

func (r *recorder) WriteHeader(status int) {
	// Los 1xx son informativos: el estado final llega después.
	if r.status == 0 && status >= 200 {
		r.status = status
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	if r.body.Len()+len(b) > MaxRouteResponse {
		r.overflow = true
		return len(b), nil
	}
	return r.body.Write(b)
}
