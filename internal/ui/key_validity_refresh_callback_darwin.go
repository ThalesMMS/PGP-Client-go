//go:build darwin && cgo

package ui

/*
#include <stdint.h>
*/
import "C"

//export pgpClientGoKeyValidityChanged
func pgpClientGoKeyValidityChanged(callbackID C.uintptr_t) {
	handler, ok := keyValidityHandlers.Load(uint64(callbackID))
	if !ok {
		return
	}
	handler.(func())()
}
