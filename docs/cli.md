# CLI Reference

## `task-runner run <workflow.yaml>`

Discovers steps, compiles a single binary, validates params, and executes:

```
$ task-runner run workflow.yaml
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
=== validating workflow ===
workflow validation failed:
  - step "validate": at '/strict': got string, want boolean
  - step "validate": at '/config': value must be one of 'debug', 'release'
  - step "validate": at '/retries': maximum: got 99, want 10
  - step "validate": at '': additional properties 'unknown_param' not allowed
error: 4 validation error(s)
```

## `task-runner build [-o output] <workflow.yaml>`

Compiles a standalone binary that can run without Go installed:

```
$ task-runner build -o pipeline workflow.yaml
built pipeline
```

The binary includes all steps and the workflow runner. Use it on any machine:

```
./pipeline run workflow.yaml          # execute the workflow
./pipeline schema custom-validate     # inspect a step's JSON schema
./pipeline example custom-validate    # generate a YAML snippet with example values
```

Default output filename is `pipeline`.

## `task-runner init-step <step-dir>`

Generates a new step package:

```
$ task-runner init-step ./steps/my-step

created ./steps/my-step/
  my-step.go
  my-step_test.go

add to your workflow.yaml:
  - step:
      name: my-step
      extension: my-step
```

The generated step is a plain Go package — test it with `go test ./steps/my-step/`.

## Compiled binary subcommands

The binary produced by `task-runner build` (or compiled on-the-fly by `task-runner run`) supports:

| Command | Description |
|---------|-------------|
| `run <workflow.yaml>` | Validate and execute the workflow |
| `schema <step-name>` | Print the step's JSON Schema |
| `example <step-name>` | Print a workflow YAML snippet with example param values |
