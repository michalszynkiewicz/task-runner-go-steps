package systeminfo

import "testing"

func TestRun(t *testing.T) {
	// Note: This test only works in native mode (without wasmkit host calls).
	// For full testing with host capabilities, use: task-runner wasm-run
	t.Skip("requires WASM runtime for host capabilities")
}
