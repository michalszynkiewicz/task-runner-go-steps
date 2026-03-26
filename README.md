# wasmed-task-runner

Proof-of-concept task runner that executes custom workflow steps written in Go.

Step authors write a `Params` struct and a `Run` function — nothing else. The runner uses reflection to introspect the parameter schema at runtime and validates workflow inputs before execution. No separate schema files, no code generation, no boilerplate.

## Quick start

**Prerequisites:** Go 1.21+

### Run step tests

```
go run ./cmd/wasmed-task-runner test ./example/step-src
```

### Build a step

```
go run ./cmd/wasmed-task-runner build -o custom-validate ./example/step-src
```

### Run a workflow

The runner builds, validates all steps up front, then executes:

```
$ go run ./cmd/wasmed-task-runner run ./example/workflow.yaml
=== building steps ===
build ok

=== validating workflow ===
validation ok

=== step: validate ===
running custom-validate step
  strict=true config="release" retries=2
checking project structure... ok
checking required files... ok
=== step validate: done ===
```

Invalid params or missing step sources are caught before any step runs.

## Example step

```go
package main

import "fmt"

type Params struct {
    // Fail on warnings, not just errors.
    Strict bool `json:"strict"`
    // Build configuration name.
    Config string `json:"config" jsonschema:"enum=debug,enum=release"`
    // Number of retry attempts.
    Retries int `json:"retries" jsonschema:"minimum=0,maximum=10"`
}

func Run(p Params) error {
    fmt.Printf("strict=%v config=%s retries=%d\n", p.Strict, p.Config, p.Retries)
    return nil
}
```

That's the entire file. No `main()`, no imports beyond what your logic needs — the runner generates the glue at build time. Descriptions come from Go doc comments, constraints from `jsonschema` tags.

## Docs

- [Architecture](docs/architecture.md) — how it all fits together, design decisions
- [Writing Steps](docs/writing-steps.md) — how to create a custom step
- [CLI Reference](docs/cli.md) — all subcommands and flags

### Design proposals (not yet implemented)

- [Architecture: single binary](docs/architecture.md#target-architecture) — built-in + extension steps compiled into one binary, OCI packaging
- [Capabilities](docs/design-capabilities.md) — native Go libraries (go-github, client-go, cloud SDKs), future sandboxing options
- [Step Inputs/Outputs](docs/design-step-io.md) — typed outputs, cross-step wiring with `${{ steps.X.outputs.Y }}`, up-front type validation
