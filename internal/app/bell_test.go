package app

import (
	"testing"

	"sshterm/internal/ui"
)

// TestTheBellCanBeTurnedOff: a program's bell is heard unless the settings
// say otherwise, which is what a build that rings for every prompt needs.
func TestTheBellCanBeTurnedOff(t *testing.T) {
	a := &App{State: &ui.State{}}
	if !a.bellEnabled() {
		t.Fatal("the bell is silent by default")
	}
	a.Settings.Bell = "none"
	if a.bellEnabled() {
		t.Fatal("the bell is heard with the setting off")
	}
	a.Settings.Bell = "sound"
	if !a.bellEnabled() {
		t.Fatal("the bell is silent with the setting on")
	}
}
