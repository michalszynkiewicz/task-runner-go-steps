//go:build !wasip1

package wasmkit

import "fmt"

// rawHostCall is a stub for native builds. Steps that use host capabilities
// should be tested via the WASM runtime. For unit testing, mock at the
// Exec/HTTP/SetOutput level instead.
func rawHostCall(_ []byte) ([]byte, error) {
	return nil, fmt.Errorf("wasmkit: host calls are only available in WASM mode")
}
