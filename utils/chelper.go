package utils

import (
	"os"
	"path"
	"unsafe"
)

// #include <load_so.h>
// #cgo LDFLAGS: -ldl
import "C"

var LibPath string

func ParseStack(map_buffer string, opt *UnwindOption, ubuf *UnwindBuf) string {
	stack_str := C.get_stack(C.CString(LibPath), C.CString(map_buffer), unsafe.Pointer(opt), unsafe.Pointer(&ubuf.Regs[0]), unsafe.Pointer(&ubuf.Data[0]))
	// Convert char* to a Go string.
	return C.GoString(stack_str)
}

func ParseStackV2(pid uint32, opt *UnwindOption, ubuf *UnwindBuf) string {
	stack_str := C.get_stackv2(C.CString(LibPath), C.int(pid), unsafe.Pointer(opt), unsafe.Pointer(&ubuf.Regs[0]), unsafe.Pointer(&ubuf.Data[0]))
	// Convert char* to a Go string.
	return C.GoString(stack_str)
}

func init() {
	exec_path, err := os.Executable()
	if err != nil {
		return
	}
	// Resolve this once up front so later calls can reuse it.
	exec_path = path.Dir(exec_path)
	LibPath = exec_path + "/" + "preload_libs"
}
