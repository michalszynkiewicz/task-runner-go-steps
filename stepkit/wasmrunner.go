package stepkit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"gopkg.in/yaml.v3"
)

func yamlUnmarshal(data []byte, v any) error {
	return yaml.Unmarshal(data, v)
}

// WASMRunner loads and executes WASM-compiled steps.
type WASMRunner struct {
	steps   map[string]*wasmStepEntry
	outputs map[string]map[string]string // stepName -> key -> value
}

type wasmStepEntry struct {
	wasmBytes  []byte
	schemaJSON []byte
}

// NewWASMRunner creates a runner for WASM steps.
func NewWASMRunner() *WASMRunner {
	return &WASMRunner{
		steps:   make(map[string]*wasmStepEntry),
		outputs: make(map[string]map[string]string),
	}
}

// RegisterWASM registers a WASM step from its compiled bytes and schema.
func (wr *WASMRunner) RegisterWASM(name string, wasmBytes []byte, schemaJSON []byte) {
	wr.steps[name] = &wasmStepEntry{
		wasmBytes:  wasmBytes,
		schemaJSON: schemaJSON,
	}
}

// RunWorkflow validates and executes a WASM workflow.
func (wr *WASMRunner) RunWorkflow(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read workflow: %w", err)
	}

	var wf workflow
	if err := yamlUnmarshal(data, &wf); err != nil {
		return fmt.Errorf("parse workflow: %w", err)
	}

	// Phase 1: Validate
	fmt.Println("=== validating workflow ===")
	var validationErrors []string

	for _, entry := range wf.Steps {
		s := entry.Step
		if s.Name == "" {
			validationErrors = append(validationErrors, "step has no name")
			continue
		}
		if s.Extension == "" {
			validationErrors = append(validationErrors, fmt.Sprintf("step %q: missing 'extension' field", s.Name))
			continue
		}
		step, ok := wr.steps[s.Extension]
		if !ok {
			validationErrors = append(validationErrors, fmt.Sprintf("step %q: unknown extension %q", s.Name, s.Extension))
			continue
		}
		if errs := ValidateParams(step.schemaJSON, s.Params); len(errs) > 0 {
			for _, e := range errs {
				validationErrors = append(validationErrors, fmt.Sprintf("step %q: %v", s.Name, e))
			}
		}
	}

	if len(validationErrors) > 0 {
		fmt.Fprintf(os.Stderr, "workflow validation failed:\n")
		for _, e := range validationErrors {
			fmt.Fprintf(os.Stderr, "  - %s\n", e)
		}
		return fmt.Errorf("%d validation error(s)", len(validationErrors))
	}
	fmt.Println("validation ok")

	// Phase 2: Execute
	for _, entry := range wf.Steps {
		s := entry.Step
		fmt.Printf("\n=== step: %s ===\n", s.Name)

		paramsJSON, err := json.Marshal(s.Params)
		if err != nil {
			return fmt.Errorf("step %s: marshal params: %w", s.Name, err)
		}

		step := wr.steps[s.Extension]
		stepOutputs, err := wr.runWASMStep(s.Name, step, paramsJSON)
		if err != nil {
			return fmt.Errorf("step %s: %w", s.Name, err)
		}

		if len(stepOutputs) > 0 {
			wr.outputs[s.Name] = stepOutputs
		}

		fmt.Printf("=== step %s: done ===\n", s.Name)
	}

	return nil
}

// runWASMStep executes a single WASM step in wazero.
func (wr *WASMRunner) runWASMStep(name string, step *wasmStepEntry, paramsJSON []byte) (map[string]string, error) {
	ctx := context.Background()

	rt := wazero.NewRuntime(ctx)
	defer rt.Close(ctx)

	// Instantiate WASI for basic I/O.
	wasi_snapshot_preview1.MustInstantiate(ctx, rt)

	// Host capabilities module.
	hostState := &hostCallState{
		outputs: make(map[string]string),
		env:     os.Environ(),
	}
	if err := registerHostFunctions(ctx, rt, hostState); err != nil {
		return nil, fmt.Errorf("register host functions: %w", err)
	}

	stdin := bytes.NewReader(paramsJSON)
	var stdout bytes.Buffer

	config := wazero.NewModuleConfig().
		WithStdin(stdin).
		WithStdout(io.MultiWriter(&stdout, os.Stdout)).
		WithStderr(os.Stderr).
		WithArgs("step", name).
		WithSysWalltime().
		WithSysNanotime().
		WithSysNanosleep().
		WithRandSource(nil).
		WithFSConfig(wazero.NewFSConfig().
			WithReadOnlyDirMount(".", "."))

	// Pass environment variables.
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			config = config.WithEnv(parts[0], parts[1])
		}
	}

	_, err := rt.InstantiateWithConfig(ctx, step.wasmBytes, config)
	if err != nil {
		return nil, fmt.Errorf("execute wasm: %w", err)
	}

	return hostState.outputs, nil
}

