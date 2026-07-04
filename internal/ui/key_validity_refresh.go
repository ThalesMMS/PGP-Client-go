package ui

type keyValidityNotifier interface {
	Start(func()) func()
}

type keyValidityNotifierFunc func(func()) func()

func (f keyValidityNotifierFunc) Start(refresh func()) func() {
	if f == nil {
		return nil
	}
	return f(refresh)
}
