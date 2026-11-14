//go:build !windows

package store

// SystemDarkMode is whether the system asks for the dark look. Only Windows can
// answer that, through its registry; elsewhere the light look is the answer,
// and the settings still choose the theme.
func SystemDarkMode() bool { return false }