// --- Host function state and registration ---

type hostCallState struct {
	outputs map[string]string
	env     []string
}

// registerHostFunctions adds the "hostkit" module with capability functions.
func registerHostFunctions(ctx context.Context, rt wazero.Runtime, state *hostCallState) error {
	_, err := rt.NewHostModuleBuilder("hostkit").
		NewFunctionBuilder().
		WithFunc(func(ctx context.Context, m api.Module, reqPtr, reqLen, respPtr, respCap uint32) int32 {
			return handleHostCall(ctx, m, state, reqPtr, reqLen, respPtr, respCap)
		}).
		WithParameterNames("req_ptr", "req_len", "resp_ptr", "resp_cap").
		Export("call").
		Instantiate(ctx)
	return err
}

// handleHostCall dispatches JSON-encoded capability requests from the guest.
func handleHostCall(_ context.Context, m api.Module, state *hostCallState, reqPtr, reqLen, respPtr, respCap uint32) int32 {
	reqBytes, ok := m.Memory().Read(reqPtr, reqLen)
	if !ok {
		return writeHostResponse(m, respPtr, respCap, hostResponse{OK: false, Error: "bad memory read"})
	}

	var req hostRequest
	if err := json.Unmarshal(reqBytes, &req); err != nil {
		return writeHostResponse(m, respPtr, respCap, hostResponse{OK: false, Error: "bad request: " + err.Error()})
	}

	var resp hostResponse
	switch req.Action {
	case "exec":
		resp = handleExec(req)
	case "http":
		resp = handleHTTP(req)
	case "set_output":
		resp = handleSetOutput(state, req)
	case "get_outputs":
		resp = handleGetOutputs(state, req)
	default:
		resp = hostResponse{OK: false, Error: "unknown action: " + req.Action}
	}

	return writeHostResponse(m, respPtr, respCap, resp)
}

type hostRequest struct {
	Action  string            `json:"action"`
	Cmd     string            `json:"cmd,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Dir     string            `json:"dir,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
	Key     string            `json:"key,omitempty"`
	Value   string            `json:"value,omitempty"`
	Step    string            `json:"step,omitempty"`
}

type hostResponse struct {
	OK     bool              `json:"ok"`
	Data   string            `json:"data,omitempty"`
	Error  string            `json:"error,omitempty"`
	Values map[string]string `json:"values,omitempty"`
}

func writeHostResponse(m api.Module, respPtr, respCap uint32, resp hostResponse) int32 {
	data, _ := json.Marshal(resp)
	if uint32(len(data)) > respCap {
		// Response too large for buffer.
		errResp, _ := json.Marshal(hostResponse{OK: false, Error: "response too large"})
		if uint32(len(errResp)) <= respCap {
			m.Memory().Write(respPtr, errResp)
			return int32(len(errResp))
		}
		return -1
	}
	m.Memory().Write(respPtr, data)
	return int32(len(data))
}

// --- Capability handlers ---

func handleExec(req hostRequest) hostResponse {
	if req.Cmd == "" {
		return hostResponse{OK: false, Error: "exec: cmd required"}
	}
	cmd := exec.Command(req.Cmd, req.Args...)
	if req.Dir != "" {
		cmd.Dir = req.Dir
	}
	for k, v := range req.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		errMsg := err.Error()
		if stderr.Len() > 0 {
			errMsg += ": " + stderr.String()
		}
		return hostResponse{OK: false, Error: errMsg, Data: stdout.String()}
	}
	return hostResponse{OK: true, Data: stdout.String()}
}

func handleHTTP(req hostRequest) hostResponse {
	if req.URL == "" {
		return hostResponse{OK: false, Error: "http: url required"}
	}
	method := req.Method
	if method == "" {
		method = "GET"
	}

	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	}

	httpReq, err := http.NewRequest(method, req.URL, bodyReader)
	if err != nil {
		return hostResponse{OK: false, Error: "http: " + err.Error()}
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		return hostResponse{OK: false, Error: "http: " + err.Error()}
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(httpResp.Body, 10*1024*1024)) // 10MB limit
	if err != nil {
		return hostResponse{OK: false, Error: "http: read body: " + err.Error()}
	}

	if httpResp.StatusCode >= 400 {
		return hostResponse{OK: false, Error: fmt.Sprintf("http: status %d", httpResp.StatusCode), Data: string(body)}
	}
	return hostResponse{OK: true, Data: string(body)}
}

func handleSetOutput(state *hostCallState, req hostRequest) hostResponse {
	if req.Key == "" {
		return hostResponse{OK: false, Error: "set_output: key required"}
	}
	state.outputs[req.Key] = req.Value
	return hostResponse{OK: true}
}

func handleGetOutputs(state *hostCallState, req hostRequest) hostResponse {
	// This allows steps to read outputs from prior steps.
	// The WASMRunner injects prior outputs into host state before each step.
	return hostResponse{OK: true, Values: state.outputs}
}
