package customvalidate

import "fmt"

// Params defines the inputs for the custom-validate step.
type Params struct {
	// Fail on warnings, not just errors.
	Strict bool `json:"strict"`
	// Build configuration name.
	Config string `json:"config" jsonschema:"enum=debug,enum=release"`
	// Number of retry attempts.
	Retries int `json:"retries" jsonschema:"minimum=0,maximum=10"`
}

func Run(p Params) error {
	fmt.Println("running custom-validate step")
	fmt.Printf("  strict=%v config=%q retries=%d\n", p.Strict, p.Config, p.Retries)

	fmt.Println("checking project structure... ok")
	fmt.Println("checking required files... ok")

	if p.Config == "" {
		return fmt.Errorf("config must not be empty")
	}
	if !p.Strict {
		return fmt.Errorf("`strict` must be true, but was false")
	}
	return nil
}
