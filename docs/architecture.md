# Architecture

## Overview

task-runner is a proof-of-concept task runner that executes custom workflow steps written in Go. The key idea: step authors write a `Params` struct and a `Run` function in a standard Go module, and the runner uses reflection-based schema introspection to validate workflow inputs before execution.

### Current PoC

Each step is a standard Go module with its own `go.mod`. The runner compiles each step with `go build`, extracts the schema, validates params, and executes:

```
workflow.yaml ──► runner
                    │
                    ├──► go build steps/custom-validate → binary
                    ├──► binary --schema → JSON schema
                    ├──► validate YAML params against schema
                    └──► binary < params.json → execute
```

No code generation, no file copying, no scaffold. Steps are real Go programs.

### Target architecture

The runner assembles all steps (built-in + extensions) into a **single binary**:

```
workflow.yaml ──► code generation ──► dispatcher + go.mod
                                          │
                          ┌────────────────┘
                          ▼
                    go build → single binary
                          │
                          ├──► validate workflow (in-process reflection)
                          └──► run workflow (in-process function calls)
```

## Step types

### Built-in steps

Shipped as Go packages inside the runner module:

```
task-runner/
  builtins/
    checkout/checkout.go     # package checkout
    upload/upload.go         # package upload
```

Referenced in workflows with `builtin:`:

```yaml
- step:
    name: get-code
    builtin: checkout
    params:
      repo: github.com/org/app
```

### Extension steps

Written by users as standard Go modules:

```
my-project/
  steps/
    custom-validate/
      go.mod                 # real Go module
      custom-validate.go     # Params + Run + main
      custom-validate_test.go
      helpers/               # subdirectories, resources — all just work
```

Referenced in workflows with `extension:` (path relative to workflow file):

```yaml
- step:
    name: validate
    extension: steps/custom-validate
    params:
      strict: true
```

### Remote steps (future)

Third-party steps referenced by Go module coordinates:

```yaml
- step:
    name: scan
    uses: github.com/org/security-scanner@v1.2.0
    params:
      target: ./src
```

Go modules handles fetching, versioning, and caching.

## Packages

### `stepkit/`

The framework package that step authors import. Provides:

- **`Execute[P](Run)`**: Entry point that handles `--schema`, `--example`, and normal execution modes.
- **Schema generation**: Uses [invopop/jsonschema](https://github.com/invopop/jsonschema) to generate standard JSON Schema (draft 2020-12). Descriptions from Go doc comments, constraints from `jsonschema` struct tags.
- **Example generation**: Produces example YAML values from the schema (first enum value, minimums, type defaults).

### `runner/`

- **`runner.go`**: Compiles and executes steps as subprocesses. `GetSchema()` runs the binary with `--schema`. `Execute()` runs it with JSON params on stdin.
- **`validate.go`**: Validates workflow params against JSON schema using [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) v6. Handles types, required fields, enums, numeric ranges, patterns, and additional property checks.

### `cmd/task-runner/`

CLI entry point with three subcommands:
- `run` — build, validate, execute a workflow
- `init-step` — generate a new step (go.mod, source, test)
- `example` — print a workflow YAML snippet for a step

## Data flow for `run`

```
Phase 1 — Build
  For each step:
    go build in the step's directory → temp binary

Phase 2 — Validate (all steps, up front)
  For each step:
    run binary --schema → extract JSON schema
    validate YAML params against schema
  All errors collected and reported together. Stops here if any fail.

Phase 3 — Execute
  For each step:
    run binary with params as JSON on stdin → stream output
```

## Design decisions

**Why standard Go modules for steps?**
Each step is a real Go module with its own `go.mod`. This means `go test`, `go get`, `//go:embed`, IDE support, and subdirectory packages all work out of the box. No scaffold, no file copying, no hidden module names.

**Why reflection for schema?**
Step authors define parameters as a plain Go struct — the single source of truth for both execution and validation. No separate schema file, no duplication.

**Why `replace` directives during development?**
Steps depend on `task-runner/stepkit`. During local development, a `replace` directive in the step's `go.mod` points to the local source. Once task-runner is published as a Go module, the `replace` is removed and real module coordinates are used — standard Go module workflow.

**Why built-in + extension separation?**
Built-ins provide common functionality (checkout, upload, notify) without user setup. Extensions let users add project-specific logic. Both follow the same contract.

## Single binary advantages (target architecture)

- **Debugging**: `dlv exec ./pipeline -- run workflow.yaml` — one debug session across all steps
- **Distribution**: One binary per platform, easy to package as OCI artifact
- **Performance**: No subprocess overhead, shared state, connection reuse
- **Validation**: Schema extraction via in-process reflection — no subprocess call needed

## OCI packaging

The single binary + source can be packaged as a multi-layer OCI artifact:

| Layer | Content |
|-------|---------|
| 1 | Pipeline binary (per platform/arch) |
| 2 | `workflow.yaml` |
| 3 | Step source (for debugging/audit) |

Uses [ORAS](https://oras.land/) for push/pull to any OCI registry.
