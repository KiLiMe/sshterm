package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// TestRailOpensThePanelBesideIt: the rail is the left side, so the panel it
// opens shows on the left, under the button that opened it, even when the
// last dock was the right one.
func TestRailOpensThePanelBesideIt(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PanelOpen: true, PanelDock: "right", PanelView: ViewHosts}
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c) }, 46, 700)
	tt.Frame()
	// The rail runs from the top: 8 of padding, 26 for a button, 4 between.
	tt.ClickAt(23, 8+26+4+13)
	if !st.PanelOpen || st.PanelView != ViewSessions || st.PanelDock != "left" {
		t.Fatalf("the rail left the panel open=%v view=%d dock=%q", st.PanelOpen, st.PanelView, st.PanelDock)
	}
	// A half dock the user picked on that side stays where it is.
	st.PanelDock = "left-bottom"
	st.railOpens(ViewFiles)
	if st.PanelDock != "left-bottom" {
		t.Fatalf("a half dock on the left was moved to %q", st.PanelDock)
	}
}

// TestRailDropsAViewThatIsOff: a view unticked in the View menu has no rail
// button left, so the slot below it belongs to the next one.
func TestRailDropsAViewThatIsOff(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), RailOff: [railButtonCount]bool{ViewSessions: true}}
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c) }, 46, 700)
	tt.Frame()
	tt.ClickAt(23, 8+26+4+13)
	if st.PanelView != ViewFiles || !st.PanelOpen {
		t.Fatalf("the second button gave view=%d open=%v, want the files view", st.PanelView, st.PanelOpen)
	}
}

// TestHostRowsAreNotDoubled: a host saved without a group is one row. The
// tree drew it, and the loose list drew it again under "Ungrouped".
func TestHostRowsAreNotDoubled(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{
		Act:       &idle{},
		Tabs:      session.New(),
		PanelOpen: true,
		Hosts: []store.Host{
			{Name: "console", Protocol: "serial", Serial: "COM3"},
			{Name: "web01", Host: "10.0.0.1", Group: "prod>web"},
		},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c) }, 400, 600)
	tt.Frame()
	rows := map[string]int{}
	for _, s := range tt.Texts() {
		rows[s]++
	}
	if rows["console"] != 1 || rows["web01"] != 1 {
		t.Fatalf("rows came out as %v", rows)
	}
}

// opening is an idle Actions that remembers which of the rail's plain
// buttons ran.
type opening struct {
	idle
	opened string
}

func (o *opening) OpenLocal()    { o.opened = "shell" }
func (o *opening) OpenForm()     { o.opened = "form" }
func (o *opening) OpenSettings() { o.opened = "settings" }

// TestRailGoesWhenEveryButtonIsOff: the strip has nothing to show once the
// View menu turned every button off, so it is not drawn at all.
func TestRailGoesWhenEveryButtonIsOff(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &opening{}
	allOff := [railButtonCount]bool{}
	for i := range allOff {
		allOff[i] = true
	}
	st := &State{Act: act, Tabs: session.New(), RailOff: allOff}
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c) }, 46, 700)
	tt.Frame()
	if n := len(tt.Texts()); n != 0 {
		t.Fatalf("the rail still draws %d labels", n)
	}
}

// TestRailDropsAPlainButtonThatIsOff: turning the new connection button off
// in the panel menu leaves its slot to the local shell below it.
func TestRailDropsAPlainButtonThatIsOff(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &opening{}
	st := &State{Act: act, Tabs: session.New(), RailOff: [railButtonCount]bool{railNewConnection: true}}
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c) }, 46, 700)
	tt.Frame()
	// Three view buttons, then the slot the new connection used to fill.
	tt.ClickAt(23, 8+3*(26+4)+13)
	if act.opened != "shell" {
		t.Fatalf("the fourth slot opened %q, want the local shell", act.opened)
	}
}

// TestALocalRowBringsItsOwnMenu: right clicking the local shell's row shows
// that row's menu, not the panel's (New session) — the latter is for the
// space below the rows.
func TestALocalRowBringsItsOwnMenu(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts,
		PanelDock: "left", LocalShell: "pwsh", SortBy: "name", MenuOpen: -1, MenuSub: -1}
	tt := NewPanelTesterFor(st)
	if err := tt.RightClick(i18n.T("Local shell")); err != nil {
		t.Fatalf("right clicking the local shell: %v", err)
	}
	items := tt.Menu()
	want := []string{i18n.T("Open"), i18n.T("New tab"), i18n.T("Edit…")}
	if len(items) != len(want) {
		t.Fatalf("the local shell's menu is %q, want %q", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("the local shell's menu is %q, want %q (item %d)", items, want, i)
		}
	}
}

