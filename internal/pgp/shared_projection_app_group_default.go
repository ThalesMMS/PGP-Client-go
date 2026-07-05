//go:build !darwin || !cgo

package pgp

func platformSharedAppGroupContainerPath(_ string) string {
	return ""
}
