//go:build !windows

package store

import "errors"

// Protect and Unprotect need the Windows crypto API; elsewhere passwords
// are not kept at all.
func Protect(plain string) (string, error) {
	return "", errors.New("saving passwords needs Windows")
}

// Unprotect reverses Protect.
func Unprotect(secret string) (string, error) {
	return "", errors.New("saving passwords needs Windows")
}
