# Design: Step Inputs and Outputs

## Problem

Steps need to produce structured results that downstream steps consume. Currently `Run(p Params) error` returns only success/failure, and stdout is opaque log output.

## Output declaration

Step authors declare an `Output` struct, same as they do for `Params`:

```go
type Params struct {
    Dir string `json:"dir" desc:"directory to scan"`
}

type Output struct {
    Files []string `json:"files" desc:"discovered file paths"`
    Count int      `json:"count" desc:"number of files"`
}

func Run(p Params) (Output, error) {
    // ...
    return Output{Files: matched, Count: len(matched)}, nil
}

func main() {
    stepkit.ExecuteWithOutput[Params, Output](Run)
}
```

The `Run` function signature changes from `func(P) error` to `func(P) (O, error)`. Steps without outputs continue using `stepkit.Execute(Run)`.

## How outputs are returned

**Filesystem-based**: the runner mounts a temp directory at `/stepkit/output` inside the sandbox. After `Run` returns, the stepkit framework writes JSON to `/stepkit/output/result.json`. The runner reads it from the host side.

This keeps stdout clean for logs. The step author never interacts with the output path — they return a typed struct and the framework handles serialization:

```go
// Inside stepkit.ExecuteWithOutput, after runFn returns:
outputJSON, _ := json.Marshal(output)
os.WriteFile("/stepkit/output/result.json", outputJSON, 0644)
```

## Schema extraction

A new `--output-schema` mode emits the JSON schema of the Output struct:

```
$ step --output-schema
{
  "type": "object",
  "properties": {
    "files": { "type": "array", "items": { "type": "string" } },
    "count": { "type": "integer" }
  },
  "required": ["files", "count"]
}
```

## Referencing outputs in the workflow

Expression syntax in param values (familiar from GitHub Actions):

```yaml
steps:
  - step:
      name: discover
      run: file-scanner
      params:
        dir: src
        extension: .go

  - step:
      name: process
      run: file-processor
      params:
        files: ${{ steps.discover.outputs.files }}
        count: ${{ steps.discover.outputs.count }}
        extra_flag: true
```

### Expression resolution

- The runner resolves expressions between steps during execution, maintaining an output store keyed by step name.
- If a param value is **entirely** an expression, the resolved value preserves the original type (array stays an array, int stays an int).
- If a param mixes text and expressions (`"prefix-${{ steps.X.outputs.Y }}"`), the result is string concatenation.

## Up-front validation

This is the most valuable part: the runner validates output-to-input compatibility **before any step executes**.

During Phase 2, the runner:

1. Extracts every step's input schema (`--schema`) and output schema (`--output-schema`)
2. Scans all param values for `${{ steps.X.outputs.Y }}` expressions
3. For each expression, validates:
   - Source step `X` exists and appears before the current step
   - Source step `X` has an output field `Y`
   - Output type of `Y` matches the expected input type

Example validation errors:

```
workflow validation failed:
  - step "process" param "files": step "discover" outputs "files" as array, but expected string
  - step "process" param "count": references step "analyze" which has not run yet
  - step "process" param "data": step "discover" has no output field "data"
```

## Testing steps with outputs

Test the `Run` function directly — no WASM or framework needed:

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

## stepkit API surface

Four entry points covering the matrix of outputs and capabilities:

```go
// No outputs, no capabilities (existing, unchanged)
stepkit.Execute[P any](runFn func(P) error)

// With outputs, no capabilities
stepkit.ExecuteWithOutput[P, O any](runFn func(P) (O, error))

// No outputs, with capabilities
stepkit.ExecuteWithCaps[P, C any](runFn func(P) error)

// With outputs and capabilities
stepkit.ExecuteAll[P, O, C any](runFn func(P) (O, error))
```

Each handles `--schema`, `--output-schema`, `--capabilities`, and normal execution mode.

## Complete workflow example

```yaml
kind: Workflow
metadata:
  name: scan-and-process

allow:
  fs:
    - guest_path: /workspace
      host_path: ./project
      read_only: true

steps:
  - step:
      name: discover
      run: file-scanner
      params:
        dir: src
        extension: .go

  - step:
      name: process
      run: file-processor
      params:
        files: ${{ steps.discover.outputs.files }}
        count: ${{ steps.discover.outputs.count }}
```

## Open questions

- **One WASM module per step vs shared module**: The current runner builds all of `step-src/` into one module. Per-step outputs and capabilities likely need one module per step (or per `run` value). This is the biggest architectural change.
- **Nested output access**: The design supports flat field access (`outputs.files`). Nested access (`outputs.config.name`) can be added later.
- **Output size limits**: Filesystem-based output has no inherent limit. A production system should cap it.
