package app

import (
	"os"
	"strings"
	"testing"

	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// TestTheDockWeightsAreKept: a divider the pointer dragged is in settings.json
// when the window closes, so the next start lays the dock out the same way,
// and a dock that was never dragged writes nothing about its shares.
func TestTheDockWeightsAreKept(t *testing.T) {
	t.Setenv("AppData", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	a := &App{State: &ui.State{}}
	a.DockWeights = map[string]float32{ui.ViewName(ui.ViewHistory): 2.5}
	a.RememberUI()
	path, err := store.SettingsPath()
	if err != nil {
		t.Fatalf("SettingsPath: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the settings: %v", err)
	}
	if !strings.Contains(string(body), `"history": 2.5`) {
		t.Fatalf("settings.json does not keep the share: %s", body)
	}
	// A weight of one is what a view takes anyway, so it says nothing.
	a.DockWeights = map[string]float32{ui.ViewName(ui.ViewHistory): 1}
	a.RememberUI()
	body, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the settings again: %v", err)
	}
	if strings.Contains(string(body), "dockWeights") {
		t.Fatalf("settings.json keeps a weight that says nothing: %s", body)
	}
}
