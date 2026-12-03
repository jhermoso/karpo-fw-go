package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func noop(context.Context, Call) (Result, error) { return Result{}, nil }

func object(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "additionalProperties": false}
	if props != nil {
		s["properties"] = props
	}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func tool(name string, schema map[string]any) Tool {
	return Tool{Name: name, Description: "does " + name, InputSchema: schema, Handler: noop}
}

func TestNewRegistry_RejectsMalformedTools(t *testing.T) {
	ok := object(nil)
	cases := []struct {
		name  string
		tools []Tool
		want  string
	}{
		{"uppercase name", []Tool{{Name: "Bad", Description: "d", InputSchema: ok, Handler: noop}}, "must match"},
		{"name starting with digit", []Tool{{Name: "1x", Description: "d", InputSchema: ok, Handler: noop}}, "must match"},
		{"empty name", []Tool{{Description: "d", InputSchema: ok, Handler: noop}}, "must match"},
		{"name of 65", []Tool{{Name: "a" + strings.Repeat("b", 64), Description: "d", InputSchema: ok, Handler: noop}}, "must match"},
		{"duplicate", []Tool{tool("a", ok), tool("a", ok)}, "registered twice"},
		{"no description", []Tool{{Name: "a", InputSchema: ok, Handler: noop}}, "no description"},
		{"no handler", []Tool{{Name: "a", Description: "d", InputSchema: ok}}, "no handler"},
		{"nil schema", []Tool{{Name: "a", Description: "d", Handler: noop}}, "input schema"},
		{"schema that cannot be encoded", []Tool{tool("a", map[string]any{"type": make(chan int)})}, "input schema"},
	}
	for _, tc := range cases {
		_, err := NewRegistry(tc.tools...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one containing %q", tc.name, err, tc.want)
		}
	}
	if _, err := NewRegistry(Tool{Name: "a" + strings.Repeat("b", 63), Description: "d", InputSchema: ok, Handler: noop}); err != nil {
		t.Errorf("a name of 64 characters is valid: %v", err)
	}
}

