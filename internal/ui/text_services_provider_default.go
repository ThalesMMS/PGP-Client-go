//go:build !darwin || !cgo || ci

package ui

func startTextServicesProvider(_ *Desktop) func() {
	return nil
}
