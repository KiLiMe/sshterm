package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
)

// idle is an Actions that records nothing: the menu only asks it to redraw
// and, for the items these tests choose, to set the language or refresh the
// history.
type idle struct {
	Actions
	lang string
	hist bool
	path string
}

func (i *idle) Invalidate()       {}
func (i *idle) SetLang(l string)  { i.lang = l }
func (i *idle) RefreshHistory()   { i.hist = true }
func (i *idle) OpenPath(p string) { i.path = p }
func (i *idle) Do(fn func())      { fn() }

// band draws a window of the band's menus and notes, for the tests.
func band(act *idle, st *State) *myui.Tester {
	return myui.NewTester(func(c *myui.Context) {
		st.menus(c)
		st.menuPopup(c)
	}, 700, 420)
}

// TestPanelSubmenuHidesThePanel opens the View menu, hovers Panel and
// untickes the view that shows: the panel goes, and so does its rail button,
// which is what the tick means.
func TestPanelSubmenuHidesThePanel(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: true, PanelDock: "right", PanelView: ViewHosts}
	tt := band(st.Act.(*idle), st)
	tt.Frame()
	if err := tt.Click(i18n.T("View")); err != nil {
		t.Fatalf("opening the View menu: %v", err)
	}
	tt.Frame()
	if st.MenuOpen != 1 {
		t.Fatal("the View menu is not open")
	}
	for _, s := range []string{"Split down", "Broadcast input", "Remember passwords"} {
		if tt.HasText(i18n.T(s)) {
			t.Fatalf("the View menu still shows %q", s)
		}
	}
	r, ok := tt.Find(i18n.T("Panel"))
	if !ok {
		t.Fatal("the View menu has no Panel item")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Frame()
	for _, s := range []string{"Saved connections", "Sessions", "Files", "Snippets", "Triggers", "History", "Reset active layout"} {
		if !tt.HasText(i18n.T(s)) {
			t.Fatalf("the submenu does not show %q", s)
		}
	}
	for _, s := range []string{"Left top", "Right bottom", "Left", "Right"} {
		if tt.HasText(i18n.T(s)) {
			t.Fatalf("the submenu still shows the place %q", s)
		}
	}
	if err := tt.Click(i18n.T("Saved connections")); err != nil {
		t.Fatalf("unticking the view: %v", err)
	}
	tt.Frame()
	if st.PanelOpen {
		t.Error("the panel still shows after its view was unticked")
	}
	if !st.PanelOff[ViewHosts] {
		t.Error("the view still has its rail button after it was unticked")
	}
	if st.MenuOpen != -1 {
		t.Error("the menu is still open after an item was chosen")
	}
}

// TestPanelSubmenuBringsItBack ticks a view that was off: the panel comes
// back on it, and beside the rail.
func TestPanelSubmenuBringsItBack(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelDock: "right-bottom", PanelOff: [panelViewCount]bool{ViewSnippets: true}}
	tt := band(st.Act.(*idle), st)
	tt.Frame()
	if err := tt.Click(i18n.T("View")); err != nil {
		t.Fatalf("opening the View menu: %v", err)
	}
	tt.Frame()
	r, ok := tt.Find(i18n.T("Panel"))
	if !ok {
		t.Fatal("the View menu has no Panel item")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Frame()
	if err := tt.Click(i18n.T("Snippets")); err != nil {
		t.Fatalf("ticking the view again: %v", err)
	}
	tt.Frame()
	if st.PanelOff[ViewSnippets] {
		t.Error("the view is still off")
	}
	if !st.PanelOpen || st.PanelView != ViewSnippets {
		t.Errorf("open=%v view=%d, want the snippets view showing", st.PanelOpen, st.PanelView)
	}
	if st.PanelDock != "left" {
		t.Errorf("the panel sits at %q, want left beside the rail", st.PanelDock)
	}
}

// TestMenuItemTakesTheChoice ticks a view that was off: its button comes
// back and the panel shows it, beside the rail.
func TestMenuItemTakesTheChoice(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: true, PanelView: ViewHosts, PanelDock: "right-bottom", PanelOff: [panelViewCount]bool{ViewHistory: true}}
	tt := band(act, st)
	tt.Frame()
	if err := tt.Click(i18n.T("View")); err != nil {
		t.Fatalf("opening the View menu: %v", err)
	}
	tt.Frame()
	r, ok := tt.Find(i18n.T("Panel"))
	if !ok {
		t.Fatal("the View menu has no Panel item")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Frame()
	if err := tt.Click(i18n.T("History")); err != nil {
		t.Fatalf("choosing History: %v", err)
	}
	tt.Frame()
	if st.PanelView != ViewHistory || !st.PanelOpen || !act.hist {
		t.Errorf("view=%d open=%v refresh=%v, want the history view", st.PanelView, st.PanelOpen, act.hist)
	}
	if st.PanelDock != "left" {
		t.Errorf("the panel sits at %q, want left beside the rail", st.PanelDock)
	}
}

// TestPanelResetGoesBackToTheRailSide picks the last item of the submenu:
// every view has its button again, the panel shows, beside the rail.
func TestPanelResetGoesBackToTheRailSide(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	off := [panelViewCount]bool{ViewHosts: true, ViewHistory: true}
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: false, PanelDock: "right-bottom", PanelOff: off}
	tt := band(st.Act.(*idle), st)
	tt.Frame()
	if err := tt.Click(i18n.T("View")); err != nil {
		t.Fatalf("opening the View menu: %v", err)
	}
	tt.Frame()
	r, ok := tt.Find(i18n.T("Panel"))
	if !ok {
		t.Fatal("the View menu has no Panel item")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Frame()
	if err := tt.Click(i18n.T("Reset active layout")); err != nil {
		t.Fatalf("choosing Reset active layout: %v", err)
	}
	tt.Frame()
	if st.PanelOff != [panelViewCount]bool{} {
		t.Errorf("the views are still off: %v", st.PanelOff)
	}
	if !st.PanelOpen || st.PanelDock != "left" || st.PanelView != ViewHosts {
		t.Errorf("open=%v dock=%q view=%d, want the panel on the hosts, left", st.PanelOpen, st.PanelDock, st.PanelView)
	}
}
