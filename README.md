# task-runner

Proof-of-concept task runner that executes custom workflow steps written in Go.

Step authors write a `Params` struct and a `Run` function — nothing else. The runner discovers steps, compiles everything into a single binary, validates params against the schema, and executes. Steps are plain Go packages with no framework imports.

## Quick start

**Prerequisites:** Go 1.25+

### Build task-runner

```
$ go build -o build/task-runner ./cmd/task-runner/
```

### Create a new step

```
$ task-runner init-step ./steps/my-step

created ./steps/my-step/
  my-step.go
  my-step_test.go

add to your workflow.yaml:
  - step:
      name: my-step
      extension: my-step
```

### Test a step (standard Go tooling)

```
go test ./steps/...
```

### Run a workflow

```
$ task-runner run workflow.yaml
=== validating workflow ===
validation ok

=== step: validate ===
running custom-validate step
  strict=true config="release" retries=2
checking project structure... ok
checking required files... ok
=== step validate: done ===
```

### Build a standalone binary (no Go needed to run)

```
$ task-runner build -o pipeline workflow.yaml
built pipeline

$ ./pipeline run workflow.yaml
```

## Example step

```go
package customvalidate

import "fmt"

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
```

That's the entire step. No `main()`, no framework imports. It's a plain Go package in the `steps/` directory.

## Docs

- [Architecture](docs/architecture.md) — how it all fits together, design decisions
- [Writing Steps](docs/writing-steps.md) — how to create a custom step
- [CLI Reference](docs/cli.md) — all subcommands and flags

### Design proposals (not yet implemented)

- [Capabilities](docs/design-capabilities.md) — native Go libraries (go-github, client-go, cloud SDKs), future sandboxing options
- [Step Inputs/Outputs](docs/design-step-io.md) — typed outputs, cross-step wiring with `${{ steps.X.outputs.Y }}`, up-front type validation
