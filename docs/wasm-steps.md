# WASM Steps

## Overview

WASM mode provides a sandboxed alternative to the native single-binary execution model. Each step is compiled to a WebAssembly (WASI) module and executed in the [wazero](https://wazero.io/) runtime. This gives steps access to host-provided capabilities (command execution, HTTP, inter-step outputs) while running inside a sandbox with controlled access to the filesystem and environment.

```
workflow.yaml + steps/ ──► task-runner wasm-run
                              │
                              ├──► discover step packages in steps/
                              ├──► for each step:
                              │     ├──► generate main.go wrapper (temp)
                              │     ├──► GOOS=wasip1 GOARCH=wasm go build → step.wasm
                              │     └──► extract JSON schema (native build)
                              │
                              ├──► validate all params against schemas
                              │
                              └──► for each workflow step:
                                    ├──► instantiate wazero runtime
                                    ├──► register host functions (exec, HTTP, outputs)
                                    ├──► mount filesystem (read-only)
                                    ├──► pass params via stdin (JSON)
                                    └──► execute WASM module
```

## Usage

### Run a workflow in WASM mode

```bash
task-runner wasm-run workflow.yaml
```

### Compile steps to WASM (without running)

```bash
task-runner wasm-build
```

This produces `.wasm` files in `build/`:

```
build/
  custom-validate.wasm
  system-info.wasm
```

## Writing a WASM step

A WASM step is written exactly like a native step — a Go package with `Params` and `Run`:

```go
package mystep

type Params struct {
    Name string `json:"name"`
}

func Run(p Params) error {
    fmt.Printf("hello %s\n", p.Name)
    return nil
}
```

Steps that need host capabilities (command execution, HTTP) import the `wasmkit` package:

```go
package mystep

import (
    "fmt"
    "task-runner/wasmkit"
)

type Params struct {
    Dir string `json:"dir"`
}

func Run(p Params) error {
    result, err := wasmkit.Exec("ls", "-la", p.Dir)
    if err != nil {
        return err
    }
    fmt.Println(result.Stdout)

    if err := wasmkit.SetOutput("listing", result.Stdout); err != nil {
        return err
    }
    return nil
}
```

## Host capabilities

The WASM runtime provides these capabilities to steps via host functions:

### Command execution

```go
// Run a command.
result, err := wasmkit.Exec("kubectl", "get", "pods", "-n", "default")
// result.Stdout contains the command output.

// Run in a specific directory.
result, err := wasmkit.ExecDir("/app", "make", "build")
```

### HTTP requests

```go
// Simple GET.
body, err := wasmkit.HTTPGet("https://api.example.com/data")

// Full request control.
resp, err := wasmkit.HTTP(wasmkit.HTTPRequest{
    Method:  "POST",
    URL:     "https://api.example.com/webhook",
    Headers: map[string]string{"Content-Type": "application/json"},
    Body:    `{"status": "ok"}`,
})
```

### Step outputs

Steps can emit key-value outputs for downstream steps:

```go
wasmkit.SetOutput("version", "1.2.3")
wasmkit.SetOutput("artifact", "/build/output.tar.gz")
```

### Filesystem access

The project directory is mounted read-only via WASI. Steps can read project files using the standard `os` package:

```go
data, err := os.ReadFile("config.yaml")
```

### Environment variables

Environment variables from the host are available via WASI:

```go
home := os.Getenv("HOME")
```

## Native vs WASM mode

| Feature | Native (`run`) | WASM (`wasm-run`) |
|---------|---------------|-------------------|
| Execution | In-process function calls | Isolated WASM runtime per step |
| Filesystem | Full access | Read-only project mount |
| Networking | Direct | Via host functions (HTTP) |
| Command exec | Direct | Via host functions (exec) |
| Debugging | Native `dlv` support | Limited |
| Compilation | Single binary | Per-step `.wasm` files |
| Step outputs | Not yet implemented | Via `wasmkit.SetOutput` |
| Security | Same trust as codebase | Sandboxed per step |

## Architecture

### Compilation

Each step is compiled individually:

1. A `main.go` wrapper is generated that reads JSON params from stdin and calls the step's `Run` function
2. The wrapper is compiled with `GOOS=wasip1 GOARCH=wasm`
3. A separate native binary extracts the JSON schema via reflection

### Runtime

Each step executes in its own wazero instance:

1. **WASI**: Provides stdin/stdout/stderr, filesystem, environment variables, clock
2. **hostkit module**: Provides extended capabilities (exec, HTTP, outputs) via a single `call` host function
3. **Protocol**: The guest sends JSON requests, the host dispatches and returns JSON responses

### Host function protocol

The `hostkit.call` function uses a simple JSON-over-linear-memory protocol:

```
Guest → Host: {"action": "exec", "cmd": "ls", "args": ["-la"]}
Host → Guest: {"ok": true, "data": "total 42\n..."}

Guest → Host: {"action": "http", "method": "GET", "url": "https://..."}
Host → Guest: {"ok": true, "data": "response body"}

Guest → Host: {"action": "set_output", "key": "version", "value": "1.0"}
Host → Guest: {"ok": true}
```

## Limitations

- **No raw networking**: Steps cannot open sockets directly. Use `wasmkit.HTTP` for HTTP or `wasmkit.Exec` to call CLI tools like `curl`.
- **Read-only filesystem**: The project directory is mounted read-only. Steps that need to write files should use host exec capabilities.
- **Response size**: Host function responses are limited to 1MB per call.
- **No concurrent host calls**: Host functions are synchronous and single-threaded within a step.
