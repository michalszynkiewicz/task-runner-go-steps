package stepkit

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/invopop/jsonschema"
)

// Execute is the entry point for a step. The step author calls this from main()
// with their typed Run function. The framework handles schema export and param
// deserialization automatically.
//
// Modes:
//   - --schema: prints JSON schema of P to stdout
//   - default:  reads JSON params from stdin, deserializes into P, calls runFn
func Execute[P any](runFn func(P) error) {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--schema":
			schema := Schema[P]()
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(schema); err != nil {
				fmt.Fprintf(os.Stderr, "failed to encode schema: %v\n", err)
				os.Exit(1)
			}
			return
		case "--example":
			schema := Schema[P]()
			example := ExampleYAML(schema)
			fmt.Print(example)
			return
		}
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

// Schema returns a JSON Schema for the type P using invopop/jsonschema.
func Schema[P any]() *jsonschema.Schema {
	r := &jsonschema.Reflector{}
	var zero P
	return r.Reflect(zero)
}
