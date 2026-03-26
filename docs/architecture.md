# Architecture

## Overview

wasmed-task-runner is a proof-of-concept task runner that executes custom workflow steps written in Go. The key idea: step authors write a `Params` struct and a `Run` function, and the runner uses reflection-based schema introspection to validate workflow inputs before execution.

```
workflow.yaml ──► runner ──► build step to native binary
                    │              │
                    │         ◄────┘
                    ├──► run binary with --schema → get param schema
                    ├──► validate YAML params against schema
                    └──► run binary with params on stdin
```

## Packages

### `stepkit/`

The framework package. Step authors never import it directly — the scaffold generates the glue code. It provides:

- **Schema mode** (`--schema` arg): Uses [invopop/jsonschema](https://github.com/invopop/jsonschema) to generate a standard JSON Schema (draft 2020-12) from the step's `Params` struct. Descriptions come from Go doc comments, constraints from `jsonschema` struct tags (enum, minimum, maximum, pattern, etc.).
- **Execution mode** (default): Reads JSON from stdin, deserializes into the typed `Params` struct, and calls the step's `Run` function.

### `scaffold/`

Handles build environment setup. Step authors only write `.go` files — no `go.mod`, no `main()`, no build configuration. The scaffold package:

1. Creates a temp directory in `os.TempDir()`
2. Generates a `go.mod` with a `require` + `replace` directive pointing to the wasmed-task-runner module root
3. Copies all `.go` files from the step source directory
4. Generates `zz_stepkit_main.go` — the `main()` function that wires up stepkit

The runner root is discovered at compile time via `runtime.Caller(0)`, which embeds the source file path into the binary.

### `runner/`

Step execution engine. Runs compiled step binaries as subprocesses.

- **`runner.go`**: Provides `GetSchema()` (runs binary with `--schema`, captures stdout) and `Execute()` (runs binary with JSON params on stdin, streams output).
- **`validate.go`**: Validates workflow params against the JSON schema using [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) v6. Handles types, required fields, enums, numeric ranges, patterns, and additional property checks.

### `cmd/wasmed-task-runner/`

CLI entry point with three subcommands (`test`, `build`, `run`). Plain `os.Args` dispatch with `flag.NewFlagSet` per subcommand. No external CLI framework.

## Data flow for `run`

The `run` command uses three phases. Execution only begins after all steps pass validation.

```
Phase 1 — Build
  scaffold.Setup(step-src/)     → temp dir with go.mod + .go files + generated main
  go build -o step .            → compile to native binary

Phase 2 — Validate (all steps, up front)
  run binary with --schema      → extract param schema
  For each step:
    - check step name is present
    - check extension field points to an existing .go file in step-src/
    - ValidateParams(schema, yaml) → type mismatches, missing/unknown fields
  All errors collected and reported together. Stops here if any fail.

Phase 3 — Execute
  For each step:
    run binary with params as JSON on stdin → stream output
```

## Design decisions

**Why reflection for schema?**
It lets step authors define parameters as a plain Go struct — the single source of truth for both execution and validation. No separate schema file, no code generation, no duplication. We use `invopop/jsonschema` for generation (the same library Zarf and other Go projects use) and `santhosh-tekuri/jsonschema` v6 for validation.

**Why generate `main()` in the scaffold?**
Step authors shouldn't write boilerplate. The only contract is: define a `Params` struct and a `Run(Params) error` function. The scaffold generates the `main()` that wires them up via stepkit.

**Why `runtime.Caller(0)` for module root discovery?**
The scaffold needs to generate a `replace` directive pointing to the wasmed-task-runner source tree. `runtime.Caller(0)` embeds the source path at compile time, which works for both `go run` and `go build` during development. This would need a different approach (env var, flag, or embedded path) for distributed binaries.
