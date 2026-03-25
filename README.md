# wasmed-task-runner

Proof-of-concept task runner that executes custom workflow steps written in Go, compiled to WebAssembly (WASI).

Step authors write a Go function with typed parameters. The runner uses reflection to introspect the parameter schema at runtime and validates workflow inputs before execution — no separate schema files, no code generation.

## Quick start

**Prerequisites:** Go 1.21+

### Run step tests

```
go run ./cmd/wasmed-task-runner test ./example/step-src
```

### Build a step to WASM

```
go run ./cmd/wasmed-task-runner build -o custom-validate.wasm ./example/step-src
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
type Params struct {
    Strict  bool   `json:"strict" desc:"fail on warnings"`
    Config  string `json:"config" desc:"build configuration name"`
}

func Run(p Params) error {
    // step logic here
    return nil
}

func main() { stepkit.Execute(Run) }
```

## Docs

- [Architecture](docs/architecture.md) — how it all fits together, design decisions
- [Writing Steps](docs/writing-steps.md) — how to create a custom step
- [CLI Reference](docs/cli.md) — all subcommands and flags

### Design proposals (not yet implemented)

- [Capabilities](docs/design-capabilities.md) — filesystem, env vars, network access for steps (WASI sandbox permissions)
- [Step Inputs/Outputs](docs/design-step-io.md) — typed outputs, cross-step wiring with `${{ steps.X.outputs.Y }}`, up-front type validation
