//go:build windows

package main

import "syscall"

// systemLang is the language of the interface the user reads, Chinese for
// a Chinese Windows, English for the rest.
func systemLang() string {
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	// A LANGID's low 10 bits are the primary language: 0x04 is Chinese.
	if uint32(r)&0x3ff == 0x04 {
		return "zh"
	}
	return "en"
}
