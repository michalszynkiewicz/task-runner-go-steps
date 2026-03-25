# Design: WASI Capabilities

## Problem

Steps run in a WASM sandbox — by default they cannot access the filesystem, network, or environment variables. Steps need to do real work: read project files, fetch release info from APIs, check if a pod is running, etc.

## Approach

Capabilities are **not** a step author concern. The step author writes Go code and uses helpers from `stepkit`. The **workflow author** controls sandbox permissions at the workflow level.

### Sandbox modes

```yaml
kind: Workflow
metadata:
  name: build-the-world

sandbox: full  # or "read-only" (default)
```

| Mode        | Filesystem                                        | Env vars              | Network          |
|-------------|---------------------------------------------------|-----------------------|------------------|
| `read-only` | Project root mounted at `/workspace`, read-only   | None                  | No               |
| `full`      | Project root mounted at `/workspace`, read-write  | All inherited from host | Yes (via stepkit) |

`read-only` is the default. For now, most real workflows will use `full`. Finer-grained modes (per-step overrides, network-only, etc.) can be added later.

## Filesystem and env vars

These are handled by wazero's built-in WASI support:

```go
fsConfig := wazero.NewFSConfig()
switch mode {
case "full":
    fsConfig = fsConfig.WithDirMount(projectDir, "/workspace")
    // moduleConfig.WithEnv(k, v) for all host env vars
case "read-only":
    fsConfig = fsConfig.WithReadOnlyDirMount(projectDir, "/workspace")
}
```

Step authors use standard Go APIs — `os.ReadFile("/workspace/...")`, `os.Getenv("...")`.

## Network access

WASI preview 1 has no socket API, so Go's `net/http` does not work inside `GOOS=wasip1` modules. We solve this with a **host function bridge**: the runner exposes an HTTP function that the step calls through `stepkit`.

### How it works

The trick is combining wazero host functions with file-based data passing to avoid manual memory management:

1. Runner mounts a temp dir at `/stepkit/net` inside the sandbox (read-write)
2. Step calls `stepkit.Fetch(url)` which:
   - Writes the request to `/stepkit/net/request.json`
   - Calls a host function `do_fetch()` (no params — just a signal)
   - Reads the response from `/stepkit/net/response.json`
3. The host function (running on the host, implemented by the runner):
   - Reads `/stepkit/net/request.json` from the host-side temp dir
   - Makes the actual HTTP request
   - Writes the response to `/stepkit/net/response.json`
   - Returns — wazero resumes the WASM module

This works because wazero pauses the module while the host function executes. From the step's perspective, `stepkit.Fetch()` is a blocking call.

### Step author experience

Step authors use **standard Go libraries** — go-github, client-go, cloud SDKs, anything that uses `net/http`. No special APIs needed.

```go
import (
    "github.com/google/go-github/v60/github"
    "wasmed-task-runner/stepkit"
)

func Run(p Params) error {
    client := github.NewClient(nil)
    release, _, err := client.Repositories.GetLatestRelease(
        context.Background(), "kubernetes", "kubernetes",
    )
    if err != nil {
        return err
    }
    fmt.Printf("latest k8s release: %s\n", release.GetTagName())
    return nil
}
```

This works because stepkit transparently replaces Go's HTTP transport.

### How it works: transparent HTTP transport

Go's `net/http` compiles fine under `GOOS=wasip1` — the types, interfaces, and client code are all pure Go. What doesn't work is `net.Dial` (WASI preview 1 has no sockets), which means the default `http.Transport` can't connect. But `http.Client` uses the `http.RoundTripper` interface, and we can replace it.

stepkit provides a custom `RoundTripper` that routes HTTP requests through the host function bridge:

```go
// stepkit/transport.go

type wasmTransport struct{}

func (t *wasmTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    // Serialize the full HTTP request (method, URL, headers, body)
    // to /stepkit/net/request.json
    serialized := serializeRequest(req)
    os.WriteFile("/stepkit/net/request.json", serialized, 0644)

    doFetch() // host function — blocks until HTTP completes on the host

    // Read and deserialize the full HTTP response
    // (status code, headers, body) from /stepkit/net/response.json
    data, _ := os.ReadFile("/stepkit/net/response.json")
    return deserializeResponse(data)
}

//go:wasmimport stepkit do_fetch
func doFetch()

func init() {
    http.DefaultTransport = &wasmTransport{}
}
```

The `init()` installs the transport automatically when the step imports `stepkit`. Every Go HTTP library that uses `http.DefaultClient` or creates clients with the default transport works transparently — go-github, client-go, AWS SDK, etc.

### What this covers and what it doesn't

**Works** (uses `net/http` under the hood):
- go-github, go-gitlab, and other API clients
- Kubernetes client-go (API calls)
- Cloud SDKs (AWS, GCP, Azure)
- Any REST/HTTP client library
- `http.Get`, `http.Post`, etc.

**Doesn't work** (raw sockets, not HTTP):
- Libraries using raw TCP/UDP (e.g., direct database connections)
- gRPC over raw HTTP/2 without net/http (rare — most Go gRPC uses the HTTP transport)
- WebSocket connections after the upgrade

This covers the vast majority of use cases for a task runner (API calls, webhooks, fetching artifacts).

### Runner side (host function registration)

```go
// runner/runner.go

netDir, _ := os.MkdirTemp("", "stepkit-net-*")
defer os.RemoveAll(netDir)

fsConfig := fsConfig.WithDirMount(netDir, "/stepkit/net")

wazero.NewHostModuleBuilder("stepkit").
    NewFunctionBuilder().
    WithFunc(func(ctx context.Context) {
        reqData, _ := os.ReadFile(filepath.Join(netDir, "request.json"))
        req := deserializeToHTTPRequest(reqData)

        resp, err := http.DefaultClient.Do(req)
        if err != nil {
            writeErrorResponse(netDir, err)
            return
        }
        defer resp.Body.Close()
        writeHTTPResponse(netDir, resp) // serialize status, headers, body
    }).
    Export("do_fetch").
    Instantiate(ctx, r)
```

### Why file-based instead of memory pointers?

Passing data through WASM linear memory requires the step to allocate buffers and pass pointer+length pairs through the host function. This works but is fiddly and error-prone. Using the mounted filesystem as a data channel:

- Avoids all memory management complexity
- Uses Go's standard `os.ReadFile`/`os.WriteFile`
- The temp dir is private to the step execution — no security concern
- Performance is fine for API calls (file I/O is negligible vs network latency)

### stepkit.Fetch — convenience helper

For steps that don't need a full client library, stepkit also provides a simple helper:

```go
body, err := stepkit.Fetch("https://api.example.com/releases/latest")
```

This uses `http.Get` under the hood, which goes through the same transport.
