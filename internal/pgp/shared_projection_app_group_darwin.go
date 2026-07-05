//go:build darwin && cgo

package pgp

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation

#include <stdlib.h>
#import <Foundation/Foundation.h>

static char *PGPClientGoAppGroupContainerPath(const char *identifier) {
	@autoreleasepool {
		NSString *group = [NSString stringWithUTF8String:identifier];
		if (group == nil) {
			return NULL;
		}
		NSURL *url = [[NSFileManager defaultManager] containerURLForSecurityApplicationGroupIdentifier:group];
		if (url == nil) {
			return NULL;
		}
		const char *path = [[url path] UTF8String];
		if (path == NULL) {
			return NULL;
		}
		return strdup(path);
	}
}
*/
import "C"

import "unsafe"

func platformSharedAppGroupContainerPath(identifier string) string {
	cIdentifier := C.CString(identifier)
	defer C.free(unsafe.Pointer(cIdentifier))
	path := C.PGPClientGoAppGroupContainerPath(cIdentifier)
	if path == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(path))
	return C.GoString(path)
}
