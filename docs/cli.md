# CLI Reference

## `wasmed-task-runner test <step-src-dir>`

Runs `go test -v` for a step's source code.

The runner scaffolds a temporary build directory with a generated `go.mod` and `main()`, copies the `.go` files from `<step-src-dir>`, runs the tests, and cleans up.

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

## `wasmed-task-runner build [-o output] <step-src-dir>`

Compiles a step to a native binary.

| Flag | Default               | Description       |
|------|-----------------------|-------------------|
| `-o` | `<dir-basename>`      | Output file path  |

```
$ wasmed-task-runner build -o custom-validate ./example/step-src
built custom-validate
```

## `wasmed-task-runner run <workflow.yaml>`

Executes a workflow in three phases:

1. **Build** — compiles step-src/ to a native binary
2. **Validate** — checks all steps up front before any execution:
   - Step name is present
   - `extension` field points to an existing `.go` file in step-src/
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
  - step "validate": at '/strict': got string, want boolean
  - step "validate": at '/config': value must be one of 'debug', 'release'
  - step "validate": at '/retries': maximum: got 99, want 10
  - step "validate": at '': additional properties 'unknown_param' not allowed
  - step "deploy": source not found: nonexistent-step.go
error: 5 validation error(s)
```
