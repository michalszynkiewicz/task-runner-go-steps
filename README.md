# task-runner

Proof-of-concept task runner that executes custom workflow steps written in Go.

Each step is a standard Go module — with its own `go.mod`, dependencies, and tests. The runner validates workflow params against the step's schema before execution. No magic, no code generation.

## Quick start

**Prerequisites:** Go 1.21+

### Create a new step

```
$ go run ./cmd/task-runner init-step ./steps/my-step

created ./steps/my-step/
  go.mod
  my-step.go
  my-step_test.go

add to your workflow.yaml:
  - step:
      name: my-step
      extension: steps/my-step
      params:
        name: example
```

### Test a step (standard Go tooling)

```
cd steps/my-step
go test -v ./...
```

### Run a workflow

```
$ go run ./cmd/task-runner run ./example/workflow.yaml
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

Invalid params are caught before any step runs.

### Generate a workflow YAML snippet for a step

```
$ go run ./cmd/task-runner example ./example/steps/custom-validate
- step:
    name: custom-validate
    extension: ./example/steps/custom-validate
    params:
      strict: true
      config: debug
      retries: 0
```

## Example step

```go
package main

import (
    "fmt"
    "task-runner/stepkit"
)

// Params defines the inputs for this step.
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

func main() { stepkit.Execute(Run) }
```

Each step is a real Go module. Use any Go library, `//go:embed` resources, helper packages in subdirectories — standard Go, nothing special.

## Docs

- [Architecture](docs/architecture.md) — how it all fits together, design decisions
- [Writing Steps](docs/writing-steps.md) — how to create a custom step
- [CLI Reference](docs/cli.md) — all subcommands and flags

### Design proposals (not yet implemented)

- [Architecture: single binary](docs/architecture.md#target-architecture) — built-in + extension steps compiled into one binary, OCI packaging
- [Capabilities](docs/design-capabilities.md) — native Go libraries (go-github, client-go, cloud SDKs), future sandboxing options
- [Step Inputs/Outputs](docs/design-step-io.md) — typed outputs, cross-step wiring with `${{ steps.X.outputs.Y }}`, up-front type validation
