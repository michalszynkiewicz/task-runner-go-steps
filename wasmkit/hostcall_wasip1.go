//go:build wasip1

package wasmkit

import "unsafe"

//go:wasmimport hostkit call
func _hostcall(reqPtr uint32, reqLen uint32, respPtr uint32, respCap uint32) int32

// rawHostCall sends a JSON request to the host and returns the JSON response.
func rawHostCall(req []byte) ([]byte, error) {
	const respBufSize = 1 << 20 // 1MB response buffer
	resp := make([]byte, respBufSize)

	reqPtr := uint32(uintptr(unsafe.Pointer(unsafe.SliceData(req))))
	respPtr := uint32(uintptr(unsafe.Pointer(unsafe.SliceData(resp))))

	n := _hostcall(reqPtr, uint32(len(req)), respPtr, uint32(respBufSize))
	if n < 0 {
		return nil, errHostCallFailed
	}

	return resp[:n], nil
}

var errHostCallFailed = hostCallError("host call failed")

type hostCallError string

func (e hostCallError) Error() string { return string(e) }
