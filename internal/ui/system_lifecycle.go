package ui

type systemLifecycleEvent struct {
	Status string
}

func (e systemLifecycleEvent) status(fallback string) string {
	if e.Status != "" {
		return e.Status
	}
	return fallback
}

type systemLifecycleNotifier interface {
	Start(func(systemLifecycleEvent)) func()
}

type systemLifecycleNotifierFunc func(func(systemLifecycleEvent)) func()

func (f systemLifecycleNotifierFunc) Start(lock func(systemLifecycleEvent)) func() {
	if f == nil {
		return nil
	}
	return f(lock)
}
