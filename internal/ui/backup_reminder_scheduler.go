package ui

type backupReminderScheduler interface {
	Update(backupReminderSchedule) error
}
