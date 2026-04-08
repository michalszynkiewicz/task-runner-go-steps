package main

import (
	"fmt"
	"os"
	"path/filepath"

	"task-runner/stepkit"
)

// cmdWASMRun discovers steps, compiles each to WASM, extracts schemas,
// and executes the workflow in the WASM sandbox.
func cmdWASMRun(workflowPath string) error {
	projectDir, err := os.Getwd()
	if err != nil {
		return err
	}

	steps, err := discoverSteps(projectDir)
	if err != nil {
		return err
	}
	if len(steps) == 0 {
		return fmt.Errorf("no steps found in steps/")
	}

	projectModule, err := readModulePath(filepath.Join(projectDir, "go.mod"))
	if err != nil {
		return err
	}

	fmt.Printf("discovered %d step(s):", len(steps))
	for _, s := range steps {
		fmt.Printf(" %s", s.Name)
	}
	fmt.Println()

	runner := stepkit.NewWASMRunner()

	for _, s := range steps {
		fmt.Printf("compiling %s to wasm...\n", s.Name)

		wasmPath, err := generateWASMStep(projectDir, projectModule, s)
		if err != nil {
			return fmt.Errorf("compile %s: %w", s.Name, err)
		}

		wasmBytes, err := os.ReadFile(wasmPath)
		if err != nil {
			return fmt.Errorf("read %s: %w", wasmPath, err)
		}

		schemaJSON, err := extractStepSchema(projectDir, projectModule, s)
		if err != nil {
			return fmt.Errorf("schema %s: %w", s.Name, err)
		}

		runner.RegisterWASM(s.Name, wasmBytes, schemaJSON)
	}

	absWorkflow, err := filepath.Abs(workflowPath)
	if err != nil {
		return err
	}

	return runner.RunWorkflow(absWorkflow)
}

// cmdWASMBuild compiles all discovered steps to .wasm files in build/.
func cmdWASMBuild(args []string) error {
	var workflowPath string
	for _, arg := range args {
		if arg != "" {
			workflowPath = arg
		}
	}
	_ = workflowPath // workflow path optional for build-only

	projectDir, err := os.Getwd()
	if err != nil {
		return err
	}

	steps, err := discoverSteps(projectDir)
	if err != nil {
		return err
	}
	if len(steps) == 0 {
		return fmt.Errorf("no steps found in steps/")
	}

	projectModule, err := readModulePath(filepath.Join(projectDir, "go.mod"))
	if err != nil {
		return err
	}

	fmt.Printf("discovered %d step(s):", len(steps))
	for _, s := range steps {
		fmt.Printf(" %s", s.Name)
	}
	fmt.Println()

	for _, s := range steps {
		fmt.Printf("compiling %s to wasm...\n", s.Name)
		wasmPath, err := generateWASMStep(projectDir, projectModule, s)
		if err != nil {
			return fmt.Errorf("compile %s: %w", s.Name, err)
		}
		fmt.Printf("  -> %s\n", wasmPath)
	}

	fmt.Println("wasm build complete")
	return nil
}
