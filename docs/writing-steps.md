# Writing Steps

## Step structure

A step is a directory containing `.go` files. No `go.mod` — the runner generates that at build time. Each step must be a `package main` with three things:

1. A **Params struct** — defines the parameters the step accepts
2. A **Run function** — `func Run(p Params) error` containing the step logic
3. A **main function** — one-liner that delegates to stepkit

```go
package main

import (
    "fmt"
    "wasmed-task-runner/stepkit"
)

type Params struct {
    Name    string `json:"name"    desc:"the target name"`
    Verbose bool   `json:"verbose" desc:"enable verbose output"`
    Count   int    `json:"count"   desc:"number of iterations"`
}

func Run(p Params) error {
    fmt.Printf("running for %s (verbose=%v, count=%d)\n", p.Name, p.Verbose, p.Count)
    // ... step logic ...
    return nil
}

func main() {
    stepkit.Execute(Run)
}
```

## Struct tags

| Tag    | Purpose                                         |
|--------|-------------------------------------------------|
| `json` | Controls the parameter name in YAML/JSON input  |
| `desc` | Human-readable description, included in schema  |

## Supported parameter types

| Go type           | JSON schema type | YAML example           |
|-------------------|------------------|------------------------|
| `string`          | `"string"`       | `name: hello`          |
| `bool`            | `"boolean"`      | `verbose: true`        |
| `int`, `int64`    | `"integer"`      | `count: 5`             |
| `float64`         | `"number"`       | `threshold: 0.95`      |
| `[]T`             | `"array"`        | `items: [a, b, c]`     |
| nested `struct`   | `"object"`       | `opts:\n  key: value`  |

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

In `workflow.yaml`, the `run` field names the step, and `params` provides the input:

```yaml
steps:
  - step:
      name: my-step
      run: my-step
      params:
        name: hello
        verbose: true
        count: 3
```

The runner validates `params` against the step's schema before execution. Type mismatches and missing required fields are reported as errors without running the step.
