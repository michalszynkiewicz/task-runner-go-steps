// Package wasmkit provides capability APIs for WASM-compiled steps.
//
// Steps import this package to access host-provided capabilities such as
// command execution, HTTP requests, and inter-step output communication.
// The package compiles to both wasip1 (real host calls) and native targets
// (stubs for testing).
package wasmkit

import (
	"encoding/json"
	"fmt"
)

// ExecResult holds the result of a command execution.
type ExecResult struct {
	Stdout string
	Stderr string
}

// Exec runs a command on the host and returns its output.
func Exec(cmd string, args ...string) (ExecResult, error) {
	req := hostRequest{
		Action: "exec",
		Cmd:    cmd,
		Args:   args,
	}
	resp, err := doHostCall(req)
	if err != nil {
		return ExecResult{}, err
	}
	if !resp.OK {
		return ExecResult{Stdout: resp.Data}, fmt.Errorf("exec %s: %s", cmd, resp.Error)
	}
	return ExecResult{Stdout: resp.Data}, nil
}

// ExecDir runs a command in a specific directory.
func ExecDir(dir, cmd string, args ...string) (ExecResult, error) {
	req := hostRequest{
		Action: "exec",
		Cmd:    cmd,
		Args:   args,
		Dir:    dir,
	}
	resp, err := doHostCall(req)
	if err != nil {
		return ExecResult{}, err
	}
	if !resp.OK {
		return ExecResult{Stdout: resp.Data}, fmt.Errorf("exec %s: %s", cmd, resp.Error)
	}
	return ExecResult{Stdout: resp.Data}, nil
}

// HTTPRequest describes an HTTP request.
type HTTPRequest struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    string
}

// HTTPResponse holds an HTTP response.
type HTTPResponse struct {
	Body string
}

// HTTP performs an HTTP request via the host.
func HTTP(req HTTPRequest) (HTTPResponse, error) {
	hr := hostRequest{
		Action:  "http",
		Method:  req.Method,
		URL:     req.URL,
		Headers: req.Headers,
		Body:    req.Body,
	}
	resp, err := doHostCall(hr)
	if err != nil {
		return HTTPResponse{}, err
	}
	if !resp.OK {
		return HTTPResponse{Body: resp.Data}, fmt.Errorf("http: %s", resp.Error)
	}
	return HTTPResponse{Body: resp.Data}, nil
}

// HTTPGet is a convenience wrapper for GET requests.
func HTTPGet(url string) (string, error) {
	resp, err := HTTP(HTTPRequest{Method: "GET", URL: url})
	if err != nil {
		return resp.Body, err
	}
	return resp.Body, nil
}

// SetOutput stores a key-value pair as step output, accessible by downstream steps.
func SetOutput(key, value string) error {
	req := hostRequest{
		Action: "set_output",
		Key:    key,
		Value:  value,
	}
	resp, err := doHostCall(req)
	if err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("set_output: %s", resp.Error)
	}
	return nil
}

// --- Internal types matching the host protocol ---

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

func doHostCall(req hostRequest) (hostResponse, error) {
	reqBytes, err := json.Marshal(req)
	if err != nil {
		return hostResponse{}, fmt.Errorf("marshal request: %w", err)
	}

	respBytes, err := rawHostCall(reqBytes)
	if err != nil {
		return hostResponse{}, err
	}

	var resp hostResponse
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return hostResponse{}, fmt.Errorf("unmarshal response: %w", err)
	}
	return resp, nil
}
