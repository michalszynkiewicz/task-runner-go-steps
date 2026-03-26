# Architecture

## Overview

task-runner executes custom workflow steps written in Go. Step authors write a `Params` struct and a `Run` function as a plain Go package. The runner discovers steps, generates a dispatcher, compiles everything into a single binary, validates params, and executes.

```
workflow.yaml + steps/ ──► task-runner
                              │
                              ├──► discover step packages in steps/
                              ├──► generate dispatcher main.go (temp)
                              ├──► go build → single binary
                              │
                         single binary
                              │
                              ├──► validate all params (in-process reflection)
                              └──► execute steps (in-process function calls)
```

## How it works

1. **Discovery**: The runner scans `steps/` for Go packages that export a `Run` function (using `go/parser`)
2. **Code generation**: Generates a temp `main.go` that imports all discovered step packages and registers them with `stepkit.Register`
3. **Compilation**: Runs `go build` to produce a single binary containing the runner + all steps
4. **Validation**: The compiled binary validates all workflow params against JSON schemas extracted via in-process reflection
5. **Execution**: Steps execute as direct function calls within the single binary

This is the same pattern `go test` uses — generate a main, compile, run, clean up.

## What users write

A project with custom steps looks like:

```
my-project/
  go.mod               # project module (no task-runner dependency needed)
  workflow.yaml
  steps/
    custom-validate/
      custom-validate.go       # package customvalidate: Params + Run
      custom-validate_test.go
      helpers/                 # subdirectories, resources — all just work
```

The step is a plain Go package — no `main()`, no framework imports:

```go
package customvalidate

type Params struct { ... }
func Run(p Params) error { ... }
```

The runner generates all the glue code. Users never see it.

## Standalone binary

`task-runner build` produces a self-contained binary that runs without Go:

```
task-runner build -o pipeline workflow.yaml   # build machine (has Go)
./pipeline run workflow.yaml                  # any machine (no Go needed)
./pipeline schema custom-validate             # inspect step params
./pipeline example custom-validate            # generate YAML snippet
```

The binary can be pushed to an OCI registry for slim CI environments:

```
oras push ghcr.io/org/pipeline:v1 pipeline:application/octet-stream
oras pull ghcr.io/org/pipeline:v1
./pipeline run workflow.yaml
```

## Packages

### `stepkit/`

The framework library. Provides:

- **`Runner` + `Register[P]`**: Step registry with type-safe registration via generics
- **`Runner.Main`**: CLI entry point for the compiled binary (`run`, `schema`, `example` subcommands)
- **Schema generation**: Uses [invopop/jsonschema](https://github.com/invopop/jsonschema) for standard JSON Schema (draft 2020-12). Descriptions from Go doc comments, constraints from `jsonschema` struct tags.
- **Validation**: Uses [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) v6 for param validation (types, enums, ranges, patterns, additional properties).
- **Example generation**: Produces example YAML values from the schema.

### `cmd/task-runner/`

The CLI tool. Handles step discovery, code generation, compilation, and running. Commands:
- `run` — discover + compile + validate + execute
- `build` — discover + compile to a standalone binary
- `init-step` — generate a new step package

## Step types

### Extension steps (implemented)

User-written Go packages in the project's `steps/` directory. Discovered automatically by the runner.

### Built-in steps (future)

Shipped as Go packages inside the task-runner module. Would be registered alongside extension steps in the generated dispatcher.

### Remote steps (future)

Third-party steps referenced by Go module coordinates (`github.com/org/step@v1.0.0`). The generated `go.mod` would include them as dependencies.

## Design decisions

**Why plain Go packages for steps?**
Steps have no framework imports, no `main()`, no `go.mod`. They're pure business logic. This means `go test ./steps/...` works from the project root, IDE support is native, and steps have zero coupling to the runner.

**Why generate a dispatcher?**
Go is statically compiled — imports must be known at compile time. The runner discovers steps at build time and generates the import/registration code. Same pattern as `go test`.

**Why a single binary?**
Debugging across subprocesses is painful. A single binary gives native `dlv` support, in-process schema reflection (no subprocess `--schema` call), and simple distribution for CI environments without Go.

**Why reflection for schema?**
Step authors define parameters as a plain Go struct — the single source of truth for both execution and validation. No separate schema files, no duplication.
