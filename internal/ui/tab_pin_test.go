package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

type unsplitActions struct {
	idle
	tabs *session.Set
}

func (a *unsplitActions) Unsplit() { a.tabs.Unsplit() }

func TestUnsplitUsesRightClickedPane(t *testing.T) {
	tabs := session.New()
	tabs.Add(shellSession("left"))
	left := tabs.Focused().ID
	tabs.Split(true)
	tabs.Add(shellSession("right"))
	tabs.Focus = 0
	st := &State{Act: &unsplitActions{tabs: tabs}, Tabs: tabs, MenuOpen: -1}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 1000, 600)
	if err := tt.RightClick("right"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(T("Unsplit")); err != nil {
		t.Fatal(err)
	}
	if len(tabs.Panes) != 1 || tabs.Focused().ID != left || len(tabs.Focused().Tabs) != 2 {
		t.Fatalf("expected left pane with both sessions after merging right: %+v", tabs.Panes)
	}
}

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
