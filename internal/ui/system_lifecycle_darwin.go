//go:build darwin && cgo

package ui

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework Foundation

#include <stdint.h>
#include <dispatch/dispatch.h>
#import <AppKit/AppKit.h>
#import <Foundation/Foundation.h>

extern void pgpClientGoSystemLifecycleLocked(uintptr_t callbackID);

@interface PGPClientGoSystemLifecycleObserver : NSObject
@property(nonatomic, assign) uintptr_t callbackID;
@end

@implementation PGPClientGoSystemLifecycleObserver
- (void)handleNotification:(NSNotification *)notification {
	uintptr_t callbackID = self.callbackID;
	dispatch_async(dispatch_get_main_queue(), ^{
		pgpClientGoSystemLifecycleLocked(callbackID);
	});
}
@end

static void *PGPClientGoStartSystemLifecycleObserver(uintptr_t callbackID) {
	PGPClientGoSystemLifecycleObserver *observer = [[PGPClientGoSystemLifecycleObserver alloc] init];
	observer.callbackID = callbackID;

	NSNotificationCenter *workspaceCenter = [[NSWorkspace sharedWorkspace] notificationCenter];
	[workspaceCenter addObserver:observer selector:@selector(handleNotification:) name:NSWorkspaceWillSleepNotification object:nil];
	[workspaceCenter addObserver:observer selector:@selector(handleNotification:) name:NSWorkspaceScreensDidSleepNotification object:nil];
	[workspaceCenter addObserver:observer selector:@selector(handleNotification:) name:NSWorkspaceSessionDidResignActiveNotification object:nil];

	[[NSNotificationCenter defaultCenter] addObserver:observer selector:@selector(handleNotification:) name:NSApplicationWillTerminateNotification object:nil];
	return observer;
}

static void PGPClientGoStopSystemLifecycleObserver(void *observerPointer) {
	if (observerPointer == nil) {
		return;
	}
	PGPClientGoSystemLifecycleObserver *observer = (PGPClientGoSystemLifecycleObserver *)observerPointer;
	[[[NSWorkspace sharedWorkspace] notificationCenter] removeObserver:observer];
	[[NSNotificationCenter defaultCenter] removeObserver:observer];
	[observer release];
}
*/
import "C"

import (
	"sync"
	"sync/atomic"
)

type darwinSystemLifecycleNotifier struct{}

func newSystemLifecycleNotifier() systemLifecycleNotifier {
	return darwinSystemLifecycleNotifier{}
}

func (darwinSystemLifecycleNotifier) Start(lock func(systemLifecycleEvent)) func() {
	if lock == nil {
		return nil
	}
	id := registerSystemLifecycleHandler(lock)
	observer := C.PGPClientGoStartSystemLifecycleObserver(C.uintptr_t(id))
	if observer == nil {
		unregisterSystemLifecycleHandler(id)
		return nil
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			C.PGPClientGoStopSystemLifecycleObserver(observer)
			unregisterSystemLifecycleHandler(id)
		})
	}
}

var (
	systemLifecycleHandlerID uint64
	systemLifecycleHandlers  sync.Map
)

func registerSystemLifecycleHandler(lock func(systemLifecycleEvent)) uint64 {
	id := atomic.AddUint64(&systemLifecycleHandlerID, 1)
	systemLifecycleHandlers.Store(id, lock)
	return id
}

func unregisterSystemLifecycleHandler(id uint64) {
	systemLifecycleHandlers.Delete(id)
}
