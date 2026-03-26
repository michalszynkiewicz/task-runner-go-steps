# Architecture

## Overview

wasmed-task-runner is a proof-of-concept task runner that executes custom workflow steps written in Go. The key idea: step authors write a `Params` struct and a `Run` function, and the runner uses reflection-based schema introspection to validate workflow inputs before execution.

### Current PoC

Steps are compiled to native binaries and run as subprocesses. This works and demonstrates the core concept, but has limitations (no shared state, hard to debug across processes).

### Target architecture

The runner assembles all steps (built-in + extensions) into a **single binary**:

```
workflow.yaml ──► scaffold ──► generate dispatcher + go.mod
                                    │
                    ┌────────────────┘
                    ▼
              go build → single binary
                    │
                    ├──► --schema <step>    → JSON schema for validation
                    ├──► validate workflow  → check all params up front
                    └──► run workflow       → execute steps in-process
```

## Step types

### Built-in steps

Shipped as Go packages inside the runner module:

```
wasmed-task-runner/
  builtins/
    checkout/checkout.go     # package checkout
    upload/upload.go         # package upload
    notify/notify.go         # package notify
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

Written by users, live in the project's `step-src/` directory as Go packages:

```
my-project/
  step-src/
    custom-validate/
      validate.go            # package customvalidate
      validate_test.go
    custom-deploy/
      deploy.go              # package customdeploy
```

Referenced in workflows with `extension:`:

```yaml
- step:
    name: validate
    extension: custom-validate
    params:
      strict: true
```

Both follow the same contract: `Params` struct + `Run` function. Both get the same schema validation.

## Packages

### `stepkit/`

The framework package. Provides:

- **Schema generation**: Uses [invopop/jsonschema](https://github.com/invopop/jsonschema) to generate standard JSON Schema (draft 2020-12) from a step's `Params` struct. Descriptions come from Go doc comments, constraints from `jsonschema` struct tags.
- **Execution**: Deserializes params and calls the step's `Run` function.
- **Dispatch**: Routes step invocations to the correct `Run` function by name.

### `scaffold/`

Generates the build environment:

1. Creates a temp directory
2. Generates `go.mod` with dependencies
3. Copies extension step source files
4. Generates a dispatcher `main.go` that registers both built-in and extension steps
5. Runs `go mod tidy` to resolve transitive dependencies

### `runner/`

- **`runner.go`**: Step execution — currently subprocess-based, target is in-process dispatch.
- **`validate.go`**: Validates workflow params against JSON schema using [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) v6. Handles types, required fields, enums, numeric ranges, patterns, and additional property checks.

### `builtins/`

Built-in step library. Each subdirectory is a Go package exporting a `Params` struct and `Run` function. Ships with the runner — no user setup needed.

### `cmd/wasmed-task-runner/`

CLI entry point with subcommands (`test`, `build`, `run`).

## Data flow for `run`

```
Phase 1 — Build
  scaffold generates dispatcher merging builtins + extensions
  go build → single binary

Phase 2 — Validate (all steps, up front)
  For each step:
    - resolve step (builtin: or extension:)
    - extract param schema via reflection
    - validate YAML params against schema
    - validate output→input wiring between steps
  All errors collected and reported together.

Phase 3 — Execute
  For each step:
    - resolve output expressions from previous steps
    - call Run(params) in-process
    - capture outputs for downstream steps
```

## Single binary advantages

- **Debugging**: `dlv exec ./pipeline -- run workflow.yaml` — one debug session across all steps. Set breakpoints anywhere: `break custom-validate/validate.go:15`
- **Distribution**: One binary per platform, easy to package as OCI artifact
- **Performance**: No subprocess overhead, shared memory, connection reuse
- **Source embedding**: Build with debug info, ship source in OCI layer for `dlv` remote debugging

## OCI packaging

The single binary + source can be packaged as a multi-layer OCI artifact:

| Layer | Content |
|-------|---------|
| 1 | Pipeline binary (per platform/arch) |
| 2 | `workflow.yaml` |
| 3 | Step source (for debugging/audit) |

Uses [ORAS](https://oras.land/) for push/pull to any OCI registry.

## Design decisions

**Why reflection for schema?**
Step authors define parameters as a plain Go struct — the single source of truth for both execution and validation. No separate schema file, no duplication.

**Why generate the dispatcher?**
Step authors shouldn't write boilerplate. The contract is: define a `Params` struct and a `Run(Params) error` function in a Go package. The scaffold generates everything else.

**Why a single binary?**
Debugging across subprocesses is painful. A single binary gives native `dlv` support, shared state, and simpler distribution. The tradeoff is shared dependency versions across steps, which is rarely an issue for steps within the same project.

**Why built-in + extension separation?**
Built-ins provide common functionality (checkout, upload, notify) without user setup. Extensions let users add project-specific logic. Both use the same step contract, so users can replace a built-in with a custom extension if needed.
