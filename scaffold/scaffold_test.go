package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	stepDir := filepath.Join(runnerRoot(), "example", "step-src")
	res, err := Setup(stepDir)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}
	defer res.Cleanup()

	// go.mod should exist and contain the replace directive
	goMod, err := os.ReadFile(filepath.Join(res.Dir, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(goMod), "replace wasmed-task-runner =>") {
		t.Error("go.mod missing replace directive")
	}

	// .go files should be copied
	for _, name := range []string{"custom-validate.go", "custom-validate_test.go"} {
		if _, err := os.Stat(filepath.Join(res.Dir, name)); err != nil {
			t.Errorf("expected %s to be copied: %v", name, err)
		}
	}

	// cleanup should remove the dir
	dir := res.Dir
	res.Cleanup()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("expected temp dir to be removed after Cleanup")
	}
}
