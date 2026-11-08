package app

import (
	"log"
	"syscall"
)

// procMessageBeep is user32's own: the terminal plugin hands a program's
// bell (BEL, OSC 1337) to Options.OnBell, and this is what answers it
// besides the window's silence.
var procMessageBeep = syscall.NewLazyDLL("user32.dll").NewProc("MessageBeep")

// bellEnabled says whether a program's bell is heard: off only when the
// settings say so, as the sound of a busy build would otherwise carry.
func (a *App) bellEnabled() bool { return a.Settings.Bell != "none" }

// ringBell plays the system's own sound, from the pool of them a Windows
// machine already has.
func ringBell() {
	if r, _, err := procMessageBeep.Call(0xFFFFFFFF); r == 0 {
		log.Printf("bell: %v", err)
	}
}
