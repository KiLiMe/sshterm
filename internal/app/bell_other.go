//go:build !windows

package app

// ringBell has no sound to play here: the bell is a Windows one, and the file
// exists only so the package compiles where the window does not.
func ringBell() {}
