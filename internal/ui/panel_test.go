package ui

import (
	"strings"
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
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c, "left") }, 46, 700)
	tt.Frame()
	// The rail runs from the top: 8 of padding, 26 for a button, 4 between.
	tt.ClickAt(23, 8+26+4+13)
	if !st.PanelOpen || st.PanelView != ViewSessions || st.PanelDock != "left" {
		t.Fatalf("the rail left the panel open=%v view=%d dock=%q", st.PanelOpen, st.PanelView, st.PanelDock)
	}
	// The panel is on the side of the view it shows: the strip and the view
	// are one setting, so opening a view never leaves them apart.
	st.PutRail(ViewFiles, "right")
	st.railOpens(ViewFiles)
	if st.PanelDock != "right" {
		t.Fatalf("the panel is at %q with Files on the right", st.PanelDock)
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
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c, "left") }, 46, 700)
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
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c, st.PanelView, st.PanelDock, false) }, 400, 600)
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
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c, "left") }, 46, 700)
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
	tt := myui.NewTester(func(c *myui.Context) { st.rail(c, "left") }, 46, 700)
	tt.Frame()
	// Three view buttons, then the slot the new connection used to fill.
	tt.ClickAt(20, 8+3*(36+2)+18)
	if act.opened != "shell" {
		t.Fatalf("the fourth slot opened %q, want the local shell", act.opened)
	}
}

// TestEveryRowBringsTheSameMenu: the panel's rows all show one menu, the
// same items in the same order; what a row cannot do is grayed out, not
// dropped, so the menu does not change shape from row to row.
func TestEveryRowBringsTheSameMenu(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	// mygo lists a submenu's line as its name and then "-".
	want := []string{i18n.T("Open"), i18n.T("New tab"), i18n.T("Edit…"), i18n.T("Move to"), "-", i18n.T("Delete")}

	check := func(name string, st *State) {
		t.Helper()
		tt := NewPanelTesterFor(st)
		if err := tt.RightClick(name); err != nil {
			t.Fatalf("right clicking %q: %v", name, err)
		}
		items := tt.Menu()
		if len(items) != len(want) {
			t.Fatalf("%s's menu is %q, want %q", name, items, want)
		}
		for i := range want {
			if items[i] != want[i] {
				t.Fatalf("%s's menu is %q, want %q (item %d)", name, items, want, i)
			}
		}
	}

	// The local terminals are hosts too (seeded into hosts.json), so they
	// are checked here the way a server row is.
	hosts := []store.Host{
		{Name: "web01", Host: "10.0.0.1", Group: "prod"},
		{Name: "Local shell", Protocol: "shell", Group: "Shell"},
		{Name: "cmd", Protocol: "shell", Command: "cmd.exe", Group: "Shell"},
	}
	base := func(act Actions) *State {
		return &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts,
			PanelDock: "left", SortBy: "name", MenuOpen: -1, MenuSub: -1,
			Hosts: hosts}
	}
	check("Local shell", base(&idle{}))
	check("cmd", base(&idle{}))
	check("web01", base(&indexed{}))

	// The Sessions view has rows of its own, with the same menu.
	withTab := base(&idle{})
	withTab.PanelView = ViewSessions
	withTab.Tabs.Add(&session.Session{Host: store.Host{Name: "web01", Host: "10.0.0.1"}})
	check("web01", withTab)
}

// TestANewTabOnAHostRowDialsItAgain: the host menu's New tab is the double
// click's second login, from the menu.
func TestANewTabOnAHostRowDialsItAgain(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &indexed{}
	st := &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts,
		PanelDock: "left", SortBy: "name", MenuOpen: -1, MenuSub: -1,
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

// TestTheShellGroupBringsTheGroupsMenu: the group of local terminals is a
// group like the saved ones, its line has a group's menu, and it can be
// dissolved -- it is not the window's own any more.
func TestTheShellsGroupBringsTheGroupsMenu(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts,
		PanelDock: "left", SortBy: "name", MenuOpen: -1, MenuSub: -1,
		Hosts: []store.Host{{Name: "Local shell", Protocol: "shell", Group: "Shell"}}}
	tt := NewPanelTesterFor(st)
	if err := tt.RightClick("Shell"); err != nil {
		t.Fatalf("right clicking the shell group: %v", err)
	}
	items := tt.Menu()
	want := []string{i18n.T("New connection here"), "-", i18n.T("Ungroup")}
	if len(items) != len(want) {
		t.Fatalf("the shell group's menu is %q, want %q", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("the shell group's menu is %q, want %q (item %d)", items, want, i)
		}
	}
}

