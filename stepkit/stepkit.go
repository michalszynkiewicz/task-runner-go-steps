package stepkit

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
)

// Execute is the entry point for a step. The step author calls this from main()
// with their typed Run function. The framework handles schema export and param
// deserialization automatically.
//
// Modes:
//   - --schema: prints JSON schema of P to stdout
//   - default:  reads JSON params from stdin, deserializes into P, calls runFn
func Execute[P any](runFn func(P) error) {
	if len(os.Args) > 1 && os.Args[1] == "--schema" {
		schema := Schema[P]()
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(schema); err != nil {
			fmt.Fprintf(os.Stderr, "failed to encode schema: %v\n", err)
			os.Exit(1)
		}
		return
	}

	var params P
	if err := json.NewDecoder(os.Stdin).Decode(&params); err != nil {
		fmt.Fprintf(os.Stderr, "failed to decode params: %v\n", err)
		os.Exit(1)
	}

	if err := runFn(params); err != nil {
		fmt.Fprintf(os.Stderr, "step failed: %v\n", err)
		os.Exit(1)
	}
}

// Schema returns a JSON-Schema-like map describing the fields of P.
// P must be a struct.
func Schema[P any]() map[string]any {
	var zero P
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return structSchema(t)
}

func structSchema(t reflect.Type) map[string]any {
	props := map[string]any{}
	required := []string{}

	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}

		name := f.Tag.Get("json")
		if name == "" || name == "-" {
			name = f.Name
		}

		prop := typeSchema(f.Type)

		if desc := f.Tag.Get("desc"); desc != "" {
			prop["description"] = desc
		}

		props[name] = prop
		required = append(required, name)
	}

	return map[string]any{
		"type":       "object",
		"properties": props,
		"required":   required,
	}
}

func typeSchema(t reflect.Type) map[string]any {
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return map[string]any{"type": "integer"}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice:
		return map[string]any{
			"type":  "array",
			"items": typeSchema(t.Elem()),
		}
	case reflect.Struct:
		return structSchema(t)
	case reflect.Ptr:
		return typeSchema(t.Elem())
	default:
		return map[string]any{"type": "string"}
	}
}
