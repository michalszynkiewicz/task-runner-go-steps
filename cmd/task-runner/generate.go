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

var mainTmpl = template.Must(template.New("main").Parse(`package main

import (
	"fmt"
	"os"

	"task-runner/stepkit"
{{- range .Steps }}
	{{ .PkgName }} "{{ $.ProjectModule }}/steps/{{ .Name }}"
{{- end }}
)

func main() {
	r := stepkit.NewRunner()
{{- range .Steps }}
	stepkit.Register(r, "{{ .Name }}", {{ .PkgName }}.Run)
{{- end }}
	if err := r.Main(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
`))

type tmplData struct {
	ProjectModule string
	Steps         []stepInfo
}

// generateDispatcher creates a temp directory containing a Go module that
// imports all discovered steps and wires them into stepkit.Runner.
func generateDispatcher(projectDir string, steps []stepInfo) (tmpDir string, cleanup func(), err error) {
	projectModule, err := readModulePath(filepath.Join(projectDir, "go.mod"))
	if err != nil {
		return "", nil, err
	}

	absProjectDir, err := filepath.Abs(projectDir)
	if err != nil {
		return "", nil, err
	}

	tmpDir, err = os.MkdirTemp("", "task-runner-*")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() { os.RemoveAll(tmpDir) }

	// Write main.go
	f, err := os.Create(filepath.Join(tmpDir, "main.go"))
	if err != nil {
		cleanup()
		return "", nil, err
	}
	if err := mainTmpl.Execute(f, tmplData{ProjectModule: projectModule, Steps: steps}); err != nil {
		f.Close()
		cleanup()
		return "", nil, fmt.Errorf("generate main.go: %w", err)
	}
	f.Close()

	// Write go.mod with replace directives pointing to local sources.
	goMod := fmt.Sprintf(`module _dispatcher

go 1.25.6

require (
	%s v0.0.0
	task-runner v0.0.0
)

replace (
	%s => %s
	task-runner => %s
)
`, projectModule, projectModule, absProjectDir, taskRunnerModuleRoot())

	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644); err != nil {
		cleanup()
		return "", nil, err
	}

	// Resolve transitive dependencies.
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = tmpDir
	tidy.Stderr = os.Stderr
	if err := tidy.Run(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("go mod tidy: %w", err)
	}

	return tmpDir, cleanup, nil
}

func goBuild(dir string, output string) error {
	absOutput, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-o", absOutput, ".")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	return cmd.Run()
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
	// thisFile = .../task-runner-go-steps/cmd/task-runner/generate.go
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}
