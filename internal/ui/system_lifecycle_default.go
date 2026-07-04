//go:build !darwin || !cgo

package ui

type noopSystemLifecycleNotifier struct{}

func newSystemLifecycleNotifier() systemLifecycleNotifier {
	return noopSystemLifecycleNotifier{}
}

func (noopSystemLifecycleNotifier) Start(func(systemLifecycleEvent)) func() {
	return nil
}
