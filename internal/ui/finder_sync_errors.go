package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
)

const (
	finderSyncAppGroupIdentifier = "group.com.thalesmms.pgpclientgo.shared"
	finderSyncErrorsKey          = "com.thalesmms.pgpclientgo.finderSync.errors"
)

type finderSyncErrorEntry struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Message   string  `json:"message"`
	CreatedAt float64 `json:"createdAt,omitempty"`
}

var drainPendingFinderSyncErrors = platformDrainPendingFinderSyncErrors

func (d *Desktop) showPendingFinderSyncErrors() {
	entries, err := drainPendingFinderSyncErrors()
	if err != nil {
		d.setStatus(fmt.Sprintf(d.tr(textStatusFinderSync), err.Error()))
		return
	}
	for _, entry := range entries {
		title := strings.TrimSpace(entry.Title)
		message := strings.TrimSpace(entry.Message)
		if title == "" || message == "" {
			continue
		}
		d.app.SendNotification(&fyne.Notification{
			Title:   title,
			Content: message,
		})
		d.setStatus(fmt.Sprintf(d.tr(textStatusFinderSync), title))
	}
}
