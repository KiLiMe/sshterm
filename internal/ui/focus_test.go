package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
)

// focusState is a window with one session in front and one dock panel out, so
// that both the chrome and the dock have something to hide.
func focusState() *State {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(drawnSession("one"))
	st.DockLeft = panes(ViewHosts)
	st.FocusMode = false
	return st
}

// TestFocusModeHidesEverythingButThePage: with the mode on there are no menu
// labels, no dock and no status bar, and the strip that is left leads back.
func TestFocusModeHidesEverythingButThePage(t *testing.T) {
	english(t)
	st := focusState()
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	for _, want := range []string{"Session", "Focus mode"} {
		if !tt.HasText(i18n.T(want)) {
			t.Fatalf("the window without focus mode does not show %q: %v", want, tt.Texts())
		}
	}

	st.FocusMode = true
	tt.Frame()
	for _, gone := range []string{"Session", "Saved connections"} {
		if tt.HasText(i18n.T(gone)) {
			t.Errorf("focus mode still draws %q", gone)
		}
	}
	if !tt.HasText(i18n.T("Exit focus mode")) {
		t.Fatalf("focus mode has no way out: %v", tt.Texts())
	}
	if err := tt.Click(i18n.T("Exit focus mode")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.FocusMode {
		t.Fatal("the exit button left the mode on")
	}
	if !tt.HasText(i18n.T("Session")) {
		t.Fatalf("the menus did not come back: %v", tt.Texts())
	}
}

// TestTheFocusStripWorksWithoutASession: the mode is the window's, not a
// session's, so an empty window can be focused and left again.
func TestTheFocusStripWorksWithoutASession(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, FocusMode: true}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 700, 420)
	if !tt.HasText(i18n.T("Exit focus mode")) {
		t.Fatalf("the empty window has no way out of focus mode: %v", tt.Texts())
	}
}
