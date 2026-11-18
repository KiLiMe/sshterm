//go:build windows

package store

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// The system's own light or dark mode is one value of one key, read through
// advapi32 rather than another module: the window asks for it every frame a
// palette follows the system, so the answer is kept for a moment.
var (
	procRegGetValueW = syscall.NewLazyDLL("advapi32.dll").NewProc("RegGetValueW")
	darkMu           sync.Mutex
	darkAt           time.Time
	darkValue        bool
)

// SystemDarkMode is whether Windows is set to its dark mode for apps. A
// registry that cannot be read, or a machine that has never chosen, reads as
// light, which is what Windows itself shows then.
func SystemDarkMode() bool {
	darkMu.Lock()
	defer darkMu.Unlock()
	if !darkAt.IsZero() && time.Since(darkAt) < 2*time.Second {
		return darkValue
	}
	darkValue, darkAt = readAppsUseLightTheme(), time.Now()
	return darkValue
}

// readAppsUseLightTheme reads the personalization value: 0 is dark, 1 light.
func readAppsUseLightTheme() bool {
	key, err := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	if err != nil {
		return false
	}
	name, err := syscall.UTF16PtrFromString("AppsUseLightTheme")
	if err != nil {
		return false
	}
	var (
		value uint32
		size  = uint32(unsafe.Sizeof(value))
		kind  uint32
	)
	r, _, _ := procRegGetValueW.Call(
		uintptr(0x80000001), // HKEY_CURRENT_USER
		uintptr(unsafe.Pointer(key)),
		uintptr(unsafe.Pointer(name)),
		uintptr(2), // RRF_RT_REG_DWORD
		uintptr(unsafe.Pointer(&kind)),
		uintptr(unsafe.Pointer(&value)),
		uintptr(unsafe.Pointer(&size)),
	)
	if r != 0 {
		return false
	}
	return value == 0
}
