# CLI Reference

## `task-runner run <workflow.yaml>`

Executes a workflow in three phases:

1. **Build** — compiles each extension step with `go build`
2. **Validate** — checks all steps up front before any execution:
   - Params match the step's schema (types, required fields, enums, ranges)
   - All errors are collected and reported together
3. **Execute** — runs each step only if validation passed

```
$ task-runner run ./example/workflow.yaml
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
error: 4 validation error(s)
```

## `task-runner init-step <step-dir>`

Generates a new step with `go.mod`, step source, and test file:

```
$ task-runner init-step ./steps/my-step

created ./steps/my-step/
  go.mod
  my-step.go
  my-step_test.go

add to your workflow.yaml:
  - step:
      name: my-step
      extension: steps/my-step
      params:
        name: example
```

The generated step is a standard Go module. Use `go test`, `go run`, `go get` — no special tooling.

## `task-runner example <step-dir>`

Prints a ready-to-paste workflow YAML snippet for a step, with example param values derived from the schema:

```
$ task-runner example ./example/steps/custom-validate
- step:
    name: custom-validate
    extension: ./example/steps/custom-validate
    params:
      strict: true
      config: debug
      retries: 0
```

Values come from the schema: first enum value, minimum for numbers, type defaults for booleans/strings.