func TestNewRegistry_RejectsSchemasOutsideTheSubset(t *testing.T) {
	str := map[string]any{"type": "string"}
	cases := []struct {
		name   string
		schema map[string]any
		want   string
	}{
		{"root is not an object", map[string]any{"type": "string"}, "root type"},
		{"root is a nullable object", map[string]any{"type": []any{"object", "null"}, "additionalProperties": false}, "root type"},
		{"missing type", map[string]any{"additionalProperties": false}, "type is required"},
		{"unknown keyword", object(map[string]any{"a": map[string]any{"type": "string", "minLength": 1}}), `"minLength" is not supported`},
		{"oneOf", object(map[string]any{"a": map[string]any{"oneOf": []any{}}}), `"oneOf" is not supported`},
		{"unknown type", object(map[string]any{"a": map[string]any{"type": "date"}}), `"date" is not supported`},
		{"type is a number", object(map[string]any{"a": map[string]any{"type": 3}}), "name or a list"},
		{"empty type list", object(map[string]any{"a": map[string]any{"type": []any{}}}), "name or a list"},
		{"repeated type", object(map[string]any{"a": map[string]any{"type": []any{"string", "string"}}}), "repeated"},
		{"property is not a schema", object(map[string]any{"a": "string"}), "a: the schema must be an object"},
		{"property schema is null", object(map[string]any{"a": nil}), "a: the schema must be an object"},
		{"object without additionalProperties", map[string]any{"type": "object"}, "additionalProperties: false"},
		{"additionalProperties true", map[string]any{"type": "object", "additionalProperties": true}, "additionalProperties: false"},
		{"nested object without additionalProperties", object(map[string]any{"a": map[string]any{"type": "object"}}), "a: an object must declare"},
		{"properties is a list", map[string]any{"type": "object", "additionalProperties": false, "properties": []any{}}, "properties must be an object"},
		{"properties is null", map[string]any{"type": "object", "additionalProperties": false, "properties": nil}, "properties must be an object"},
		{"required is not a list", map[string]any{"type": "object", "additionalProperties": false, "required": "a"}, "required must be a list"},
		{"required names a stranger", object(map[string]any{"a": str}, "b"), `"b", which is not a property`},
		{"required repeats", object(map[string]any{"a": str}, "a", "a"), `repeats "a"`},
		{"properties on a string", object(map[string]any{"a": map[string]any{"type": "string", "properties": map[string]any{}}}), "need type object"},
		{"required on a string", object(map[string]any{"a": map[string]any{"type": "string", "required": []any{}}}), "need type object"},
		{"additionalProperties on a string", object(map[string]any{"a": map[string]any{"type": "string", "additionalProperties": false}}), "need type object"},
		{"array without items", object(map[string]any{"a": map[string]any{"type": "array"}}), "must declare items"},
		{"items without array", object(map[string]any{"a": map[string]any{"type": "string", "items": str}}), "items needs type array"},
		{"items of objects", object(map[string]any{"a": map[string]any{"type": "array", "items": object(nil)}}), "a[]: items must have a primitive type"},
		{"items of arrays", object(map[string]any{"a": map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": str}}}), "primitive type"},
		{"items with unknown keyword", object(map[string]any{"a": map[string]any{"type": "array", "items": map[string]any{"type": "string", "const": "x"}}}), `"const" is not supported`},
		{"enum on an integer", object(map[string]any{"a": map[string]any{"type": "integer", "enum": []any{"1"}}}), "enum needs type"},
		{"enum on string or integer", object(map[string]any{"a": map[string]any{"type": []any{"string", "integer"}, "enum": []any{"1"}}}), "enum needs type"},
		{"enum on three types", object(map[string]any{"a": map[string]any{"type": []any{"string", "null", "integer"}, "enum": []any{"1", nil}}}), "enum needs type"},
		{"enum with a number", object(map[string]any{"a": map[string]any{"type": "string", "enum": []any{"a", 1}}}), "non-empty list of strings"},
		{"empty enum", object(map[string]any{"a": map[string]any{"type": "string", "enum": []any{}}}), "non-empty list of strings"},
		{"enum with null and type without null", object(map[string]any{"a": map[string]any{"type": "string", "enum": []any{"a", nil}}}), "if and only if"},
		{"type with null and enum without null", object(map[string]any{"a": map[string]any{"type": []any{"string", "null"}, "enum": []any{"a"}}}), "if and only if"},
	}
	for _, tc := range cases {
		_, err := NewRegistry(tool("t", tc.schema))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want one containing %q", tc.name, err, tc.want)
		}
	}
}

func TestNewRegistry_AcceptsTheWholeSubset(t *testing.T) {
	schema := object(map[string]any{
		"name":   map[string]any{"type": "string", "title": "Name", "description": "d", "format": "uuid", "pattern": "^a", "default": "x"},
		"count":  map[string]any{"type": "integer", "minimum": 0, "maximum": 10},
		"ratio":  map[string]any{"type": "number"},
		"active": map[string]any{"type": "boolean"},
		"mode":   map[string]any{"type": []any{"string", "null"}, "enum": []any{"a", "b", nil}},
		"ids":    map[string]any{"type": "array", "items": map[string]any{"type": "string", "format": "uuid"}, "maxItems": 100},
		"codes":  map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": []any{"x", "y"}}},
		"location": map[string]any{"type": []any{"object", "null"}, "additionalProperties": false,
			"properties": map[string]any{"postalCode": map[string]any{"type": "string"}}, "required": []any{"postalCode"}},
		"nothing": map[string]any{"type": "null"},
	}, "name")
	if _, err := NewRegistry(tool("t", schema)); err != nil {
		t.Fatal(err)
	}
}

func TestValidateArguments(t *testing.T) {
	schema := object(map[string]any{
		"name":   map[string]any{"type": "string"},
		"count":  map[string]any{"type": "integer"},
		"ratio":  map[string]any{"type": "number"},
		"active": map[string]any{"type": "boolean"},
		"mode":   map[string]any{"type": []any{"string", "null"}, "enum": []any{"a", "", nil}},
		"kind":   map[string]any{"type": "string", "enum": []any{"x", "y"}},
		"ids":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"codes":  map[string]any{"type": []any{"array", "null"}, "items": map[string]any{"type": "string", "enum": []any{"x"}}},
		"sizes":  map[string]any{"type": "array", "items": map[string]any{"type": []any{"integer", "null"}}},
		"location": map[string]any{"type": []any{"object", "null"}, "additionalProperties": false,
			"properties": map[string]any{"postalCode": map[string]any{"type": "string"},
				"geo": map[string]any{"type": "object", "additionalProperties": false,
					"properties": map[string]any{"lat": map[string]any{"type": "number"}}, "required": []any{"lat"}}},
			"required": []any{"postalCode"}},
		"either": map[string]any{"type": []any{"string", "integer"}},
	}, "name")
	raw, _ := json.Marshal(schema)
	s, err := compileRoot(raw)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args string
		want string // rechazos "ruta: motivo" unidos por "; "; vacío: válido
	}{
		{"minimal", `{"name":"x"}`, ""},
		{"everything", `{"name":"x","count":3,"ratio":1.5,"active":true,"mode":"a","kind":"y","ids":["a","b"],"codes":["x"],"sizes":[1,null],"location":{"postalCode":"28001","geo":{"lat":40.4}},"either":7}`, ""},
		{"missing required", `{}`, "name: required"},
		{"unknown argument", `{"name":"x","extra":1}`, "extra: unknown"},
		{"string given a number", `{"name":1}`, "name: type"},
		{"string given null", `{"name":null}`, "name: type"},
		{"integer given a string", `{"name":"x","count":"3"}`, "count: type"},
		{"integer given a decimal", `{"name":"x","count":3.5}`, "count: type"},
		{"integer given 1.0", `{"name":"x","count":1.0}`, "count: type"},
		{"integer given an exponent", `{"name":"x","count":1e3}`, "count: type"},
		{"integer given upper exponent", `{"name":"x","count":1E3}`, "count: type"},
		{"negative integer", `{"name":"x","count":-3}`, ""},
		{"number given an integer", `{"name":"x","ratio":2}`, ""},
		{"number given a string", `{"name":"x","ratio":"2"}`, "ratio: type"},
		{"number given a boolean", `{"name":"x","ratio":true}`, "ratio: type"},
		{"boolean false", `{"name":"x","active":false}`, ""},
		{"boolean given a string", `{"name":"x","active":"true"}`, "active: type"},
		{"boolean given a number", `{"name":"x","active":1}`, "active: type"},
		{"null in a nullable enum", `{"name":"x","mode":null}`, ""},
		{"empty string listed in the enum", `{"name":"x","mode":""}`, ""},
		{"empty string not in the enum", `{"name":"x","kind":""}`, "kind: enum"},
		{"value not in the enum", `{"name":"x","kind":"z"}`, "kind: enum"},
		{"enum compares exactly", `{"name":"x","kind":"X"}`, "kind: enum"},
		{"enum given a number", `{"name":"x","kind":1}`, "kind: type"},
		{"null object skips properties and required", `{"name":"x","location":null}`, ""},
		{"object missing a nested required", `{"name":"x","location":{}}`, "location.postalCode: required"},
		{"nested unknown", `{"name":"x","location":{"postalCode":"1","city":"M"}}`, "location.city: unknown"},
		{"nested type", `{"name":"x","location":{"postalCode":28001}}`, "location.postalCode: type"},
		{"two levels down", `{"name":"x","location":{"postalCode":"1","geo":{}}}`, "location.geo.lat: required"},
		{"object given a list", `{"name":"x","location":[]}`, "location: type"},
		{"object given a string", `{"name":"x","location":"x"}`, "location: type"},
		{"array given a string", `{"name":"x","ids":"a"}`, "ids: type"},
		{"array given an object", `{"name":"x","ids":{}}`, "ids: type"},
		{"array given null", `{"name":"x","ids":null}`, "ids: type"},
		{"empty array", `{"name":"x","ids":[]}`, ""},
		{"array item of the wrong type", `{"name":"x","ids":["a",2]}`, "ids[1]: type"},
		{"array item outside the enum", `{"name":"x","codes":["x","y"]}`, "codes[1]: enum"},
		{"null array skips items", `{"name":"x","codes":null}`, ""},
		{"nullable item", `{"name":"x","sizes":[null,1.5]}`, "sizes[1]: type"},
		{"type list accepts either", `{"name":"x","either":"a"}`, ""},
		{"type list rejects the rest", `{"name":"x","either":true}`, "either: type"},
		{"several, sorted by path", `{"zeta":1,"count":"x"}`, "count: type; name: required; zeta: unknown"},
	}
	for _, tc := range cases {
		var args map[string]json.RawMessage
		if err := json.Unmarshal([]byte(tc.args), &args); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var parts []string
		for _, e := range s.validateArguments(args) {
			parts = append(parts, e.String())
		}
		if got := strings.Join(parts, "; "); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestValidate_EmptyValueIsATypeError(t *testing.T) {
	s := &schema{types: map[string]bool{"string": true}}
	var errs []ArgumentError
	s.validate(nil, "a", &errs)
	if len(errs) != 1 || errs[0] != (ArgumentError{"a", ReasonType}) {
		t.Fatalf("got %v", errs)
	}
}
