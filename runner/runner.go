package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// GetSchema runs the WASM module with --schema and returns the parsed schema.
func GetSchema(ctx context.Context, wasmBytes []byte) (map[string]any, error) {
	stdout, _, err := run(ctx, wasmBytes, []string{"step", "--schema"}, nil)
	if err != nil {
		return nil, fmt.Errorf("get schema: %w", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(stdout, &schema); err != nil {
		return nil, fmt.Errorf("parse schema: %w", err)
	}
	return schema, nil
}

// Execute runs the WASM module with the given params as JSON on stdin.
// stdout and stderr are streamed to the provided writers.
func Execute(ctx context.Context, wasmBytes []byte, params map[string]any, stdout, stderr io.Writer) error {
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("marshal params: %w", err)
	}

	outBuf, errBuf, err := run(ctx, wasmBytes, []string{"step"}, paramsJSON)
	if _, writeErr := stdout.Write(outBuf); writeErr != nil {
		return writeErr
	}
	if _, writeErr := stderr.Write(errBuf); writeErr != nil {
		return writeErr
	}
	return err
}

func run(ctx context.Context, wasmBytes []byte, args []string, stdin []byte) ([]byte, []byte, error) {
	r := wazero.NewRuntime(ctx)
	defer r.Close(ctx)

	wasi_snapshot_preview1.MustInstantiate(ctx, r)

	var stdinReader io.Reader
	if stdin != nil {
		stdinReader = bytes.NewReader(stdin)
	} else {
		stdinReader = bytes.NewReader(nil)
	}

	var stdoutBuf, stderrBuf bytes.Buffer

	config := wazero.NewModuleConfig().
		WithArgs(args...).
		WithStdin(stdinReader).
		WithStdout(&stdoutBuf).
		WithStderr(&stderrBuf)

	_, err := r.InstantiateWithConfig(ctx, wasmBytes, config)
	return stdoutBuf.Bytes(), stderrBuf.Bytes(), err
}
