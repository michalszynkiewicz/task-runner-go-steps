package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

var stepGoTmpl = template.Must(template.New("step.go").Parse(`package {{ .PkgName }}

import "fmt"

// Params defines the inputs for this step.
type Params struct {
	// TODO: add your parameters here.
	Name string ` + "`json:\"name\"`" + `
}

func Run(p Params) error {
	fmt.Printf("running {{ .DirName }}, name=%s\n", p.Name)
	return nil
}
`))

var stepTestTmpl = template.Must(template.New("step_test.go").Parse(`package {{ .PkgName }}

import "testing"

func TestRun(t *testing.T) {
	err := Run(Params{Name: "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
`))

type stepTmplData struct {
	PkgName string
	DirName string
}

func initStep(dir string) error {
	dirName := filepath.Base(dir)
	pkgName := strings.ReplaceAll(dirName, "-", "")

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	data := stepTmplData{PkgName: pkgName, DirName: dirName}

	goFile := filepath.Join(dir, dirName+".go")
	if err := writeTmpl(goFile, stepGoTmpl, data); err != nil {
		return err
	}

	testFile := filepath.Join(dir, dirName+"_test.go")
	if err := writeTmpl(testFile, stepTestTmpl, data); err != nil {
		return err
	}

	fmt.Printf("\ncreated %s/\n", dir)
	fmt.Printf("  %s.go\n", dirName)
	fmt.Printf("  %s_test.go\n", dirName)
	fmt.Println()
	fmt.Println("add to your workflow.yaml:")
	fmt.Printf("  - step:\n")
	fmt.Printf("      name: %s\n", dirName)
	fmt.Printf("      extension: %s\n", dirName)

	return nil
}

func writeTmpl(path string, tmpl *template.Template, data any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return tmpl.Execute(f, data)
}
