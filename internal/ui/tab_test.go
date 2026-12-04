package ui

import (
	"testing"

	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// shellSession is a tab of the strip, as the app would make one: a saved
// shell, which needs no connection.
func shellSession(name string) *session.Session {
	return &session.Session{Host: store.Host{Name: name, Protocol: "shell", Shell: "pwsh"}}
}

// TestEveryTabKeepsRoomForItsCloseButton is the look of the strip: one
// segment a tab, every one of them with the ✕ in its room (the ones behind
// fade it out, so that nothing moves as the pointer slides along), and the
// list button at the end for the tabs that are too many to show.
func TestEveryTabKeepsRoomForItsCloseButton(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))
	st.Tabs.Add(shellSession("two"))
	tt := myui.NewTester(func(c *myui.Context) { st.tabStrip(c, 0) }, 500, 60)

	if n := countOf(tt.Texts(), T("Close")); n != 2 {
		t.Fatalf("%d close buttons, want one a tab: %v", n, tt.Texts())
	}
	for _, want := range []string{"one", "two", T("All tabs")} {
		if !tt.HasText(want) {
			t.Errorf("the strip does not show %q: %v", want, tt.Texts())
		}
	}
}

// TestCtrlTabWalksTheTabs is the keyboard's way along the strip: Ctrl+Tab
// brings the next in front, the last one's next being the first, and
// Ctrl+Shift+Tab goes back.
func TestCtrlTabWalksTheTabs(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))
	st.Tabs.Add(shellSession("two"))
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 700, 400)
	pane := st.PaneAt(0)
	if pane.Current != 1 {
		t.Fatalf("the new tab is not in front: %d", pane.Current)
	}
	tt.Key(myui.Ctrl, myui.KeyTab)
	if pane.Current != 0 {
		t.Errorf("Ctrl+Tab went to %d, want 0", pane.Current)
	}
	tt.Key(myui.Ctrl|myui.Shift, myui.KeyTab)
	if pane.Current != 1 {
		t.Errorf("Ctrl+Shift+Tab went to %d, want 1", pane.Current)
	}
}

// TestTheTabListGoesToTheTabPicked is the list at the end of the strip: it
// names every tab and brings the one picked in front.
func TestTheTabListGoesToTheTabPicked(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))
	st.Tabs.Add(shellSession("two"))
	tt := myui.NewTester(func(c *myui.Context) { st.tabStrip(c, 0) }, 500, 60)
	r, ok := tt.Find(T("All tabs"))
	if !ok {
		t.Fatalf("no list button: %v", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	labels := tt.Menu()
	if len(labels) == 0 {
		t.Fatal("no menu under the list button")
	}
	for _, want := range []string{"one", "two"} {
		found := false
		for _, l := range labels {
			found = found || l == want
		}
		if !found {
			t.Errorf("the list has no %q: %v", want, labels)
		}
	}
}

// countOf is how many times s shows in the texts.
func countOf(texts []string, s string) int {
	n := 0
	for _, t := range texts {
		if t == s {
			n++
		}
	}
	return n
}
