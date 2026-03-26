package stepkit

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/invopop/jsonschema"
	"gopkg.in/yaml.v3"
)

// Runner holds the step registry and executes workflows.
type Runner struct {
	steps map[string]*stepEntry
}

type stepEntry struct {
	schemaJSON []byte
	schema     *jsonschema.Schema
	run        func(json.RawMessage) error
}

// NewRunner creates an empty runner.
func NewRunner() *Runner {
	return &Runner{steps: make(map[string]*stepEntry)}
}

// Register adds a step to the runner's registry. P is the params type.
func Register[P any](r *Runner, name string, runFn func(P) error) {
	schema := Schema[P]()
	schemaJSON, _ := json.Marshal(schema)

	r.steps[name] = &stepEntry{
		schemaJSON: schemaJSON,
		schema:     schema,
		run: func(paramsJSON json.RawMessage) error {
			var p P
			if err := json.Unmarshal(paramsJSON, &p); err != nil {
				return fmt.Errorf("decode params: %w", err)
			}
			return runFn(p)
		},
	}
}

// Schema returns a JSON Schema for the type P.
func Schema[P any]() *jsonschema.Schema {
	r := &jsonschema.Reflector{}
	var zero P
	return r.Reflect(zero)
}

// Main is the CLI entry point. Usage:
//
//	<binary> run <workflow.yaml>
//	<binary> schema <step-name>
//	<binary> example <step-name>
func (r *Runner) Main(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: <binary> <run|schema|example> <arg>")
	}

	switch args[0] {
	case "run":
		return r.runWorkflow(args[1])
	case "schema":
		return r.printSchema(args[1])
	case "example":
		return r.printExample(args[1])
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func (r *Runner) printSchema(name string) error {
	step, ok := r.steps[name]
	if !ok {
		return fmt.Errorf("unknown step: %s", name)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(json.RawMessage(step.schemaJSON))
}

func (r *Runner) printExample(name string) error {
	step, ok := r.steps[name]
	if !ok {
		return fmt.Errorf("unknown step: %s", name)
	}
	fmt.Printf("- step:\n    name: %s\n    extension: %s\n    params:\n", name, name)
	example := ExampleYAML(step.schema)
	for _, line := range splitLines(example) {
		fmt.Printf("      %s\n", line)
	}
	return nil
}

// --- workflow execution ---

type workflow struct {
	Steps []stepEntry_ `yaml:"steps"`
}

type stepEntry_ struct {
	Step stepDef `yaml:"step"`
}

type stepDef struct {
	Name      string         `yaml:"name"`
	Extension string         `yaml:"extension"`
	Params    map[string]any `yaml:"params"`
}

func (r *Runner) runWorkflow(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read workflow: %w", err)
	}

	var wf workflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return fmt.Errorf("parse workflow: %w", err)
	}

	// Phase 1: Validate all steps up front
	fmt.Println("=== validating workflow ===")
	var validationErrors []string

	for _, entry := range wf.Steps {
		s := entry.Step
		if s.Name == "" {
			validationErrors = append(validationErrors, "step has no name")
			continue
		}
		if s.Extension == "" {
			validationErrors = append(validationErrors, fmt.Sprintf("step %q: missing 'extension' field", s.Name))
			continue
		}
		step, ok := r.steps[s.Extension]
		if !ok {
			validationErrors = append(validationErrors, fmt.Sprintf("step %q: unknown extension %q", s.Name, s.Extension))
			continue
		}
		if errs := ValidateParams(step.schemaJSON, s.Params); len(errs) > 0 {
			for _, e := range errs {
				validationErrors = append(validationErrors, fmt.Sprintf("step %q: %v", s.Name, e))
			}
		}
	}

	if len(validationErrors) > 0 {
		fmt.Fprintf(os.Stderr, "workflow validation failed:\n")
		for _, e := range validationErrors {
			fmt.Fprintf(os.Stderr, "  - %s\n", e)
		}
		return fmt.Errorf("%d validation error(s)", len(validationErrors))
	}
	fmt.Println("validation ok")

	// Phase 2: Execute steps
	for _, entry := range wf.Steps {
		s := entry.Step
		fmt.Printf("\n=== step: %s ===\n", s.Name)

		paramsJSON, err := json.Marshal(s.Params)
		if err != nil {
			return fmt.Errorf("step %s: marshal params: %w", s.Name, err)
		}

		step := r.steps[s.Extension]
		if err := step.run(paramsJSON); err != nil {
			return fmt.Errorf("step %s: %w", s.Name, err)
		}

		fmt.Printf("=== step %s: done ===\n", s.Name)
	}

	return nil
}

func splitLines(s string) []string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}
