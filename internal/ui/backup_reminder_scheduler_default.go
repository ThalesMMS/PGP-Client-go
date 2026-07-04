//go:build !darwin || !cgo

package ui

type noopBackupReminderScheduler struct{}

func newBackupReminderScheduler() backupReminderScheduler {
	return noopBackupReminderScheduler{}
}

func (noopBackupReminderScheduler) Update(backupReminderSchedule) error {
	return nil
}
