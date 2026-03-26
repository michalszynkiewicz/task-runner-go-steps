# Design: Capabilities

## Problem

Steps need to do real work: read project files, fetch release info from APIs, check if a pod is running, talk to cloud services. With the single-binary model, steps run as native Go code — full stdlib access, full network, full filesystem.

## Approach

Since steps compile to native Go and run in-process, there are no sandbox restrictions to work around. Steps use standard Go libraries directly:

```go
import (
    "github.com/google/go-github/v60/github"
    "k8s.io/client-go/kubernetes"
)

func Run(p Params) error {
    // GitHub API — just use the library
    client := github.NewClient(nil)
    release, _, err := client.Repositories.GetLatestRelease(
        context.Background(), "kubernetes", "kubernetes",
    )
    // ...
}
```

No special helpers, no transport hacks, no capability declarations. Any Go library works: go-github, client-go, cloud SDKs, database drivers, gRPC — everything.

## Dependency management

Extensions declare their dependencies in their own `go.mod` (or the scaffold resolves them). Since all steps compile into a single binary, they share one dependency tree. If two steps need different major versions of the same library, Go modules handles this via import path versioning (`v1` vs `v2`).

## Future: sandboxing

If isolation between steps becomes a requirement (e.g., running untrusted third-party extensions), the options are:

1. **Subprocess mode**: Compile the step as a separate binary and run it as a subprocess (the current PoC model). Loses debugging and shared state.
2. **WASM mode**: Compile the step with `GOOS=wasip1` and run in wazero. Full sandbox, but limited stdlib (no raw networking).
3. **Container mode**: Run the step binary in a minimal container. Full isolation, full capabilities, but heavier.

For now, the single-binary in-process model is the right default. Steps are project-owned code written by the team — the same trust level as the rest of the codebase.
