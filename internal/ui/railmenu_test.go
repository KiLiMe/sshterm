package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"

	myui "github.com/egoist/mygo/ui"
)

// railOf draws the rail alone, 116 wide enough for the names too.
func railOf(st *State) *myui.Tester {
	return myui.NewTester(func(c *myui.Context) { st.rail(c, "left") }, 140, 560)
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
	for _, want := range []string{i18n.T("Move to"), `Hide "Saved connections"`, i18n.T("Show tool names")} {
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
}

// TestTheSideIsOneSettingForTheButtonAndThePanel: moving a view to the right
// takes its button and the panel it opens, and putting it back undoes both.
func TestTheSideIsOneSettingForTheButtonAndThePanel(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts, MenuOpen: -1, PanelDock: "left"}
	if sideOfDock(st.SideOf(ViewHosts)) != "left" {
		t.Fatalf("the view starts on the %q", st.SideOf(ViewHosts))
	}
	tt := railOf(st)
	tt.RightClick(i18n.T("Saved connections"))
	if err := tt.ChooseMenuItem(i18n.T("Move to"), i18n.T("Right top")); err != nil {
		t.Fatalf("the menu has no Move to: %v", err)
	}
	if sideOfDock(st.SideOf(ViewHosts)) != "right" || st.PanelDock != "right-top" || !st.PanelOpen {
		t.Fatalf("view %q, panel %q, open %v", st.SideOf(ViewHosts), st.PanelDock, st.PanelOpen)
	}
	if !act.remembered {
		t.Fatal("the chrome was not kept")
	}

	// Another view keeps its own side: one setting per view, not one for all.
	if sideOfDock(st.SideOf(ViewSessions)) != "left" {
		t.Fatalf("sessions moved too: %q", st.SideOf(ViewSessions))
	}

	// And back: one call moves the button and the panel together.
	st.PutRail(ViewHosts, "left-top")
	if st.SideOf(ViewHosts) != "left-top" || st.PanelDock != "left-top" {
		t.Fatalf("back: view %q, panel %q", st.SideOf(ViewHosts), st.PanelDock)
	}
}
