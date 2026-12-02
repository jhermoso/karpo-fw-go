package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// El validador de argumentos entiende un subconjunto cerrado de JSON Schema 2020-12:
//
//   - validan: type (uno o una lista de string, integer, number, boolean, object, array, null),
//     properties, required, additionalProperties: false (obligatorio en todo objeto), items (con
//     tipo primitivo) y enum (textos y, opcionalmente, null);
//   - se publican sin validar: title, description, format, pattern, default, minimum, maximum,
//     maxItems;
//   - cualquier otra palabra clave es un error de NewRegistry.
//
// Reglas de null y enum: un valor null es válido si el tipo admite "null", y entonces no se mira
// nada más; un enum lista null si y sólo si el tipo admite "null"; y un enum compara por igualdad
// exacta de texto ("" no pertenece a un enum que no lo liste).

// Motivos de rechazo de un argumento.
const (
	ReasonUnknown  = "unknown"  // la propiedad no está en el esquema
	ReasonRequired = "required" // falta una propiedad obligatoria
	ReasonType     = "type"     // el valor no es del tipo declarado
	ReasonEnum     = "enum"     // el valor no está en la lista cerrada
)

// ArgumentError dice qué argumento no cumple el esquema y por qué.
type ArgumentError struct {
	Path   string `json:"path"`   // ruta del argumento: "location.postalCode", "ids[2]"
	Reason string `json:"reason"` // ReasonUnknown, ReasonRequired, ReasonType o ReasonEnum
}

func (e ArgumentError) String() string { return e.Path + ": " + e.Reason }

type schema struct {
	types      map[string]bool
	properties map[string]*schema
	required   []string
	items      *schema
	enum       map[string]bool // nil: sin enum
}

var (
	validTypes = map[string]bool{"string": true, "integer": true, "number": true, "boolean": true,
		"object": true, "array": true, "null": true}
	annotations = map[string]bool{"title": true, "description": true, "format": true, "pattern": true,
		"default": true, "minimum": true, "maximum": true, "maxItems": true}
)

// compileRoot compila el esquema de los argumentos de una herramienta: un objeto, y sólo un objeto.
func compileRoot(raw []byte) (*schema, error) {
	s, err := compile(raw, "", false)
	if err != nil {
		return nil, err
	}
	if len(s.types) != 1 || !s.types["object"] {
		return nil, errors.New(`the root type must be "object"`)
	}
	return s, nil
}

func at(path string) string {
	if path == "" {
		return "root"
	}
	return path
}

