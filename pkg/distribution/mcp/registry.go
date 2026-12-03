// Package mcp es un servidor MCP (Model Context Protocol) sólo de herramientas, sin estado, sobre
// HTTP y escrito con la biblioteca estándar. No conoce ninguna entidad de la aplicación: recibe
// herramientas ya hechas (Tool) en un Registry y las sirve con NewHandler.
//
// Habla dos eras del protocolo en el mismo endpoint: la de saludo (2025-06-18 y 2025-11-25, con
// initialize) y la sin estado (2026-07-28, con server/discover). Los tipos del protocolo están
// aislados en protocol.go, legacy.go y stateless.go: quien registra herramientas sólo ve Tool,
// Call y Result. Ver docs/MCP.md.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
)

// Tool es una herramienta que el servidor ofrece.
type Tool struct {
	// Name cumple ^[a-z][a-z0-9_]{0,63}$ y no se repite en el registro.
	Name string
	// Title es el nombre para personas; opcional.
	Title string
	// Description es obligatoria: es lo que lee el modelo para decidir cuándo y cómo llamar.
	Description string
	// InputSchema es el esquema de los argumentos: un objeto del subconjunto cerrado de JSON Schema
	// que valida este paquete (ver schema.go). Se publica tal cual en tools/list.
	InputSchema map[string]any
	// ReadOnly se publica como readOnlyHint.
	ReadOnly bool
	// Destructive se publica como destructiveHint, y sólo en las herramientas que no son ReadOnly.
	Destructive bool
	// Handler atiende la llamada, con los argumentos ya validados contra InputSchema.
	Handler ToolHandler
}

// Call es una llamada a una herramienta.
type Call struct {
	// Arguments son los argumentos, ya validados contra el InputSchema de la herramienta.
	Arguments map[string]json.RawMessage
	// Header son las cabeceras de la petición MCP (una copia: cambiarla no afecta a nadie).
	Header http.Header
}

// Result es lo que una herramienta devuelve.
type Result struct {
	// Structured es el structuredContent; nil se emite como {}.
	Structured map[string]any
	// Text es el bloque content de tipo text; vacío, es el JSON de Structured.
	Text string
	// IsError marca un fallo que el modelo puede leer y corregir (un 4xx de la aplicación).
	IsError bool
}

// ToolHandler atiende una llamada. Un error devuelto (o un pánico) llega a quien llama como un
// resultado isError sin detalles internos, con el identificador de correlación, y queda en el log.
type ToolHandler func(ctx context.Context, call Call) (Result, error)

// Registry es el conjunto cerrado de herramientas de un servidor. Es inmutable: se puede compartir
// entre manejadores y peticiones.
type Registry struct {
	tools  map[string]*registered
	listed []json.RawMessage // las herramientas tal como salen en tools/list, por nombre
}

type registered struct {
	handler ToolHandler
	schema  *schema
}

var toolName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// NewRegistry valida las herramientas y las registra. Devuelve error (nunca pánico) si un nombre no
// cumple el patrón o se repite, si falta la descripción o el manejador, o si un esquema usa algo
// fuera del subconjunto admitido: un catálogo mal formado no debe llegar a servirse.
func NewRegistry(tools ...Tool) (*Registry, error) {
	r := &Registry{tools: make(map[string]*registered, len(tools))}
	sorted := append([]Tool(nil), tools...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	for _, t := range sorted {
		if !toolName.MatchString(t.Name) {
			return nil, fmt.Errorf("mcp: tool name %q must match %s", t.Name, toolName)
		}
		if _, dup := r.tools[t.Name]; dup {
			return nil, fmt.Errorf("mcp: tool %q is registered twice", t.Name)
		}
		if t.Description == "" {
			return nil, fmt.Errorf("mcp: tool %q has no description", t.Name)
		}
		if t.Handler == nil {
			return nil, fmt.Errorf("mcp: tool %q has no handler", t.Name)
		}
		// El esquema se compila desde su JSON: así lo validado es exactamente lo publicado, y un
		// cambio posterior del mapa de quien llama no altera ni lo uno ni lo otro.
		raw, err := json.Marshal(t.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("mcp: tool %q: input schema: %w", t.Name, err)
		}
		sch, err := compileRoot(raw)
		if err != nil {
			return nil, fmt.Errorf("mcp: tool %q: input schema: %w", t.Name, err)
		}
		annotations := map[string]any{"readOnlyHint": t.ReadOnly, "openWorldHint": false}
		if !t.ReadOnly {
			annotations["destructiveHint"] = t.Destructive
		}
		entry := map[string]any{"name": t.Name, "description": t.Description,
			"inputSchema": json.RawMessage(raw), "annotations": annotations}
		if t.Title != "" {
			entry["title"] = t.Title
		}
		listed, err := json.Marshal(entry)
		if err != nil {
			return nil, fmt.Errorf("mcp: tool %q: %w", t.Name, err)
		}
		r.tools[t.Name] = &registered{handler: t.Handler, schema: sch}
		r.listed = append(r.listed, listed)
	}
	if r.listed == nil {
		r.listed = []json.RawMessage{}
	}
	return r, nil
}

// Names devuelve los nombres de las herramientas, ordenados.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
