//go:build darwin && cgo

package ui

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework Foundation -framework UserNotifications

#include <stdlib.h>
#include <stdint.h>
#import <Foundation/Foundation.h>
#import <UserNotifications/UserNotifications.h>

static NSString *PGPClientGoBackupReminderIdentifier() {
	return @"com.thalesmms.pgpclientgo.backup-reminder";
}

static int PGPClientGoCanUseUserNotifications() {
	NSString *bundleIdentifier = [[NSBundle mainBundle] bundleIdentifier];
	return bundleIdentifier != nil && [bundleIdentifier length] > 0;
}

static void PGPClientGoCancelBackupReminder() {
	UNUserNotificationCenter *center = [UNUserNotificationCenter currentNotificationCenter];
	[center removePendingNotificationRequestsWithIdentifiers:@[PGPClientGoBackupReminderIdentifier()]];
}

static void PGPClientGoScheduleBackupReminder(int64_t fireUnix, const char *titleText, const char *bodyText) {
	UNUserNotificationCenter *center = [UNUserNotificationCenter currentNotificationCenter];
	[center removePendingNotificationRequestsWithIdentifiers:@[PGPClientGoBackupReminderIdentifier()]];

	NSString *title = [NSString stringWithUTF8String:titleText];
	NSString *body = [NSString stringWithUTF8String:bodyText];
	if (title == nil || body == nil) {
		return;
	}

	[center requestAuthorizationWithOptions:(UNAuthorizationOptionAlert | UNAuthorizationOptionSound) completionHandler:^(BOOL granted, NSError *error) {
		if (!granted || error != nil) {
			return;
		}

		UNMutableNotificationContent *content = [[UNMutableNotificationContent alloc] init];
		content.title = title;
		content.body = body;
		content.sound = [UNNotificationSound defaultSound];
		content.categoryIdentifier = @"BACKUP_REMINDER";

		NSDate *date = [NSDate dateWithTimeIntervalSince1970:(NSTimeInterval)fireUnix];
		NSDateComponents *components = [[NSCalendar currentCalendar] components:(NSCalendarUnitYear | NSCalendarUnitMonth | NSCalendarUnitDay | NSCalendarUnitHour | NSCalendarUnitMinute) fromDate:date];
		UNCalendarNotificationTrigger *trigger = [UNCalendarNotificationTrigger triggerWithDateMatchingComponents:components repeats:NO];
		UNNotificationRequest *request = [UNNotificationRequest requestWithIdentifier:PGPClientGoBackupReminderIdentifier() content:content trigger:trigger];
		[center addNotificationRequest:request withCompletionHandler:nil];
	}];
}
*/
import "C"

import "unsafe"

type darwinBackupReminderScheduler struct{}

func newBackupReminderScheduler() backupReminderScheduler {
	return darwinBackupReminderScheduler{}
}

func (darwinBackupReminderScheduler) Update(decision backupReminderSchedule) error {
	if C.PGPClientGoCanUseUserNotifications() == 0 {
		return nil
	}
	if decision.ScheduleAt == nil {
		C.PGPClientGoCancelBackupReminder()
		return nil
	}
	title := C.CString(decision.Title)
	defer C.free(unsafe.Pointer(title))
	body := C.CString(decision.Body)
	defer C.free(unsafe.Pointer(body))
	C.PGPClientGoScheduleBackupReminder(C.int64_t(decision.ScheduleAt.Unix()), title, body)
	return nil
}