// TestAHostInAGroupBringsItsOwnMenu: a saved host keeps Open, Edit, Move to
// and Delete whether it sits in a group or not.
func TestAHostInAGroupBringsItsOwnMenu(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &indexed{}, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts,
		PanelDock: "left", LocalShell: "pwsh", SortBy: "name", MenuOpen: -1, MenuSub: -1,
		Hosts: []store.Host{{Name: "web01", Host: "10.0.0.1", Group: "prod"}}}
	tt := NewPanelTesterFor(st)
	if err := tt.RightClick("web01"); err != nil {
		t.Fatalf("right clicking web01: %v", err)
	}
	items := tt.Menu()
	// mygo lists a submenu's line as its name and then "-".
	want := []string{i18n.T("Open"), i18n.T("New tab"), i18n.T("Edit…"), i18n.T("Move to"), "-", i18n.T("Delete")}
	if len(items) != len(want) {
		t.Fatalf("the host's menu is %q, want %q", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("the host's menu is %q, want %q (item %d)", items, want, i)
		}
	}
}

// TestTheShellsGroupBringsTheGroupsMenu: the group of local shells is a
// group like the saved ones, so its line has a group's menu and not the
// panel's (New session), which belongs to the space below the rows.
func TestTheShellsGroupBringsTheGroupsMenu(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts,
		PanelDock: "left", LocalShell: "pwsh", SortBy: "name", MenuOpen: -1, MenuSub: -1}
	tt := NewPanelTesterFor(st)
	if err := tt.RightClick(i18n.T("Shell sessions")); err != nil {
		t.Fatalf("right clicking the shells group: %v", err)
	}
	items := tt.Menu()
	want := []string{i18n.T("New connection here"), "-", i18n.T("Ungroup")}
	if len(items) != len(want) {
		t.Fatalf("the shells group's menu is %q, want %q", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("the shells group's menu is %q, want %q (item %d)", items, want, i)
		}
	}
}

// TestANewTabOnAHostRowDialsItAgain: the host menu's New tab is the double
// click's second login, from the menu.
func TestANewTabOnAHostRowDialsItAgain(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &indexed{}
	st := &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts,
		PanelDock: "left", LocalShell: "pwsh", SortBy: "name", MenuOpen: -1, MenuSub: -1,
		Hosts: []store.Host{{Name: "web01", Host: "10.0.0.1"}}}
	tt := NewPanelTesterFor(st)
	if err := tt.RightClick("web01"); err != nil {
		t.Fatalf("right clicking web01: %v", err)
	}
	if err := tt.ChooseMenuItem(i18n.T("New tab")); err != nil {
		t.Fatalf("choosing New tab: %v", err)
	}
	if act.connected == "" {
		t.Fatalf("New tab dialled nothing")
	}
}

// TestASessionRowBringsItsOwnMenu: the tabs of the Sessions view have a row
// menu of their own, not the panel's New session.
func TestASessionRowBringsItsOwnMenu(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PanelOpen: true, PanelView: ViewSessions,
		PanelDock: "left", LocalShell: "pwsh", SortBy: "name", MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(&session.Session{Host: store.Host{Name: "web01", Host: "10.0.0.1"}})
	tt := NewPanelTesterFor(st)
	if err := tt.RightClick("web01"); err != nil {
		t.Fatalf("right clicking the session row: %v", err)
	}
	items := tt.Menu()
	want := []string{i18n.T("New tab"), i18n.T("Close tab")}
	if len(items) != len(want) {
		t.Fatalf("the session row's menu is %q, want %q", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("the session row's menu is %q, want %q (item %d)", items, want, i)
		}
	}
}

// indexed is an idle that knows the first host it is asked about, so the
// host menu goes past Open.
type indexed struct{ idle }

func (i *indexed) HostIndex(id string) int { return 0 }

// NewPanelTesterFor draws the panel of st in a window of its own.
func NewPanelTesterFor(st *State) *myui.Tester {
	return myui.NewTester(func(c *myui.Context) { st.panel(c) }, 400, 600)
}
