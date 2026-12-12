package ui

import (
	"slices"
	"strings"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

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
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c, st.PanelView, st.PanelDock) }, 400, 600)
	tt.Frame()
	rows := map[string]int{}
	for _, s := range tt.Texts() {
		rows[s]++
	}
	if rows["console"] != 1 || rows["web01"] != 1 {
		t.Fatalf("rows came out as %v", rows)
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
	return myui.NewTester(func(c *myui.Context) { st.panel(c, st.PanelView, st.PanelDock) }, 400, 600)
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
		DockLeft: panes(ViewFiles), DockRight: panes(ViewSessions),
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

// TestAViewShowsOnOneSideAtATime: a view shows once, so opening it on the
// other side takes it out of the side it was in.
func TestAViewShowsOnOneSideAtATime(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	for _, side := range []string{"left", "right", "left"} {
		st.opensView(ViewHistory)
		if !st.Shown(ViewHistory) {
			t.Fatalf("history is not stacked on the %s", side)
		}
		st.ShowPanel(side, ViewHistory)
		if got := st.DockOf(ViewHistory); got != side {
			t.Fatalf("side of history is %q, want %q", got, side)
		}
		if n := len(st.DockLeft) + len(st.DockRight); n != 1 {
			t.Errorf("history shows in %d docks, want one", n)
		}
	}
}

// TestOpeningAPanelAddsATab: a view opened later becomes one more tab of the
// side's pane, in front of the ones that were there before it (ADR-28).
func TestOpeningAPanelAddsATab(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.opensView(ViewHistory)
	st.opensView(ViewHosts)
	if len(st.DockLeft) != 1 {
		t.Fatalf("DockLeft = %v, want one pane holding both views", st.DockLeft)
	}
	p := st.DockLeft[0]
	if len(p.Views) != 2 || p.Views[0] != ViewHistory || p.Views[1] != ViewHosts || p.Active != 1 {
		t.Fatalf("the pane holds %v in front %d, want the hosts in front of the history", p.Views, p.Active)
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
		DockLeft: panes(ViewFiles, ViewSessions),
		Hosts:    []store.Host{{Name: "web01", Host: "10.0.0.1"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	if !tt.HasText(strings.ToUpper(i18n.T("Files"))) || !tt.HasText(strings.ToUpper(i18n.T("Sessions"))) {
		t.Errorf("both views of the dock should be on show, texts were %q", tt.Texts())
	}
	left := st.Docks()["left"]
	if len(left) != 2 || len(left[0]) != 1 || left[0][0] != "files" || left[1][0] != "sessions" {
		t.Errorf("the dock stacks %v, want files over sessions", left)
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

func TestNarrowWindowReservesWorkspaceWidthAndRestoresDocks(t *testing.T) {
	st := &State{
		WindowW:  520,
		DockLeft: panes(ViewHosts), DockRight: panes(ViewFiles),
		DockLWidth: 240, DockRWidth: 320,
	}
	left, right := st.sideDockWidths()
	if left <= 0 || right <= 0 || left >= dockLeftMin || right >= dockRightMin {
		t.Fatalf("unexpected narrow dock widths: left=%v right=%v", left, right)
	}
	if room := st.dockRoom("bottom"); room < workspaceMinWidth-0.1 {
		t.Fatalf("narrow window leaves only %v DIP for the workspace", room)
	}
	st.WindowW = 1000
	left, right = st.sideDockWidths()
	if left != 240 || right != 320 {
		t.Fatalf("widening did not restore dock widths: left=%v right=%v", left, right)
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

// TestThePanelHeadClosesItself: the head ends with the gear and the ✕, the two
// WindTerm has there (ADR-22). The ✕ takes the view out of its dock; the gear
// is the menu that used to be the "…".
func TestThePanelHeadClosesItself(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	st := &State{
		Act: &idle{}, Tabs: session.New(), WindowW: 900, WindowH: 600,
		MenuOpen: -1, MenuSub: -1,
		DockLeft: panes(ViewHosts),
		Hosts:    []store.Host{{Name: "web01", Host: "10.0.0.1"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	if _, ok := tt.Find(i18n.T("Panel options")); !ok {
		t.Fatalf("no gear in the head, texts were %q", tt.Texts())
	}
	x := `Hide "` + i18n.T("Saved connections") + `"`
	if err := tt.Click(x); err != nil {
		t.Fatalf("the ✕ is not where the head draws it: %v", err)
	}
	tt.Frame()
	if st.Shown(ViewHosts) {
		t.Error("the ✕ left the saved connections in the dock")
	}
}

// TestTheHeadSaysNoNumber: the head is the name, the gear and the ✕ — how many
// things a view holds is the footer's line (panelStat), because a bare count
// over the rows reads as a mystery (user said so of "会话 1" and "文件 48").
func TestTheHeadSaysNoNumber(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	st := &State{
		Act: &idle{}, Tabs: session.New(), WindowW: 900, WindowH: 600,
		MenuOpen: -1, MenuSub: -1,
		DockLeft: panes(ViewHosts),
		Hosts: []store.Host{
			{Name: "web01", Host: "10.0.0.1"},
			{Name: "web02", Host: "10.0.0.2"},
			{Name: "web03", Host: "10.0.0.3"},
		},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	if _, ok := tt.Find(strings.ToUpper(i18n.T("Saved connections"))); !ok {
		t.Fatalf("no heading over the rows, texts were %q", tt.Texts())
	}
	if _, ok := tt.Find("3"); ok {
		t.Errorf("the head counts its rows, texts were %q", tt.Texts())
	}
}

// TestSwitchingAPanelKeepsItsSlot: the gear's list turns a panel into another
// view where it stands, instead of stacking a second one. A view shows once, so
// one that already sits in another slot trades places, and the rooms travel
// with the slots.
func TestSwitchingATabKeepsThePane(t *testing.T) {
	left, right := dockKey("left", 0), dockKey("right", 0)
	st := &State{
		Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1,
		DockLeft:    panes(ViewHosts, ViewFiles),
		DockRight:   panes(ViewSessions),
		DockWeights: map[string]float32{left: 3, right: 1},
	}
	st.switchPanel(ViewHosts, ViewHistory)
	if got := st.Docks()["left"]; len(got) != 2 || got[0][0] != "history" || got[1][0] != "files" {
		t.Errorf("the left dock shows %v, want history over files — a switch keeps the pane", got)
	}
	if w := st.DockWeights[left]; w != 3 {
		t.Errorf("the pane asks for %v, want the 3 it had: the room belongs to the pane", w)
	}

	st.switchPanel(ViewHistory, ViewSessions)
	if got := st.Docks()["left"]; got[0][0] != "sessions" {
		t.Errorf("the left dock shows %v, want the sessions where the history was", got)
	}
	if got := st.Docks()["right"]; got[0][0] != "history" {
		t.Errorf("the right dock shows %v, want the history there: the two trade places", got)
	}
	if st.DockWeights[left] != 3 || st.DockWeights[right] != 1 {
		t.Errorf("the weights are %v, want each pane as tall as it was", st.DockWeights)
	}
}

// TestTheGearSwitchesThePanel: the gear's list holds every panel, the one on
// show ticked, so choosing a view that is stacked right under it trades the
// two places instead of stacking a third. The old list held only the hidden
// ones, which is what made a panel's function fixed for its life.
func TestTheGearSwitchesThePanel(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	st := &State{
		Act: &idle{}, Tabs: session.New(), WindowW: 900, WindowH: 600,
		MenuOpen: -1, MenuSub: -1,
		DockLeft: []pane{{Views: []int{ViewHosts, ViewFiles}}},
		Hosts:    []store.Host{{Name: "web01", Host: "10.0.0.1"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	if err := tt.Click(i18n.T("Panel options")); err != nil {
		t.Fatalf("the gear is not where the head draws it: %v", err)
	}
	tt.Frame()
	want := []string{i18n.T("Split the pane"), "-", i18n.T("Switch panel"), i18n.T("Move to")}
	if items := tt.Menu(); !slices.Equal(items, want) {
		t.Fatalf("the gear menu is %q, want %q", items, want)
	}
	if err := tt.ChooseMenuItem(i18n.T("Switch panel"), i18n.T("Files")); err != nil {
		t.Fatalf("the files are not in the switch list: %v", err)
	}
	tt.Frame()
	if got := st.Docks()["left"]; len(got) != 1 || got[0][0] != "files" || got[0][1] != "hosts" {
		t.Errorf("the pane shows %v, want files in front of the hosts: the two tabs trade places", got)
	}

	if err := tt.Click(i18n.T("Panel options")); err != nil {
		t.Fatalf("the gear of the pane: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(i18n.T("Switch panel"), i18n.T("History")); err != nil {
		t.Fatalf("the history is not in the switch list: %v", err)
	}
	tt.Frame()
	if got := st.Docks()["left"]; len(got) != 1 || got[0][0] != "history" || got[0][1] != "hosts" {
		t.Errorf("the pane shows %v, want history in front of the hosts", got)
	}
}

func TestHostProtoTag(t *testing.T) {
	cases := []struct {
		proto string
		want  string
	}{
		{"", "SSH"},
		{"ssh", "SSH"},
		{"shell", "Shell"},
		{"serial", "Serial"},
		{"telnet", "Telnet"},
		{"tcp", "TCP"},
		{"sftp", "SFTP"},
	}
	for _, tc := range cases {
		if got := hostProtoTag(host{Protocol: tc.proto}); got != tc.want {
			t.Errorf("hostProtoTag(%q) = %q, want %q", tc.proto, got, tc.want)
		}
	}
}

type launchpadAct struct {
	idle
	connected string
}

func (a *launchpadAct) ConnectNew(h store.Host, _ string) {
	a.connected = h.ID()
}

// TestTheStartPageListsNoHosts: the six chips were a second, shorter place to
// look for the hosts the panel already lists — and a second way to open one.
// The start page keeps the two big buttons and the palette's key.
func TestTheStartPageListsNoHosts(t *testing.T) {
	act := &launchpadAct{}
	st := &State{
		Act:  act,
		Tabs: session.New(),
		Hosts: []store.Host{
			{Name: "prod-web", Host: "10.0.0.1", User: "root", Port: 22},
		},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.emptyPane(c) }, 800, 600)
	tt.Frame()
	if tt.HasText("prod-web") || tt.HasText(T("Saved hosts")) {
		t.Fatalf("the start page still lists hosts: %q", tt.Texts())
	}
	if act.connected != "" {
		t.Fatalf("the start page opened %q", act.connected)
	}
	if !tt.HasText(T("Quick start")) || !tt.HasText(T("New connection…")) {
		t.Fatalf("the quick start's buttons went with the chips: %q", tt.Texts())
	}
}

// TestTheStartPageHasNoImportOfItsOwn: the start page's button imported the
// names and said nothing about which ones came in, so the import lives in the
// Tools menu now (ADR-74).
func TestTheStartPageHasNoImportOfItsOwn(t *testing.T) {
	st := &State{Act: &launchpadAct{}, Tabs: session.New()}
	tt := myui.NewTester(func(c *myui.Context) { st.emptyPane(c) }, 800, 600)
	if tt.HasText(T("Import SSH config…")) || tt.HasText(T("Import from ~/.ssh/config")) {
		t.Fatalf("the start page still offers an import: %q", tt.Texts())
	}
}

// panel renders a single view without setting up a dock.
func (st *State) panel(c *myui.Context, view int, side string) {
	myui.Column(c).Key("panel-" + side + "-" + ViewName(view)).FillHeight().MinHeight(48).
		Background(c.Theme().Surface).Children(func() {
		st.paneHeader(c, side, pane{Views: []int{view}}, -1)
		st.paneContent(c, view)
	})
}
