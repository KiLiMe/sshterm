//go:build windows

package app

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// The title bar's attributes. The colors came in with Windows 11; the dark
// frame with Windows 10 2004. On the older builds these calls fail and the
// frame keeps whatever the desktop gives it, which is why none is checked.
const (
	dwmwaDarkMode     = 20
	dwmwaBorderColor  = 34
	dwmwaCaptionColor = 35
	dwmwaTextColor    = 36
)

var (
	dwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	setWindowComposition  = windows.NewLazySystemDLL("user32.dll").NewProc("SetWindowCompositionAttribute")
)

// wcaUseDarkModeColors is the window composition attribute that turns the
// title bar dark. It is not in any header, but it is what decides on Windows
// 10 when the desktop is set to show its accent color on title bars
// (ColorPrevalence): the dark attribute alone loses to the accent there.
const wcaUseDarkModeColors = 19

// compositionAttrib is the window composition call's argument: which
// attribute, and a pointer to its value.
type compositionAttrib struct {
	attrib uint32
	info   unsafe.Pointer
	size   uintptr
}

// tintCaption paints the window's own title bar: whether it is the dark one,
// its face, the text on it, and the line around it.
func tintCaption(hwnd uintptr, c [4]uint32) {
	if hwnd == 0 {
		return
	}
	set := func(attr int32, v uint32) {
		dwmSetWindowAttribute.Call(hwnd, uintptr(attr), uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	}
	set(dwmwaDarkMode, c[3])
	dark := c[3]
	setWindowComposition.Call(hwnd, uintptr(unsafe.Pointer(&compositionAttrib{
		attrib: wcaUseDarkModeColors, info: unsafe.Pointer(&dark), size: unsafe.Sizeof(dark),
	})))
	set(dwmwaCaptionColor, c[0])
	set(dwmwaTextColor, c[1])
	set(dwmwaBorderColor, c[2])
}
