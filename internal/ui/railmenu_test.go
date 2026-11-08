package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"

	myui "github.com/egoist/mygo/ui"
)

// railOf draws the rail alone, 116 wide enough for the names too.
func railOf(st *State) *myui.Tester {
	return myui.NewTester(func(c *myui.Context) { st.rail(c) }, 140, 560)
}

// TestTheRailButtonMovesThePanel: a secondary click on a rail button offers
// where its panel goes, and picking one moves it there.
func TestTheRailButtonMovesThePanel(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts, MenuOpen: -1}
	tt := railOf(st)
	tt.RightClick(i18n.T("Saved connections"))
	items := tt.Menu()
	for _, want := range []string{i18n.T("Move to"), i18n.T("Icon position"), `Hide "Saved connections"`, i18n.T("Show tool names")} {
		found := false
		for _, it := range items {
			if it == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("the rail menu has no %q: %q", want, items)
		}
	}
}

// TestHidingARailButtonTakesThePanelWithIt: Hide turns the button off and
// closes the panel that was showing it.
func TestHidingARailButtonTakesThePanelWithIt(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewFiles, MenuOpen: -1}
	tt := railOf(st)
	tt.RightClick(i18n.T("Files"))
	if err := tt.ChooseMenuItem(`Hide "Files"`); err != nil {
		t.Fatalf("the menu has no Hide: %v", err)
	}
	if !st.RailOff[ViewFiles] {
		t.Fatal("the button stayed on")
	}
	if st.PanelOpen {
		t.Fatal("the panel stayed open")
	}
}

// TestShowingTheNamesWidensTheRail: the names entry flips the flag the strip
// reads, and the flag is kept with the chrome.
func TestShowingTheNamesWidensTheRail(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts, MenuOpen: -1}
	tt := railOf(st)
	tt.RightClick(i18n.T("Sessions"))
	if err := tt.ChooseMenuItem(i18n.T("Show tool names")); err != nil {
		t.Fatalf("the menu has no Show tool names: %v", err)
	}
	if !st.RailLabels {
		t.Fatal("the rail kept its names off")
	}
	if !act.remembered {
		t.Fatal("the chrome was not kept")
	}
	// A side takes the panel with it; the top and the bottom do not.
	st.PanelDock = "left"
	tt.RightClick(i18n.T("Saved connections"))
	if err := tt.ChooseMenuItem(i18n.T("Icon position"), i18n.T("Right")); err != nil {
		t.Fatalf("the menu has no Right: %v", err)
	}
	if st.RailDockName() != "right" || st.PanelDock != "right" {
		t.Fatalf("the strip is %q and the panel %q", st.RailDockName(), st.PanelDock)
	}
}

// TestTheIconsMoveToAnyEdge: the strip can sit on any of the four edges, and
// the choice is kept with the chrome.
func TestTheIconsMoveToAnyEdge(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts, MenuOpen: -1}
	if st.RailDockName() != "left" {
		t.Fatalf("the strip starts at %q", st.RailDockName())
	}
	tt := railOf(st)
	tt.RightClick(i18n.T("Saved connections"))
	if err := tt.ChooseMenuItem(i18n.T("Icon position"), i18n.T("Bottom")); err != nil {
		t.Fatalf("the menu has no Icon position: %v", err)
	}
	if st.RailDockName() != "bottom" {
		t.Fatalf("the strip sits at %q", st.RailDockName())
	}
	if !act.remembered {
		t.Fatal("the chrome was not kept")
	}
}
