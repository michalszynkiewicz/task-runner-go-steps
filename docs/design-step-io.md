# Design: Step Inputs and Outputs

## Problem

Steps need to produce structured results that downstream steps consume. For example, a "discover" step produces a list of files, and a "process" step takes that list as input.

## Output declaration

Step authors declare an `Output` struct alongside `Params`. The `Run` function returns it:

```go
package customdiscover

// Params defines the inputs.
type Params struct {
    // Directory to scan.
    Dir string `json:"dir"`
    // File extension to match.
    Extension string `json:"extension"`
}

// Output defines the results.
type Output struct {
    // Matched file paths.
    Files []string `json:"files"`
    // Number of files found.
    Count int `json:"count"`
}

func Run(p Params) (Output, error) {
    // ... scan directory ...
    return Output{Files: matched, Count: len(matched)}, nil
}
```

Steps without outputs continue returning just `error`.

## How outputs flow between steps

The runner captures each step's `Output` and makes it available to downstream steps via an expression syntax in param values:

```yaml
steps:
  - step:
      name: discover
      extension: file-scanner
      params:
        dir: src
        extension: .go

  - step:
      name: process
      extension: file-processor
      params:
        files: ${{ steps.discover.outputs.files }}
        count: ${{ steps.discover.outputs.count }}
        extra_flag: true
```

### Expression resolution

- The runner resolves expressions as steps execute, maintaining an output store keyed by step name.
- If a param value is **entirely** an expression, the resolved value preserves the original type (array stays an array, int stays an int).
- If a param mixes text and expressions (`"prefix-${{ steps.X.outputs.Y }}"`), the result is string concatenation.

## How outputs are captured

With the single-binary in-process model, this is straightforward. The dispatcher calls `Run` and receives the `Output` struct directly:

```go
// In the generated dispatcher
output, err := customdiscover.Run(params)
if err != nil {
    return err
}
outputs["discover"] = output
```

No filesystem tricks, no stdout parsing — just a Go function return.

## Up-front validation

The runner validates output-to-input compatibility **before any step executes**:

1. Extracts every step's input and output schemas via reflection
2. Scans all param values for `${{ steps.X.outputs.Y }}` expressions
3. For each expression, validates:
   - Source step `X` exists and appears before the current step
   - Source step `X` declares an output field `Y`
   - Output type of `Y` is compatible with the expected input type

Example validation errors:

```
workflow validation failed:
  - step "process" param "files": step "discover" outputs "files" as array, but expected string
  - step "process" param "count": references step "analyze" which has not run yet
  - step "process" param "data": step "discover" has no output field "data"
```

## Testing steps with outputs

Test the `Run` function directly — standard Go tests:

```go
func TestRun(t *testing.T) {
    out, err := Run(Params{Dir: "testdata", Extension: ".txt"})
    if err != nil {
        t.Fatal(err)
    }
    if out.Count != 3 {
        t.Errorf("expected 3 files, got %d", out.Count)
    }
}
```

## stepkit API

Two variants:

```go
// Steps without outputs
stepkit.Register("step-name", runFn func(P) error)

// Steps with outputs
stepkit.RegisterWithOutput("step-name", runFn func(P) (O, error))
```

Both register the step's `Run` function and its schema(s) in the dispatcher's registry.

## Complete workflow example

```yaml
kind: Workflow
metadata:
  name: scan-and-process

steps:
  - step:
      name: get-code
      builtin: checkout
      params:
        repo: github.com/org/app

  - step:
      name: discover
      extension: file-scanner
      params:
        dir: src
        extension: .go

  - step:
      name: process
      extension: file-processor
      params:
        files: ${{ steps.discover.outputs.files }}
        count: ${{ steps.discover.outputs.count }}

  - step:
      name: publish
      builtin: upload
      params:
        path: ./dist
```

## Open questions

- **Nested output access**: Currently flat field access only (`outputs.files`). Nested access (`outputs.config.name`) can be added later.
- **Output size**: In-process outputs are Go structs in memory — no inherent limit, but large outputs (e.g., file contents) should use paths rather than inline data.
