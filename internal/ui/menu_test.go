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
}

func (i *idle) Invalidate()      {}
func (i *idle) SetLang(l string) { i.lang = l }
func (i *idle) RefreshHistory()  { i.hist = true }
func (i *idle) Do(fn func())     { fn() }

// band draws a window of the band's menus and notes, for the tests.
func band(act *idle, st *State) *myui.Tester {
	return myui.NewTester(func(c *myui.Context) {
		st.menus(c)
		st.menuPopup(c)
	}, 700, 420)
}

// TestPanelSubmenuHidesThePanel opens the View menu, hovers Panel, and picks
// the view that is ticked: it shows the views as checkboxes and the ticked
// one takes the panel away, as the rail button does.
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
	for _, s := range []string{"Saved connections", "Sessions", "Files", "Snippets", "Triggers", "History", "Left top", "Right bottom", "Reset active layout"} {
		if !tt.HasText(i18n.T(s)) {
			t.Fatalf("the submenu does not show %q", s)
		}
	}
	if err := tt.Click(i18n.T("Saved connections")); err != nil {
		t.Fatalf("choosing the ticked view: %v", err)
	}
	tt.Frame()
	if st.PanelOpen {
		t.Error("the panel still shows after its view was chosen again")
	}
	if st.MenuOpen != -1 {
		t.Error("the menu is still open after an item was chosen")
	}
}

// TestPanelSubmenuMovesThePanel picks a place from the same submenu.
func TestPanelSubmenuMovesThePanel(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: false, PanelDock: "right"}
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
	if err := tt.Click(i18n.T("Left top")); err != nil {
		t.Fatalf("choosing Left top: %v", err)
	}
	tt.Frame()
	if !st.PanelOpen || st.PanelDock != "left-top" {
		t.Errorf("the panel is open=%v at %q, want open at left-top", st.PanelOpen, st.PanelDock)
	}
}

// TestMenuItemTakesTheChoice opens a view from the submenu: the panel comes
// back beside the rail if it sat elsewhere, and the view refreshes.
func TestMenuItemTakesTheChoice(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelDock: "right-bottom"}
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
// the panel comes back, whole height, on the side the rail is.
func TestPanelResetGoesBackToTheRailSide(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: false, PanelDock: "right-bottom"}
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
	if !st.PanelOpen || st.PanelDock != "left" {
		t.Errorf("the panel is open=%v at %q, want open at left", st.PanelOpen, st.PanelDock)
	}
}
