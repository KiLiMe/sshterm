//go:build !windows

package app

// tintCaption leaves the title bar alone: the systems that are not Windows
// draw theirs with the colors the theme asks for, or draw none at all.
func tintCaption(hwnd uintptr, c [4]uint32) {}
