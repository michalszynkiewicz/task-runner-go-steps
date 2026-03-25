package runner

import "fmt"

// ValidateParams checks that the provided params match the schema.
// This is a basic implementation that checks types and required fields.
func ValidateParams(schema map[string]any, params map[string]any) []error {
	var errs []error

	props, _ := schema["properties"].(map[string]any)
	required, _ := schema["required"].([]any)

	// Check required fields are present
	for _, r := range required {
		name, _ := r.(string)
		if _, ok := params[name]; !ok {
			errs = append(errs, fmt.Errorf("missing required param %q", name))
		}
	}

	// Check types match
	for name, val := range params {
		prop, ok := props[name]
		if !ok {
			errs = append(errs, fmt.Errorf("unknown param %q", name))
			continue
		}
		propMap, _ := prop.(map[string]any)
		expectedType, _ := propMap["type"].(string)

		if err := checkType(name, val, expectedType); err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

func checkType(name string, val any, expectedType string) error {
	switch expectedType {
	case "string":
		if _, ok := val.(string); !ok {
			return fmt.Errorf("param %q: expected string, got %T", name, val)
		}
	case "boolean":
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("param %q: expected boolean, got %T", name, val)
		}
	case "integer":
		switch val.(type) {
		case int, int64, float64:
			// YAML/JSON numbers come as float64; accept them for integer fields
		default:
			return fmt.Errorf("param %q: expected integer, got %T", name, val)
		}
	case "number":
		switch val.(type) {
		case int, int64, float64:
		default:
			return fmt.Errorf("param %q: expected number, got %T", name, val)
		}
	case "array":
		if _, ok := val.([]any); !ok {
			return fmt.Errorf("param %q: expected array, got %T", name, val)
		}
	case "object":
		if _, ok := val.(map[string]any); !ok {
			return fmt.Errorf("param %q: expected object, got %T", name, val)
		}
	}
	return nil
}
