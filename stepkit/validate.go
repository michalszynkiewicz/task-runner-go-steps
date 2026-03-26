package stepkit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ValidateParams validates the given params against the JSON schema bytes.
// Returns a list of validation errors, or nil if valid.
func ValidateParams(schemaJSON []byte, params map[string]any) []error {
	schema, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		return []error{fmt.Errorf("parse schema: %w", err)}
	}

	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("schema.json", schema); err != nil {
		return []error{fmt.Errorf("add schema resource: %w", err)}
	}

	compiled, err := compiler.Compile("schema.json")
	if err != nil {
		return []error{fmt.Errorf("compile schema: %w", err)}
	}

	// Convert params through JSON to normalize types (ensures YAML int → JSON number)
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return []error{fmt.Errorf("marshal params: %w", err)}
	}

	var normalized any
	if err := json.Unmarshal(paramsJSON, &normalized); err != nil {
		return []error{fmt.Errorf("normalize params: %w", err)}
	}

	err = compiled.Validate(normalized)
	if err == nil {
		return nil
	}

	validationErr, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return []error{err}
	}

	var errs []error
	collectErrors(validationErr, &errs)
	return errs
}

// collectErrors recursively walks the validation error tree to find leaf errors.
func collectErrors(ve *jsonschema.ValidationError, errs *[]error) {
	if len(ve.Causes) == 0 {
		msg := ve.Error()
		msg = strings.TrimPrefix(msg, "jsonschema: ")
		*errs = append(*errs, fmt.Errorf("%s", msg))
		return
	}
	for _, cause := range ve.Causes {
		collectErrors(cause, errs)
	}
}
