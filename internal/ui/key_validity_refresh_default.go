//go:build !darwin || !cgo

package ui

type noopKeyValidityNotifier struct{}

func newKeyValidityNotifier() keyValidityNotifier {
	return noopKeyValidityNotifier{}
}

func (noopKeyValidityNotifier) Start(func()) func() {
	return nil
}