// indexed is an idle that knows the first host it is asked about, so the
// host menu goes past Open.
type indexed struct{ idle }

func (i *indexed) HostIndex(id string) int { return 0 }

// NewPanelTesterFor draws the panel of st in a window of its own.
func NewPanelTesterFor(st *State) *myui.Tester {
	return myui.NewTester(func(c *myui.Context) { st.panel(c, st.PanelView, st.PanelDock, false) }, 400, 600)
}

// TestTheLeftAndTheRightShowAPanelEach: the two sides are separate, so the
// saved connections can stay on the left while the sessions sit on the right.
func TestTheLeftAndTheRightShowAPanelEach(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	st := &State{
		Act: &idle{}, Tabs: session.New(), WindowW: 900, WindowH: 600,
		MenuOpen: -1, MenuSub: -1,
		DockLeft: []int{ViewFiles}, DockRight: []int{ViewSessions},
		Hosts: []store.Host{{Name: "web01", Host: "10.0.0.1"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	if !tt.HasText(strings.ToUpper(i18n.T("Files"))) || !tt.HasText(strings.ToUpper(i18n.T("Sessions"))) {
		t.Errorf("both panels should be on show, texts were %q", tt.Texts())
	}
	if !st.Shown(ViewFiles) || !st.Shown(ViewSessions) {
		t.Errorf("shown: files %v, sessions %v", st.Shown(ViewFiles), st.Shown(ViewSessions))
	}
}

// TestAViewShowsOnOneSideAtATime: a view's button and its dock move
// together, so moving it to the other side takes its stack with it.
func TestAViewShowsOnOneSideAtATime(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	for _, side := range []string{"left", "right"} {
		st.setRailSide(ViewHistory, side)
		if got := st.SideOf(ViewHistory); got != side {
			t.Fatalf("side of history is %q, want %q", got, side)
		}
		st.railOpens(ViewHistory)
		if !st.Shown(ViewHistory) {
			t.Errorf("history is not stacked on the %s", side)
		}
		if n := len(st.DockLeft) + len(st.DockRight); n != 1 {
			t.Errorf("history shows in %d docks, want one", n)
		}
		if !st.railHas(side) {
			t.Errorf("no button on the %s side", side)
		}
	}
}

// TestADockStacksItsViews: a side holds more than one view, top first, and
// they are drawn one above the other.
func TestADockStacksItsViews(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	st := &State{
		Act: &idle{}, Tabs: session.New(), WindowW: 900, WindowH: 600,
		MenuOpen: -1, MenuSub: -1,
		DockLeft: []int{ViewFiles, ViewSessions},
		Hosts:    []store.Host{{Name: "web01", Host: "10.0.0.1"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	if !tt.HasText(strings.ToUpper(i18n.T("Files"))) || !tt.HasText(strings.ToUpper(i18n.T("Sessions"))) {
		t.Errorf("both views of the dock should be on show, texts were %q", tt.Texts())
	}
	if st.Docks()["left"][0] != "files" || st.Docks()["left"][1] != "sessions" {
		t.Errorf("the dock stacks %v, want files over sessions", st.Docks()["left"])
	}
}

// TestASideStartsAtItsOwnWidth: the drag of a dock's edge is kept between
// two frames and is clamped, and the two sides remember their own.
func TestASideStartsAtItsOwnWidth(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	if w := st.dockWidth("left"); w != dockLeftWidth {
		t.Errorf("the left starts at %v, want %v", w, float32(dockLeftWidth))
	}
	if w := st.dockWidth("right"); w != float32(dockRightWidth) {
		t.Errorf("the right starts at %v, want %v", w, float32(dockRightWidth))
	}
	st.DockLWidth = 10
	if w := st.dockWidth("left"); w != float32(dockLeftMin) {
		t.Errorf("a narrow left came out as %v, want %v", w, float32(dockLeftMin))
	}
	st.DockRWidth = 5000
	if w := st.dockWidth("right"); w != float32(dockRightMax) {
		t.Errorf("a wide right came out as %v, want %v", w, float32(dockRightMax))
	}
}

// TestClosingAViewTakesItOffItsEdge: hiding a view leaves the other edges
// alone.
func TestClosingAViewTakesItOffItsEdge(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.ShowPanel("left", ViewFiles)
	st.ShowPanel("right", ViewSessions)
	st.CloseView(ViewSessions)
	if st.Shown(ViewSessions) {
		t.Error("the sessions should be gone")
	}
	if !st.Shown(ViewFiles) {
		t.Error("the files should have stayed")
	}
}
