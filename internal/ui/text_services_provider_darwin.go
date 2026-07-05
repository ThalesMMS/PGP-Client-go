//go:build darwin && cgo && !ci

package ui

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework AppKit -framework Foundation

#include <stdlib.h>
#include <stdint.h>
#include <dispatch/dispatch.h>
#import <AppKit/AppKit.h>
#import <Foundation/Foundation.h>

extern void pgpClientGoTextServiceRequested(uintptr_t callbackID, int operation, void *pasteboard, char *input);

enum {
	PGPClientGoTextServiceEncrypt = 1,
	PGPClientGoTextServiceDecrypt = 2,
	PGPClientGoTextServiceSign = 3
};

@interface PGPClientGoTextServicesProvider : NSObject
@property(nonatomic, assign) uintptr_t callbackID;
@end

@implementation PGPClientGoTextServicesProvider
- (void)handleTextService:(int)operation pasteboard:(NSPasteboard *)pasteboard error:(NSString **)error {
	NSString *input = [pasteboard stringForType:NSPasteboardTypeString];
	if (input == nil || [input length] == 0) {
		if (error != NULL) {
			*error = @"No text selected";
		}
		return;
	}
	[pasteboard retain];
	pgpClientGoTextServiceRequested(self.callbackID, operation, pasteboard, (char *)[input UTF8String]);
}

- (void)encryptService:(NSPasteboard *)pasteboard userData:(NSString *)userData error:(NSString **)error {
	[self handleTextService:PGPClientGoTextServiceEncrypt pasteboard:pasteboard error:error];
}

- (void)decryptService:(NSPasteboard *)pasteboard userData:(NSString *)userData error:(NSString **)error {
	[self handleTextService:PGPClientGoTextServiceDecrypt pasteboard:pasteboard error:error];
}

- (void)signService:(NSPasteboard *)pasteboard userData:(NSString *)userData error:(NSString **)error {
	[self handleTextService:PGPClientGoTextServiceSign pasteboard:pasteboard error:error];
}
@end

static void *PGPClientGoStartTextServicesProvider(uintptr_t callbackID) {
	PGPClientGoTextServicesProvider *provider = [[PGPClientGoTextServicesProvider alloc] init];
	provider.callbackID = callbackID;
	dispatch_async(dispatch_get_main_queue(), ^{
		[NSApp setServicesProvider:provider];
		NSUpdateDynamicServices();
	});
	return provider;
}

static void PGPClientGoStopTextServicesProvider(void *providerPointer) {
	if (providerPointer == nil) {
		return;
	}
	PGPClientGoTextServicesProvider *provider = (PGPClientGoTextServicesProvider *)providerPointer;
	dispatch_async(dispatch_get_main_queue(), ^{
		if ([NSApp servicesProvider] == provider) {
			[NSApp setServicesProvider:nil];
			NSUpdateDynamicServices();
		}
		[provider release];
	});
}

static void PGPClientGoTextServiceWritePasteboard(void *pasteboardPointer, const char *output) {
	if (pasteboardPointer == nil) {
		return;
	}
	NSPasteboard *pasteboard = (NSPasteboard *)pasteboardPointer;
	NSString *result = output == nil ? nil : [[NSString alloc] initWithUTF8String:output];
	dispatch_async(dispatch_get_main_queue(), ^{
		if (result != nil) {
			[pasteboard clearContents];
			[pasteboard setString:result forType:NSPasteboardTypeString];
			[result release];
		}
		[pasteboard release];
	});
}

static void PGPClientGoTextServiceReleasePasteboard(void *pasteboardPointer) {
	if (pasteboardPointer == nil) {
		return;
	}
	NSPasteboard *pasteboard = (NSPasteboard *)pasteboardPointer;
	dispatch_async(dispatch_get_main_queue(), ^{
		[pasteboard release];
	});
}
*/
import "C"

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

func startTextServicesProvider(desktop *Desktop) func() {
	if desktop == nil {
		return nil
	}
	id := registerTextServiceHandler(desktop)
	provider := C.PGPClientGoStartTextServicesProvider(C.uintptr_t(id))
	if provider == nil {
		unregisterTextServiceHandler(id)
		return nil
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			C.PGPClientGoStopTextServicesProvider(provider)
			unregisterTextServiceHandler(id)
		})
	}
}

var (
	textServiceHandlerID uint64
	textServiceHandlers  sync.Map
)

func registerTextServiceHandler(desktop *Desktop) uint64 {
	id := atomic.AddUint64(&textServiceHandlerID, 1)
	textServiceHandlers.Store(id, desktop)
	return id
}

func unregisterTextServiceHandler(id uint64) {
	textServiceHandlers.Delete(id)
}

func dispatchNativeTextService(callbackID uint64, operation int, pasteboard unsafe.Pointer, input string) {
	handler, ok := textServiceHandlers.Load(callbackID)
	if !ok {
		C.PGPClientGoTextServiceReleasePasteboard(pasteboard)
		return
	}
	desktop, ok := handler.(*Desktop)
	if !ok || desktop == nil {
		C.PGPClientGoTextServiceReleasePasteboard(pasteboard)
		return
	}
	go desktop.handleNativeTextService(nativeTextServiceOperation(operation), input, pasteboard)
}

func nativeTextServiceOperation(operation int) textServiceOperation {
	switch operation {
	case 1:
		return textServiceEncrypt
	case 2:
		return textServiceDecrypt
	case 3:
		return textServiceSign
	default:
		return ""
	}
}

func (d *Desktop) handleNativeTextService(operation textServiceOperation, input string, pasteboard unsafe.Pointer) {
	output, ok, err := d.performNativeTextService(operation, input)
	if !ok {
		C.PGPClientGoTextServiceReleasePasteboard(pasteboard)
		return
	}
	if err != nil {
		C.PGPClientGoTextServiceReleasePasteboard(pasteboard)
		fyne.Do(func() {
			dialog.ShowError(err, d.window)
			d.setStatus(fmt.Sprintf(d.tr(textStatusFailed), errorText(err)))
		})
		return
	}
	cOutput := C.CString(output)
	C.PGPClientGoTextServiceWritePasteboard(pasteboard, cOutput)
	C.free(unsafe.Pointer(cOutput))
	fyne.Do(func() {
		d.setStatus(d.textServiceStatus(operation))
	})
}

func (d *Desktop) textServiceStatus(operation textServiceOperation) string {
	switch operation {
	case textServiceEncrypt:
		return d.tr(textClipboardEncrypted)
	case textServiceDecrypt:
		return d.tr(textClipboardDecrypted)
	case textServiceSign:
		return d.tr(textSignDone)
	default:
		return d.tr(textStatusReady)
	}
}
