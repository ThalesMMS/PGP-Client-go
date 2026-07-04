//go:build darwin && cgo

package ui

/*
#include <stdint.h>
*/
import "C"

//export pgpClientGoSystemLifecycleLocked
func pgpClientGoSystemLifecycleLocked(callbackID C.uintptr_t) {
	handler, ok := systemLifecycleHandlers.Load(uint64(callbackID))
	if !ok {
		return
	}
	handler.(func(systemLifecycleEvent))(systemLifecycleEvent{})
}
