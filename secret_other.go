//go:build !windows

package main

import "errors"

// protect and unprotect need the Windows crypto API; elsewhere passwords
// are not kept at all.
func protect(plain string) (string, error) {
	return "", errors.New("saving passwords needs Windows")
}

func unprotect(secret string) (string, error) {
	return "", errors.New("saving passwords needs Windows")
}
