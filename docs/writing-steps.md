# Writing Steps

## Step structure

A step is a directory containing `.go` files. No `go.mod`, no `main()` — the runner generates those at build time. Each step needs two things:

1. A **Params struct** — defines the parameters the step accepts
2. A **Run function** — `func Run(p Params) error` containing the step logic

```go
package main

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
    // ... step logic ...
    return nil
}
```

That's the entire file. The runner handles the rest.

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

## Testing steps

Write standard Go tests alongside your step code. Test the `Run` function directly with typed parameters:

```go
package main

import "testing"

func TestRun(t *testing.T) {
    err := Run(Params{Name: "test", Verbose: true, Count: 1})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
}
```

Run tests via the CLI:

```
wasmed-task-runner test ./path/to/step-src
```

## Referencing steps from a workflow

In `workflow.yaml`, the `extension` field names the step (matching the `.go` filename), and `params` provides the input:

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
