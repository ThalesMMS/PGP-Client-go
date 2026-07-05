//go:build darwin && cgo && !ci

package ui

/*
#include <stdint.h>
*/
import "C"

import "unsafe"

//export pgpClientGoTextServiceRequested
func pgpClientGoTextServiceRequested(callbackID C.uintptr_t, operation C.int, pasteboard unsafe.Pointer, input *C.char) {
	dispatchNativeTextService(uint64(callbackID), int(operation), pasteboard, C.GoString(input))
}
