//go:build darwin && cgo && !ci

package ui

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation

#include <stdlib.h>
#import <Foundation/Foundation.h>

static char *PGPClientGoCopyCString(NSString *value) {
	if (value == nil) {
		return NULL;
	}
	const char *text = [value UTF8String];
	if (text == NULL) {
		return NULL;
	}
	return strdup(text);
}

static char *PGPClientGoDrainFinderSyncErrors(const char *suiteNameCString, const char *keyCString, char **errorOut) {
	@autoreleasepool {
		if (errorOut != NULL) {
			*errorOut = NULL;
		}
		NSString *suiteName = [NSString stringWithUTF8String:suiteNameCString];
		NSString *key = [NSString stringWithUTF8String:keyCString];
		if (suiteName == nil || key == nil) {
			if (errorOut != NULL) {
				*errorOut = strdup("invalid Finder Sync defaults key");
			}
			return NULL;
		}

		NSUserDefaults *defaults = [[NSUserDefaults alloc] initWithSuiteName:suiteName];
		if (defaults == nil) {
			if (errorOut != NULL) {
				*errorOut = strdup("could not open Finder Sync defaults");
			}
			return NULL;
		}

		[defaults synchronize];
		NSArray *entries = [defaults arrayForKey:key];
		if (entries == nil || [entries count] == 0) {
			[defaults removeObjectForKey:key];
			[defaults synchronize];
			return strdup("[]");
		}

		if (![NSJSONSerialization isValidJSONObject:entries]) {
			if (errorOut != NULL) {
				*errorOut = strdup("invalid Finder Sync error queue");
			}
			return NULL;
		}

		NSError *error = nil;
		NSData *data = [NSJSONSerialization dataWithJSONObject:entries options:0 error:&error];
		if (data == nil) {
			if (errorOut != NULL) {
				*errorOut = PGPClientGoCopyCString([error localizedDescription]);
			}
			return NULL;
		}

		NSString *json = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
		if (json == nil) {
			if (errorOut != NULL) {
				*errorOut = strdup("could not serialize Finder Sync errors");
			}
			return NULL;
		}

		[defaults removeObjectForKey:key];
		[defaults synchronize];
		return PGPClientGoCopyCString(json);
	}
}
*/
import "C"

import (
	"encoding/json"
	"errors"
	"unsafe"
)

func platformDrainPendingFinderSyncErrors() ([]finderSyncErrorEntry, error) {
	suiteName := C.CString(finderSyncAppGroupIdentifier)
	defer C.free(unsafe.Pointer(suiteName))
	key := C.CString(finderSyncErrorsKey)
	defer C.free(unsafe.Pointer(key))

	var cError *C.char
	cJSON := C.PGPClientGoDrainFinderSyncErrors(suiteName, key, &cError)
	if cError != nil {
		defer C.free(unsafe.Pointer(cError))
		return nil, errors.New(C.GoString(cError))
	}
	if cJSON == nil {
		return nil, nil
	}
	defer C.free(unsafe.Pointer(cJSON))

	var entries []finderSyncErrorEntry
	if err := json.Unmarshal([]byte(C.GoString(cJSON)), &entries); err != nil {
		return nil, err
	}
	return entries, nil
}
