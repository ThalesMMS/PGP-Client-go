//go:build !darwin || !cgo || ci

package ui

func platformDrainPendingFinderSyncErrors() ([]finderSyncErrorEntry, error) {
	return nil, nil
}
