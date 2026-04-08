package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"text/template"
)

// wasmMainTmpl generates a main.go wrapper for a single WASM step.
// It reads JSON params from stdin, calls the step's Run function, and exits.
var wasmMainTmpl = template.Must(template.New("wasm_main").Parse(`package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	step "{{ .ProjectModule }}/steps/{{ .StepName }}"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read params: %v\n", err)
		os.Exit(1)
	}

	var p step.Params
	if err := json.Unmarshal(data, &p); err != nil {
		fmt.Fprintf(os.Stderr, "decode params: %v\n", err)
		os.Exit(1)
	}

	if err := step.Run(p); err != nil {
		fmt.Fprintf(os.Stderr, "step error: %v\n", err)
		os.Exit(1)
	}
}
`))

// wasmSchemaTmpl generates a native binary that prints the JSON schema for a step.
// This runs natively (not WASM) to extract schema via reflection.
var wasmSchemaTmpl = template.Must(template.New("wasm_schema").Parse(`package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/invopop/jsonschema"
	step "{{ .ProjectModule }}/steps/{{ .StepName }}"
)

func main() {
	r := &jsonschema.Reflector{}
	var zero step.Params
	schema := r.Reflect(zero)
	data, err := json.Marshal(schema)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Stdout.Write(data)
}
`))

type wasmTmplData struct {
	ProjectModule string
	StepName      string
}

// generateWASMStep creates a temp directory with a main.go wrapper for one step,
// compiles it to WASM, and returns the path to the .wasm file.
func generateWASMStep(projectDir string, projectModule string, s stepInfo) (wasmPath string, err error) {
	tmpDir, err := os.MkdirTemp("", "wasm-step-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	data := wasmTmplData{ProjectModule: projectModule, StepName: s.Name}

	// Write main.go wrapper.
	mainPath := filepath.Join(tmpDir, "main.go")
	f, err := os.Create(mainPath)
	if err != nil {
		return "", err
	}
	if err := wasmMainTmpl.Execute(f, data); err != nil {
		f.Close()
		return "", fmt.Errorf("generate wasm main.go: %w", err)
	}
	f.Close()

	absProjectDir, err := filepath.Abs(projectDir)
	if err != nil {
		return "", err
	}

	// Write go.mod.
	goMod := fmt.Sprintf(`module _wasm_step

go 1.25.6

require %s v0.0.0

replace (
	%s => %s
	task-runner => %s
)
`, projectModule, projectModule, absProjectDir, taskRunnerModuleRoot())

	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644); err != nil {
		return "", err
	}

	// Resolve deps.
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = tmpDir
	tidy.Stderr = os.Stderr
	if err := tidy.Run(); err != nil {
		return "", fmt.Errorf("go mod tidy: %w", err)
	}

	// Compile to WASM.
	outPath := filepath.Join(projectDir, "build", s.Name+".wasm")
	os.MkdirAll(filepath.Join(projectDir, "build"), 0755)

	absOut, _ := filepath.Abs(outPath)
	build := exec.Command("go", "build", "-o", absOut, ".")
	build.Dir = tmpDir
	build.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return "", fmt.Errorf("wasm build %s: %w", s.Name, err)
	}

	return absOut, nil
}

// extractStepSchema builds a native binary that prints the JSON schema for a step,
// runs it, and returns the schema bytes.
func extractStepSchema(projectDir string, projectModule string, s stepInfo) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "wasm-schema-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	data := wasmTmplData{ProjectModule: projectModule, StepName: s.Name}

	// Write schema extractor main.go.
	mainPath := filepath.Join(tmpDir, "main.go")
	f, err := os.Create(mainPath)
	if err != nil {
		return nil, err
	}
	if err := wasmSchemaTmpl.Execute(f, data); err != nil {
		f.Close()
		return nil, fmt.Errorf("generate schema main.go: %w", err)
	}
	f.Close()

	absProjectDir, err := filepath.Abs(projectDir)
	if err != nil {
		return nil, err
	}

	goMod := fmt.Sprintf(`module _wasm_schema

go 1.25.6

require (
	%s v0.0.0
	github.com/invopop/jsonschema v0.13.0
)

replace (
	%s => %s
	task-runner => %s
)
`, projectModule, projectModule, absProjectDir, taskRunnerModuleRoot())

	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644); err != nil {
		return nil, err
	}

	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = tmpDir
	tidy.Stderr = os.Stderr
	if err := tidy.Run(); err != nil {
		return nil, fmt.Errorf("go mod tidy: %w", err)
	}

	binary := filepath.Join(tmpDir, "schema-extractor")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = tmpDir
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return nil, fmt.Errorf("build schema extractor: %w", err)
	}

	out, err := exec.Command(binary).Output()
	if err != nil {
		return nil, fmt.Errorf("extract schema for %s: %w", s.Name, err)
	}
	return out, nil
}

func readModulePath(goModPath string) (string, error) {
	f, err := os.Open(goModPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	return "", fmt.Errorf("no module directive in %s", goModPath)
}

// taskRunnerModuleRoot returns the filesystem path to the task-runner module,
// derived from this source file's location at compile time.
func taskRunnerModuleRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
	// thisFile = .../task-runner-go-steps/cmd/task-runner/wasm_generate.go
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}
