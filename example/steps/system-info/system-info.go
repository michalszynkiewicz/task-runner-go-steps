package systeminfo

import (
	"fmt"
	"strings"

	"task-runner/wasmkit"
)

// Params defines the inputs for the system-info step.
type Params struct {
	// Show detailed kernel info.
	Verbose bool `json:"verbose"`
}

// Run gathers system information using host capabilities.
// This step demonstrates WASM host function usage: command execution,
// output setting, and basic I/O — all running sandboxed in the WASM runtime.
func Run(p Params) error {
	// Use the exec capability to run a command on the host.
	result, err := wasmkit.Exec("uname", "-a")
	if err != nil {
		return fmt.Errorf("exec uname: %w", err)
	}

	uname := strings.TrimSpace(result.Stdout)
	fmt.Printf("system: %s\n", uname)

	if p.Verbose {
		// Get hostname.
		result, err = wasmkit.Exec("hostname")
		if err != nil {
			return fmt.Errorf("exec hostname: %w", err)
		}
		fmt.Printf("hostname: %s\n", strings.TrimSpace(result.Stdout))

		// Get current user.
		result, err = wasmkit.Exec("whoami")
		if err != nil {
			return fmt.Errorf("exec whoami: %w", err)
		}
		fmt.Printf("user: %s\n", strings.TrimSpace(result.Stdout))
	}

	// Set an output for downstream steps.
	if err := wasmkit.SetOutput("uname", uname); err != nil {
		return fmt.Errorf("set output: %w", err)
	}

	fmt.Println("system info collected")
	return nil
}
