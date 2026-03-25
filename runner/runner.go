package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
)

// GetSchema runs the step binary with --schema and returns the parsed schema.
func GetSchema(binaryPath string) (map[string]any, error) {
	cmd := exec.Command(binaryPath, "--schema")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("get schema: %w\n%s", err, stderr.String())
	}

	var schema map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &schema); err != nil {
		return nil, fmt.Errorf("parse schema: %w", err)
	}
	return schema, nil
}

// Execute runs the step binary with the given params as JSON on stdin.
// stdout and stderr are streamed to the provided writers.
func Execute(binaryPath string, params map[string]any, stdout, stderr io.Writer) error {
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("marshal params: %w", err)
	}

	cmd := exec.Command(binaryPath)
	cmd.Stdin = bytes.NewReader(paramsJSON)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}
