# Writing Steps

## Step structure

A step is a Go package in a subdirectory of `steps/`. It needs two things:

1. A **Params struct** — defines the parameters the step accepts
2. A **Run function** — `func Run(p Params) error` containing the step logic

```go
package customvalidate

import "fmt"

// Params defines the inputs for this step.
type Params struct {
    // The target name.
    Name string `json:"name"`
    // Enable verbose output.
    Verbose bool `json:"verbose"`
    // Number of iterations.
    Count int `json:"count" jsonschema:"minimum=1,maximum=100"`
}

func Run(p Params) error {
    fmt.Printf("running for %s (verbose=%v, count=%d)\n", p.Name, p.Verbose, p.Count)
    return nil
}
```

That's the entire file. No `main()`, no framework imports — the runner handles all the wiring.

## Creating a step

The fastest way to start:

```
task-runner init-step ./steps/my-step
```

This generates the step `.go` file and a test file. Then use standard Go tooling:

```
go test ./steps/my-step/
```

## Using libraries and resources

Steps are regular Go packages within your project module. You can:

- Import any Go library (add it to your project's `go.mod` with `go get`)
- Use `//go:embed` for templates, configs, SQL files
- Create helper sub-packages in subdirectories
- Use `testdata/` for test fixtures

Everything works because steps are standard Go — no special build process for the step itself.

## Struct tags

| Tag          | Purpose                                                            |
|--------------|--------------------------------------------------------------------|
| `json`       | Controls the parameter name in YAML/JSON input                     |
| `jsonschema` | Constraints: `enum`, `minimum`, `maximum`, `pattern`, `minLength`, etc. |

Descriptions are taken from **Go doc comments** above each field — no special tag needed.

Schema generation uses [invopop/jsonschema](https://github.com/invopop/jsonschema), which produces standard JSON Schema (draft 2020-12). See its docs for the full list of supported `jsonschema` tag values.

## Supported parameter types

| Go type           | JSON schema type | YAML example           |
|-------------------|------------------|------------------------|
| `string`          | `"string"`       | `name: hello`          |
| `bool`            | `"boolean"`      | `verbose: true`        |
| `int`, `int64`    | `"integer"`      | `count: 5`             |
| `float64`         | `"number"`       | `threshold: 0.95`      |
| `[]T`             | `"array"`        | `items: [a, b, c]`     |
| nested `struct`   | `"object"`       | `opts:\n  key: value`  |

## Constraints

Use the `jsonschema` tag for validation constraints:

```go
type Params struct {
    // Build configuration.
    Config string `json:"config" jsonschema:"enum=debug,enum=release"`
    // Number of retries.
    Retries int `json:"retries" jsonschema:"minimum=0,maximum=10"`
    // Output pattern.
    Pattern string `json:"pattern" jsonschema:"pattern=^[a-z]+$"`
}
```

The runner validates these constraints before execution. Invalid values produce clear errors:

```
at '/config': value must be one of 'debug', 'release'
at '/retries': maximum: got 99, want 10
```

## Using host capabilities (WASM mode)

When running in WASM mode (`task-runner wasm-run`), steps can use the `wasmkit` package to access host-provided capabilities:

```go
package mystep

import (
    "fmt"
    "task-runner/wasmkit"
)

type Params struct {
    Repo string `json:"repo"`
}

func Run(p Params) error {
    // Execute a command on the host.
    result, err := wasmkit.Exec("git", "log", "--oneline", "-5")
    if err != nil {
        return err
    }
    fmt.Println(result.Stdout)

    // Make an HTTP request.
    body, err := wasmkit.HTTPGet("https://api.github.com/repos/" + p.Repo)
    if err != nil {
        return err
    }
    fmt.Println(body)

    // Set an output for downstream steps.
    return wasmkit.SetOutput("status", "ok")
}
```

Steps that import `wasmkit` will only work in WASM mode. Steps without `wasmkit` work in both native and WASM mode.

See [wasm-steps.md](wasm-steps.md) for the full capabilities reference.

## Testing steps

Use standard Go tests from the project root:

```go
package customvalidate

import "testing"

func TestRun(t *testing.T) {
    err := Run(Params{Name: "test", Verbose: true, Count: 1})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
}
```

```
go test ./steps/...
```

## Referencing steps from a workflow

The `extension` field matches the step's directory name under `steps/`:

```yaml
steps:
  - step:
      name: my-step
      extension: my-step
      params:
        name: hello
        verbose: true
        count: 3
```

The runner validates `params` against the step's schema before execution. Type mismatches, constraint violations, and missing required fields are all reported as errors without running any step.
