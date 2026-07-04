//go:build darwin && cgo

package ui

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation

#include <stdint.h>
#include <dispatch/dispatch.h>
#import <Foundation/Foundation.h>

extern void pgpClientGoKeyValidityChanged(uintptr_t callbackID);

@interface PGPClientGoKeyValidityObserver : NSObject
@property(nonatomic, assign) uintptr_t callbackID;
@end

@implementation PGPClientGoKeyValidityObserver
- (void)handleNotification:(NSNotification *)notification {
	uintptr_t callbackID = self.callbackID;
	dispatch_async(dispatch_get_main_queue(), ^{
		pgpClientGoKeyValidityChanged(callbackID);
	});
}
@end

static void *PGPClientGoStartKeyValidityObserver(uintptr_t callbackID) {
	PGPClientGoKeyValidityObserver *observer = [[PGPClientGoKeyValidityObserver alloc] init];
	observer.callbackID = callbackID;

	NSNotificationCenter *center = [NSNotificationCenter defaultCenter];
	[center addObserver:observer selector:@selector(handleNotification:) name:NSSystemClockDidChangeNotification object:nil];
	[center addObserver:observer selector:@selector(handleNotification:) name:NSCalendarDayChangedNotification object:nil];
	return observer;
}

static void PGPClientGoStopKeyValidityObserver(void *observerPointer) {
	if (observerPointer == nil) {
		return;
	}
	PGPClientGoKeyValidityObserver *observer = (PGPClientGoKeyValidityObserver *)observerPointer;
	[[NSNotificationCenter defaultCenter] removeObserver:observer];
	[observer release];
}
*/
import "C"

import (
	"sync"
	"sync/atomic"
)

type darwinKeyValidityNotifier struct{}

func newKeyValidityNotifier() keyValidityNotifier {
	return darwinKeyValidityNotifier{}
}

func (darwinKeyValidityNotifier) Start(refresh func()) func() {
	if refresh == nil {
		return nil
	}
	id := registerKeyValidityHandler(refresh)
	observer := C.PGPClientGoStartKeyValidityObserver(C.uintptr_t(id))
	if observer == nil {
		unregisterKeyValidityHandler(id)
		return nil
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			C.PGPClientGoStopKeyValidityObserver(observer)
			unregisterKeyValidityHandler(id)
		})
	}
}

var (
	keyValidityHandlerID uint64
	keyValidityHandlers  sync.Map
)

func registerKeyValidityHandler(refresh func()) uint64 {
	id := atomic.AddUint64(&keyValidityHandlerID, 1)
	keyValidityHandlers.Store(id, refresh)
	return id
}

func unregisterKeyValidityHandler(id uint64) {
	keyValidityHandlers.Delete(id)
}
