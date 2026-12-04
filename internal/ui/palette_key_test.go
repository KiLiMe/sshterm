package ui

import (
	"testing"

	"sshterm/internal/session"

	"github.com/egoist/mygo/ui"
)

// TestCtrlShiftPOpensThePalette: the shortcut works from the window, where
// the terminal would otherwise take the keys.
func TestCtrlShiftPOpensThePalette(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, SortBy: "name"}
	tt := ui.NewTester(func(c *ui.Context) { st.view(c) }, 900, 600)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyP)
	if !st.PaletteOpen {
		t.Fatal("Ctrl+Shift+P did not open the palette")
	}
}
