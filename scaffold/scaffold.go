package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Result holds the scaffolded temp directory and a cleanup function.
type Result struct {
	Dir     string
	Cleanup func()
}

// Setup creates a temp build directory with a generated go.mod and copies
// all .go files from stepSrcDir into it. The generated go.mod has a replace
// directive pointing to the wasmed-task-runner module root so that the step
// can import stepkit.
func Setup(stepSrcDir string) (*Result, error) {
	absStepDir, err := filepath.Abs(stepSrcDir)
	if err != nil {
		return nil, fmt.Errorf("scaffold: resolve step dir: %w", err)
	}

	root := runnerRoot()

	tmpDir, err := os.MkdirTemp("", "wasmed-step-*")
	if err != nil {
		return nil, fmt.Errorf("scaffold: create temp dir: %w", err)
	}
	cleanup := func() { os.RemoveAll(tmpDir) }

	goMod := fmt.Sprintf("module step\n\ngo 1.25.6\n\nrequire wasmed-task-runner v0.0.0\n\nreplace wasmed-task-runner => %s\n", root)
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644); err != nil {
		cleanup()
		return nil, fmt.Errorf("scaffold: write go.mod: %w", err)
	}

	entries, err := os.ReadDir(absStepDir)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("scaffold: read step dir: %w", err)
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(absStepDir, e.Name()))
		if err != nil {
			cleanup()
			return nil, fmt.Errorf("scaffold: read %s: %w", e.Name(), err)
		}
		if err := os.WriteFile(filepath.Join(tmpDir, e.Name()), data, 0644); err != nil {
			cleanup()
			return nil, fmt.Errorf("scaffold: write %s: %w", e.Name(), err)
		}
	}

	// Generate main() that wires up stepkit
	mainGo := `package main

import "wasmed-task-runner/stepkit"

func main() { stepkit.Execute(Run) }
`
	if err := os.WriteFile(filepath.Join(tmpDir, "zz_stepkit_main.go"), []byte(mainGo), 0644); err != nil {
		cleanup()
		return nil, fmt.Errorf("scaffold: write main: %w", err)
	}

	// Resolve transitive dependencies
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = tmpDir
	tidy.Stderr = os.Stderr
	if err := tidy.Run(); err != nil {
		cleanup()
		return nil, fmt.Errorf("scaffold: go mod tidy: %w", err)
	}

	return &Result{Dir: tmpDir, Cleanup: cleanup}, nil
}

// runnerRoot returns the absolute path to the wasmed-task-runner module root,
// derived from the location of this source file at compile time.
func runnerRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(thisFile))
}
