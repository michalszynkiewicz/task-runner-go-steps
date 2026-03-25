# Architecture

## Overview

wasmed-task-runner is a proof-of-concept task runner that executes custom workflow steps written in Go, compiled to WebAssembly (WASI). The key idea: step authors write plain Go functions with typed parameters, and the runner uses reflection-based schema introspection to validate workflow inputs before execution.

```
workflow.yaml ──► runner ──► build step to WASM
                    │              │
                    │         ◄────┘
                    ├──► run WASM with --schema → get param schema
                    ├──► validate YAML params against schema
                    └──► run WASM with params on stdin
```

## Packages

### `stepkit/`

The framework package that step authors import. Provides a single entry point:

```go
stepkit.Execute(Run)
```

This handles two modes transparently:

- **Schema mode** (`--schema` arg): Uses Go reflection on the step's `Params` struct to generate a JSON schema. Struct field types map to JSON schema types (`bool` → `"boolean"`, `int` → `"integer"`, etc.). The `json` tag controls field names, and a custom `desc` tag provides descriptions.
- **Execution mode** (default): Reads JSON from stdin, deserializes into the typed `Params` struct, and calls the step's `Run` function. Type mismatches at the JSON level (e.g., `"yes"` for a `bool` field) are caught by Go's decoder.

### `scaffold/`

Handles build environment setup. Step authors only write `.go` files — no `go.mod`, no build configuration. The scaffold package:

1. Creates a temp directory in `os.TempDir()`
2. Generates a `go.mod` with a `require` + `replace` directive pointing to the wasmed-task-runner module root
3. Copies all `.go` files from the step source directory

The runner root is discovered at compile time via `runtime.Caller(0)`, which embeds the source file path into the binary.

### `runner/`

WASM execution engine built on [wazero](https://wazero.io/) (pure Go, no CGO).

- **`runner.go`**: Instantiates a WASI-compatible wazero runtime, configures args/stdin/stdout, and runs the module. Provides `GetSchema()` (runs with `--schema`) and `Execute()` (runs with JSON params on stdin).
- **`validate.go`**: Compares workflow params against the schema returned by the step. Checks required fields, unknown fields, and type mismatches. Handles the YAML/JSON number quirk (YAML parses numbers as `float64`, which is accepted for `"integer"` schema fields).

### `cmd/wasmed-task-runner/`

CLI entry point with three subcommands (`test`, `build`, `run`). Plain `os.Args` dispatch with `flag.NewFlagSet` per subcommand. No external CLI framework.

## Data flow for `run`

The `run` command uses three phases. Execution only begins after all steps pass validation.

```
Phase 1 — Build
  scaffold.Setup(step-src/)     → temp dir with go.mod + .go files
  go build -o step.wasm .       → compile to WASI (GOOS=wasip1 GOARCH=wasm)

Phase 2 — Validate (all steps, up front)
  wazero: run step.wasm --schema → extract param schema
  For each step:
    - check step name is present
    - check run field points to an existing .go file in step-src/
    - ValidateParams(schema, yaml) → type mismatches, missing/unknown fields
  All errors collected and reported together. Stops here if any fail.

Phase 3 — Execute
  For each step:
    wazero: run step.wasm < params.json → execute, stream output
```

## Design decisions

**Why stdin/stdout over WASM exported functions?**
WASM function exports only support numeric types (i32/i64/f32/f64). Passing structured data would require manual memory management (allocating in linear memory, passing pointer+length). stdin/stdout is universally supported by WASI and trivial to use from Go.

**Why reflection for schema?**
It lets step authors define parameters as a plain Go struct — the single source of truth for both execution and validation. No separate schema file, no code generation, no duplication.

**Why `runtime.Caller(0)` for module root discovery?**
The scaffold needs to generate a `replace` directive pointing to the wasmed-task-runner source tree. `runtime.Caller(0)` embeds the source path at compile time, which works for both `go run` and `go build` during development. This would need a different approach (env var, flag, or embedded path) for distributed binaries.

**Why wazero?**
Pure Go implementation — no CGO, no system dependencies. It implements WASI snapshot preview 1, which is what Go's `GOOS=wasip1` target produces.
