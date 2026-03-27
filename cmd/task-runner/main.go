package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: task-runner run <workflow.yaml>")
			os.Exit(1)
		}
		err = cmdRun(os.Args[2])
	case "build":
		err = cmdBuild(os.Args[2:])
	case "init-step":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: task-runner init-step <step-dir>")
			os.Exit(1)
		}
		err = initStep(os.Args[2])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: task-runner <run|build|init-step> <args>")
}

// cmdRun discovers steps, generates a dispatcher, compiles it, and executes
// the workflow.
func cmdRun(workflowPath string) error {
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

	fmt.Printf("discovered %d step(s):", len(steps))
	for _, s := range steps {
		fmt.Printf(" %s", s.Name)
	}
	fmt.Println()

	tmpDir, cleanup, err := generateDispatcher(projectDir, steps)
	if err != nil {
		return err
	}
	defer cleanup()

	binary := filepath.Join(tmpDir, "dispatcher")
	if err := goBuild(tmpDir, binary); err != nil {
		return fmt.Errorf("build: %w", err)
	}

	absWorkflow, err := filepath.Abs(workflowPath)
	if err != nil {
		return err
	}

	cmd := exec.Command(binary, "run", absWorkflow)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return err
	}
	return nil
}

// cmdBuild discovers steps, generates a dispatcher, and compiles it to a
// standalone binary.
func cmdBuild(args []string) error {
	output := "pipeline"
	var workflowPath string

	for i := 0; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			output = args[i+1]
			i++
		} else {
			workflowPath = args[i]
		}
	}

	if workflowPath == "" {
		return fmt.Errorf("usage: task-runner build [-o output] <workflow.yaml>")
	}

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

	fmt.Printf("discovered %d step(s):", len(steps))
	for _, s := range steps {
		fmt.Printf(" %s", s.Name)
	}
	fmt.Println()

	tmpDir, cleanup, err := generateDispatcher(projectDir, steps)
	if err != nil {
		return err
	}
	defer cleanup()

	if err := goBuild(tmpDir, output); err != nil {
		return fmt.Errorf("build: %w", err)
	}

	fmt.Printf("built %s\n", output)
	return nil
}