// compile valida un esquema contra el subconjunto y lo deja listo para validar valores. primitive
// exige un tipo primitivo (el de los elementos de una lista).
func compile(raw []byte, path string, primitive bool) (*schema, error) {
	var kw map[string]json.RawMessage
	if err := json.Unmarshal(raw, &kw); err != nil || kw == nil {
		return nil, fmt.Errorf("%s: the schema must be an object", at(path))
	}
	for k := range kw {
		switch k {
		case "type", "properties", "required", "additionalProperties", "items", "enum":
		default:
			if !annotations[k] {
				return nil, fmt.Errorf("%s: keyword %q is not supported", at(path), k)
			}
		}
	}
	s := &schema{types: map[string]bool{}}

	rawType, ok := kw["type"]
	if !ok {
		return nil, fmt.Errorf("%s: type is required", at(path))
	}
	var names []string
	var one string
	if err := json.Unmarshal(rawType, &one); err == nil {
		names = []string{one}
	} else if err := json.Unmarshal(rawType, &names); err != nil || len(names) == 0 {
		return nil, fmt.Errorf("%s: type must be a name or a list of names", at(path))
	}
	for _, n := range names {
		if !validTypes[n] {
			return nil, fmt.Errorf("%s: type %q is not supported", at(path), n)
		}
		if s.types[n] {
			return nil, fmt.Errorf("%s: type %q is repeated", at(path), n)
		}
		if primitive && (n == "object" || n == "array") {
			return nil, fmt.Errorf("%s: items must have a primitive type", at(path))
		}
		s.types[n] = true
	}

	rawAdditional, hasAdditional := kw["additionalProperties"]
	rawProperties, hasProperties := kw["properties"]
	rawRequired, hasRequired := kw["required"]
	if s.types["object"] {
		if !hasAdditional || string(bytes.TrimSpace(rawAdditional)) != "false" {
			return nil, fmt.Errorf("%s: an object must declare additionalProperties: false", at(path))
		}
		s.properties = map[string]*schema{}
		if hasProperties {
			var props map[string]json.RawMessage
			if err := json.Unmarshal(rawProperties, &props); err != nil || props == nil {
				return nil, fmt.Errorf("%s: properties must be an object", at(path))
			}
			for name, sub := range props {
				child, err := compile(sub, join(path, name), false)
				if err != nil {
					return nil, err
				}
				s.properties[name] = child
			}
		}
		if hasRequired {
			if err := json.Unmarshal(rawRequired, &s.required); err != nil {
				return nil, fmt.Errorf("%s: required must be a list of names", at(path))
			}
			seen := map[string]bool{}
			for _, name := range s.required {
				if s.properties[name] == nil {
					return nil, fmt.Errorf("%s: required names %q, which is not a property", at(path), name)
				}
				if seen[name] {
					return nil, fmt.Errorf("%s: required repeats %q", at(path), name)
				}
				seen[name] = true
			}
		}
	} else if hasAdditional || hasProperties || hasRequired {
		return nil, fmt.Errorf("%s: properties, required and additionalProperties need type object", at(path))
	}

	rawItems, hasItems := kw["items"]
	switch {
	case s.types["array"] && !hasItems:
		return nil, fmt.Errorf("%s: an array must declare items", at(path))
	case !s.types["array"] && hasItems:
		return nil, fmt.Errorf("%s: items needs type array", at(path))
	case hasItems:
		items, err := compile(rawItems, path+"[]", true)
		if err != nil {
			return nil, err
		}
		s.items = items
	}

	if rawEnum, ok := kw["enum"]; ok {
		if !s.types["string"] || len(s.types) > 2 || (len(s.types) == 2 && !s.types["null"]) {
			return nil, fmt.Errorf(`%s: enum needs type "string" or ["string", "null"]`, at(path))
		}
		var values []*string
		if err := json.Unmarshal(rawEnum, &values); err != nil || len(values) == 0 {
			return nil, fmt.Errorf("%s: enum must be a non-empty list of strings (and null)", at(path))
		}
		s.enum = map[string]bool{}
		hasNull := false
		for _, v := range values {
			if v == nil {
				hasNull = true
				continue
			}
			s.enum[*v] = true
		}
		if hasNull != s.types["null"] {
			return nil, fmt.Errorf(`%s: enum lists null if and only if type includes "null"`, at(path))
		}
	}
	return s, nil
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// validateArguments valida los argumentos de una llamada contra el esquema raíz. Devuelve los
// rechazos ordenados por ruta; ninguno si los argumentos cumplen.
func (s *schema) validateArguments(args map[string]json.RawMessage) []ArgumentError {
	var errs []ArgumentError
	s.validateObject(args, "", &errs)
	sort.SliceStable(errs, func(i, j int) bool { return errs[i].Path < errs[j].Path })
	return errs
}

func (s *schema) validateObject(obj map[string]json.RawMessage, path string, errs *[]ArgumentError) {
	for name, raw := range obj {
		child := s.properties[name]
		if child == nil {
			*errs = append(*errs, ArgumentError{join(path, name), ReasonUnknown})
			continue
		}
		child.validate(raw, join(path, name), errs)
	}
	for _, name := range s.required {
		if _, ok := obj[name]; !ok {
			*errs = append(*errs, ArgumentError{join(path, name), ReasonRequired})
		}
	}
}

func (s *schema) validate(raw json.RawMessage, path string, errs *[]ArgumentError) {
	raw = bytes.TrimSpace(raw)
	fail := func(reason string) { *errs = append(*errs, ArgumentError{path, reason}) }
	if len(raw) == 0 {
		fail(ReasonType)
		return
	}
	switch raw[0] {
	case 'n': // null: si el tipo lo admite es válido, y no se mira nada más
		if !s.types["null"] {
			fail(ReasonType)
		}
	case 't', 'f':
		if !s.types["boolean"] {
			fail(ReasonType)
		}
	case '"':
		if !s.types["string"] {
			fail(ReasonType)
			return
		}
		if s.enum != nil {
			var v string
			if err := json.Unmarshal(raw, &v); err != nil || !s.enum[v] {
				fail(ReasonEnum)
			}
		}
	case '{':
		if !s.types["object"] {
			fail(ReasonType)
			return
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			fail(ReasonType)
			return
		}
		s.validateObject(obj, path, errs)
	case '[':
		if !s.types["array"] {
			fail(ReasonType)
			return
		}
		var list []json.RawMessage
		if err := json.Unmarshal(raw, &list); err != nil {
			fail(ReasonType)
			return
		}
		for i, item := range list {
			s.items.validate(item, path+"["+strconv.Itoa(i)+"]", errs)
		}
	default: // número
		// Un entero es un número escrito sin parte decimal ni exponente: 1.0 y 1e3 no lo son.
		if !s.types["number"] && !(s.types["integer"] && !strings.ContainsAny(string(raw), ".eE")) {
			fail(ReasonType)
		}
	}
}
