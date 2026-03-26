# Writing Steps

## Step structure

Each step is a standard Go module in its own directory:

```
steps/my-step/
  go.mod               # Go module with task-runner/stepkit dependency
  my-step.go           # Params struct + Run function + main()
  my-step_test.go      # standard Go tests
  helpers/             # optional: helper packages
    util.go
  templates/           # optional: embedded resources
    report.tmpl
```

A step needs three things:

1. A **Params struct** — defines the parameters the step accepts
2. A **Run function** — `func Run(p Params) error` containing the step logic
3. A **main function** — one-liner: `func main() { stepkit.Execute(Run) }`

```go
package main

import (
    "fmt"
    "task-runner/stepkit"
)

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

func main() { stepkit.Execute(Run) }
```

## Creating a step

The fastest way to start:

```
task-runner init-step ./steps/my-step
```

This generates `go.mod`, the step `.go` file, and a test file. Then use standard Go tooling:

```
cd steps/my-step
go test -v ./...       # run tests
go run . --schema      # inspect the JSON schema
go run . --example     # see example param values
```

## go.mod and dependencies

Each step has its own `go.mod`. During local development, it uses a `replace` directive to point to the local task-runner source:

```
module my-step

go 1.25.6

require task-runner v0.0.0

replace task-runner => ../../
```

When task-runner is published as a Go module, the `replace` directive is removed and the real module coordinates are used:

```
module my-step

go 1.25.6

require github.com/yourorg/task-runner v1.2.0
```

Add any other dependencies with standard `go get`:

```
go get github.com/google/go-github/v60
```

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

Use standard Go tests — no special tooling:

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

```
cd steps/my-step
go test -v ./...
```

## Referencing steps from a workflow

The `extension` field is the path to the step directory (relative to the workflow file):

```yaml
steps:
  - step:
      name: my-step
      extension: steps/my-step
      params:
        name: hello
        verbose: true
        count: 3
```

The runner validates `params` against the step's schema before execution. Type mismatches, constraint violations, and missing required fields are all reported as errors without running any step.
