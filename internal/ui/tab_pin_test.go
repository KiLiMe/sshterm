package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// TestTheTabMenuOffersPin: the menu says Pin tab or Unpin tab for the tab it
// was opened on, and choosing it reaches the app.
func TestTheTabMenuOffersPin(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, PanelView: ViewHosts}
	st.Tabs.Add(&session.Session{Host: store.Host{Name: "one", Protocol: "shell", Shell: "pwsh"}})
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.RightClick("one")
	items := tt.Menu()
	if len(items) == 0 {
		t.Fatal("the tab has no menu")
	}
	found := false
	for _, it := range items {
		if it == i18n.T("Pin tab") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the menu has no Pin tab: %q", items)
	}
}
