# CLI Reference

## `wasmed-task-runner test <step-src-dir>`

Runs `go test -v` for a step's source code.

The runner scaffolds a temporary build directory with a generated `go.mod`, copies the `.go` files from `<step-src-dir>`, runs the tests, and cleans up.

```
$ wasmed-task-runner test ./example/step-src
=== RUN   TestRun
running custom-validate step
  strict=true config="release" retries=3
--- PASS: TestRun (0.00s)
=== RUN   TestRunFailsOnEmptyConfig
--- PASS: TestRunFailsOnEmptyConfig (0.00s)
PASS
ok  	step	0.002s
```

## `wasmed-task-runner build [-o output.wasm] <step-src-dir>`

Compiles a step to a WASI WebAssembly module.

| Flag | Default                    | Description       |
|------|----------------------------|-------------------|
| `-o` | `<dir-basename>.wasm`      | Output file path  |

```
$ wasmed-task-runner build -o custom-validate.wasm ./example/step-src
built custom-validate.wasm
```

The build uses `GOOS=wasip1 GOARCH=wasm` to target WASI.

## `wasmed-task-runner run <workflow.yaml>`

Executes a workflow in three phases:

1. **Build** — compiles step-src/ to WASM once
2. **Validate** — checks all steps up front before any execution:
   - Step name is present
   - `run` field points to an existing `.go` file in step-src/
   - Params match the step's schema (types, required fields, no unknown fields)
   - All errors are collected and reported together
3. **Execute** — runs each step only if validation passed

```
$ wasmed-task-runner run ./example/workflow.yaml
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

### Validation errors

All errors across all steps are reported at once — no step executes until the entire workflow is valid:

```
=== building steps ===
build ok

=== validating workflow ===
workflow validation failed:
  - step "validate": missing required param "retries"
  - step "validate": param "strict": expected boolean, got string
  - step "validate": param "config": expected string, got int
  - step "deploy": source not found: nonexistent-step.go
  - step has no name
error: 5 validation error(s)
```
