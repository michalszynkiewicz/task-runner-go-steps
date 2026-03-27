package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type stepInfo struct {
	Name    string // directory name, e.g. "custom-validate"
	PkgName string // Go package name, e.g. "customvalidate"
}

func discoverSteps(projectDir string) ([]stepInfo, error) {
	stepsDir := filepath.Join(projectDir, "steps")
	entries, err := os.ReadDir(stepsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no steps/ directory found")
		}
		return nil, fmt.Errorf("read steps/: %w", err)
	}

	var steps []stepInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		dir := filepath.Join(stepsDir, entry.Name())
		pkgName, hasRun, err := parseStepPackage(dir)
		if err != nil {
			return nil, fmt.Errorf("step %s: %w", entry.Name(), err)
		}
		if !hasRun {
			continue
		}

		steps = append(steps, stepInfo{
			Name:    entry.Name(),
			PkgName: pkgName,
		})
	}

	return steps, nil
}

// parseStepPackage parses Go files in dir (excluding tests) and returns the
// package name and whether an exported Run function exists.
func parseStepPackage(dir string) (pkgName string, hasRun bool, err error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return "", false, err
	}

	for name, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv != nil {
					continue
				}
				if fn.Name.Name == "Run" {
					return name, true, nil
				}
			}
		}
		pkgName = name
	}
	return pkgName, false, nil
}
