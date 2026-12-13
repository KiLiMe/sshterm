package ui

import (
	"image"
	"io"
	"strings"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// idle is an Actions that records nothing: the menu only asks it to redraw
// and, for the items these tests choose, to set the language or refresh the
// history.
type idle struct {
	Actions
	searched      bool
	tunnelPW      string
	searchedOpen  bool
	remembered    bool
	edited        string
	searchHit     *int
	lang          string
	hist          bool
	path          string
	settings      bool
	settingsSaved bool
	local         bool
	shelled       string
	split         bool
	palette       string
	termPalette   string
	sessionOpened bool
	saved         store.Session
	connected     string
	kinded        int
	ran           int
	removed       int
	sent          string
	down          string
	up            bool
	editing       string
	started       string
	stopped       string
	startedAll    bool
	stoppedAll    bool
	duplicated    bool
	tunnels       bool
	created       bool
	moved         string
	movedBy       int
	renamed       string
	renamedSaved  bool
	folder        string
	reset         bool
	autoHost      string
	autoListen    string
	autoOn        bool
	resizedSide   string
	resizedBy     float32
	probed        bool
	found         int
	added         int
	forgot        bool
	dropped       int
	imported      bool
	closedAll     bool
	closedTab     bool
	quit          bool
	reconnected   *session.Session
	reconnectPW   string
	detached      bool
	savedAs       bool
	logStarted    bool
	stoppedLog    bool
	logFolder     bool
}

func (i *idle) Invalidate()      {}
func (i *idle) DuplicateTunnel() { i.duplicated = true }

func (i *idle) NewTunnel() { i.created = true }

// OpenTunnelForm is how the button on the menu row raises the tunnels now
// that they are a window of their own: the app opens it, the interface only
// asks (ADR-67).
func (i *idle) OpenTunnelForm() { i.tunnels = true }
func (i *idle) MoveTunnel(host, listen string, delta int) {
	i.moved, i.movedBy = listen, delta
}
func (i *idle) SetLang(l string)    { i.lang = l }
func (i *idle) RefreshHistory()     { i.hist = true }
func (i *idle) OpenPath(p string)   { i.path = p }
func (i *idle) OpenSettings()       { i.settings = true }
func (i *idle) SaveSettings()       { i.settingsSaved = true }
func (i *idle) OpenSettingsFolder() { i.folder = "settings" }
func (i *idle) OpenProgramFolder()  { i.folder = "program" }
func (i *idle) ResetSettings()      { i.reset = true }
func (i *idle) RediscoverShells() (int, int) {
	i.probed = true
	return i.found, i.added
}

// ImportSSH is the Tools menu's row: the import raises a window of its own
// (ADR-74), so the menu asks the app and nothing else happens here.
func (i *idle) ImportSSH() { i.imported = true }
func (i *idle) ForgetGoneShells() int {
	i.forgot = true
	return i.dropped
}
func (i *idle) OpenSessionSettings()         { i.sessionOpened = true }
func (i *idle) SaveSession(s store.Session)  { i.saved = s }
func (i *idle) OpenLocal()                   { i.local = true }
func (i *idle) OpenLocalNew()                { i.local = true }
func (i *idle) OpenShellNew(s string)        { i.shelled = s }
func (i *idle) HostIndex(id string) int      { return -1 }
func (i *idle) ConnectNew(h host, pw string) { i.connected = h.ID() }

// CloseAll, CloseCurrent and Quit are the rows of the session menu that close
// what the window holds and the window itself.
func (i *idle) CloseAll()     { i.closedAll = true }
func (i *idle) CloseCurrent() { i.closedTab = true }
func (i *idle) Quit()         { i.quit = true }

// ReconnectWith is the reconnect the password prompt of a dropped session
// answers, in the tab it came from.
func (i *idle) ReconnectWith(s *session.Session, pw string) {
	i.reconnected, i.reconnectPW = s, pw
}
func (i *idle) NewHostOfKind(tab int) { i.kinded = tab }

// Disconnect, SaveSessionAs and the logging rows are 会话 → 断开会话, 保存会话
// and 日志 (ADR-71).
func (i *idle) Disconnect()    { i.detached = true }
func (i *idle) SaveSessionAs() { i.savedAs = true }
func (i *idle) StartLog()      { i.logStarted = true }
func (i *idle) StopLog()       { i.stoppedLog = true }
func (i *idle) OpenLogFolder() { i.logFolder = true }
func (i *idle) SyncTitle()     {}
func (i *idle) RememberUI()    { i.remembered = true }
func (i *idle) ResizeDock(side string, d float32) {
	i.resizedSide, i.resizedBy = side, d
}
func (i *idle) ResetDock(side string)        { i.resizedSide, i.resizedBy = side, 0 }
func (i *idle) TrackSize(s *session.Session) {}
func (i *idle) TerminalPalette(n string)     { i.termPalette = n }
func (i *idle) Split(sideBySide bool) {
	i.split = true
}
func (i *idle) Do(fn func()) {
	fn()
}
func (i *idle) OpenRename(key string)   { i.renamed = key }
func (i *idle) SaveRename()             { i.renamedSaved = true }
func (i *idle) CloseRename()            {}
func (i *idle) RunSnippet(n int)        { i.ran = n }
func (i *idle) DeleteSnippet(n int)     { i.removed = n }
func (i *idle) DeleteTrigger(n int)     { i.removed = n }
func (i *idle) SendHistory(line string) { i.sent = line }
func (i *idle) Download(path string)    { i.down = path }
func (i *idle) Upload()                 { i.up = true }
func (i *idle) OpenSearch()             { i.searchedOpen = true }
func (i *idle) CloseSearch()            { i.searchedOpen = false }
func (i *idle) RunSearch()              { i.searched = true }
func (i *idle) OpenEditor(path string)  { i.edited = path }
func (i *idle) OpenSearchHit(index int) { i.searchHit = &index }
func (i *idle) EditTunnel(host, listen string) {
	i.editing = host + " " + listen
}

// StartTunnel and StopTunnel record the row's glyph, which is the one place a
// tunnel is turned on and off.
func (i *idle) StartTunnel(host, listen string) { i.started = host + " " + listen }

// StartTunnelWith is the tunnel the password card started, and the password
// it took: a tunnel with no link of its own to borrow asks for one (ADR-66).
func (i *idle) StartTunnelWith(host, listen, password string) {
	i.started, i.tunnelPW = host+" "+listen, password
}
func (i *idle) StopTunnel(host, listen string) { i.stopped = host + " " + listen }

// StartAllTunnels and StopAllTunnels record the button under the form, which
// turns every tunnel on and off at once (ADR-83).
func (i *idle) StartAllTunnels() { i.startedAll = true }
func (i *idle) StopAllTunnels()  { i.stoppedAll = true }

// SetTunnelAuto records the chip of a row, which says whether a tunnel opens
// with its host's session.
func (i *idle) SetTunnelAuto(host, listen string, auto bool) {
	i.autoHost, i.autoListen, i.autoOn = host, listen, auto
}

// VaultLocked is what the security card asks to know whether to offer the
// unlock button; these tests never seal anything.
func (i *idle) VaultLocked() bool { return false }

// Palette notes the window theme the menu picked.
func (i *idle) Palette(n string) { i.palette = n }

// band draws a window of the band's menus and notes, for the tests.
func band(act *idle, st *State) *myui.Tester {
	return myui.NewTester(func(c *myui.Context) {
		st.menus(c)
		st.menuPopup(c)
	}, 700, 420)
}

// TestPanelSubmenuHidesThePanel opens the View menu, hovers Panel and
// untickes the view that shows: the panel goes out of the window, which is
// what the tick means.
func TestPanelSubmenuHidesThePanel(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: true, PanelDock: "right", PanelView: ViewHosts, DockRight: panes(ViewHosts)}
	tt := band(st.Act.(*idle), st)
	tt.Frame()
	if err := tt.Click(i18n.T("View")); err != nil {
		t.Fatalf("opening the View menu: %v", err)
	}
	tt.Frame()
	if st.MenuOpen != 3 {
		t.Fatalf("the View menu is not open: %q shows", st.MenuName())
	}
	for _, s := range []string{"Split down", "Remember passwords"} {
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
	if st.Shown(ViewHosts) {
		t.Error("the view is still in a dock after it was unticked")
	}
	if st.MenuOpen != -1 {
		t.Error("the menu is still open after an item was chosen")
	}
}

// TestPanelSubmenuBringsItBack ticks a view that shows nowhere: it is
// stacked at the bottom of the left dock.
func TestPanelSubmenuBringsItBack(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, DockRight: panes(ViewHosts)}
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
		t.Fatalf("ticking the view: %v", err)
	}
	tt.Frame()
	if !st.Shown(ViewSnippets) {
		t.Error("the view is not in a dock after it was ticked")
	}
	if !st.PanelOpen || st.PanelView != ViewSnippets {
		t.Errorf("open=%v view=%d, want the snippets view showing", st.PanelOpen, st.PanelView)
	}
	if st.PanelDock != "left" {
		t.Errorf("the panel sits at %q, want the left dock", st.PanelDock)
	}
}

// TestMenuItemTakesTheChoice ticks a view that shows nowhere: it is stacked
// and what it needs is read again.
func TestMenuItemTakesTheChoice(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: true, PanelView: ViewHosts, PanelDock: "right", DockRight: panes(ViewHosts)}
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
		t.Errorf("the panel sits at %q, want the left dock", st.PanelDock)
	}
}

// TestPanelResetGoesBackToTheStart picks the last item of the submenu: the
// docks are emptied and the hosts go back to the left one.
func TestPanelResetGoesBackToTheStart(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: false, PanelDock: "right",
		DockLeft: panes(ViewFiles, ViewHistory), DockRight: panes(ViewSessions), DockWeights: map[string]float32{"files": 3}}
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
	if len(st.DockRight) != 0 || len(st.DockLeft) != 1 || st.DockLeft[0].view() != ViewHosts {
		t.Errorf("the docks are %v and %v, want the hosts alone on the left", st.DockLeft, st.DockRight)
	}
	if len(st.DockWeights) != 0 {
		t.Errorf("the weights are %v, want none", st.DockWeights)
	}
	if !st.PanelOpen || st.PanelDock != "left" || st.PanelView != ViewHosts {
		t.Errorf("open=%v dock=%q view=%d, want the panel on the hosts, left", st.PanelOpen, st.PanelDock, st.PanelView)
	}
}

// TestTheSessionMenuHoldsThePreferences: the first menu is the session's: it
// opens the settings through Preferences, and it still quits.
func TestTheSessionMenuHoldsThePreferences(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: 0, MenuSub: -1}
	items := st.menuItems(0)
	prefs := findItem(items, i18n.T("Preferences"))
	if prefs == nil {
		t.Fatalf("the session menu is %v", items)
	}
	if len(prefs.sub) != 2 || prefs.sub[0].label != i18n.T("Settings") || prefs.sub[1].label != i18n.T("Session settings") {
		t.Fatalf("the preferences submenu is %v", prefs.sub)
	}
	if quit := findItem(items, i18n.T("Quit")); quit == nil {
		t.Fatalf("the session menu has no Quit: %v", items)
	}
	prefs.sub[0].run()
	if !act.settings {
		t.Fatalf("the settings item did not open the settings")
	}
	prefs.sub[1].run()
	if !act.sessionOpened {
		t.Fatalf("the session settings item did not open the session")
	}
}

// TestPanelMenuTicksTheViewsOnShow: every view of the panel has an item,
// and it is ticked while the view is in a dock.
func TestPanelMenuTicksTheViewsOnShow(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), DockLeft: panes(ViewHosts), DockRight: panes(ViewHistory)}
	for _, it := range st.panelMenu() {
		switch it.label {
		case i18n.T("Saved connections"), i18n.T("Network"):
			if !it.checked {
				t.Errorf("%q is not ticked while it shows", it.label)
			}
		case i18n.T("Sessions"), i18n.T("Files"):
			if it.checked {
				t.Errorf("%q is ticked while it shows nowhere", it.label)
			}
		case i18n.T("Settings…"), i18n.T("New connection…"), i18n.T("Local shell"):
			t.Errorf("%q is in the panel menu", it.label)
		}
	}
}

// findItem is the item of a menu with that label, nil for none.
func findItem(items []menuItem, label string) *menuItem {
	for i := range items {
		if items[i].label == label {
			return &items[i]
		}
	}
	return nil
}

// TestTheBandHasTheMenusAMenuBarHas: seven menus, each with items, named as
// the control interface names them. A label that opens nothing is a label a
// person stops pressing.
func TestTheBandHasTheMenusAMenuBarHas(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	want := []string{"Session", "Search", "Go", "View", "Tools", "Window", "Help"}
	if len(menus) != len(want) {
		t.Fatalf("the band has %d menus: %v", len(menus), menus)
	}
	for i, name := range want {
		if menus[i].name != name {
			t.Errorf("menu %d is %q, want %q", i, menus[i].name, name)
		}
		if items := st.menuItems(i); len(items) == 0 {
			t.Errorf("menu %q has no items", name)
		}
		st.MenuOpen = i
		if got := st.MenuName(); got != name {
			t.Errorf("menu %d calls itself %q, want %q", i, got, name)
		}
	}
}

// TestTheToolsMenuHoldsWhatTheWindowCanDo: the palette, a tunnel, this
// machine's shells, an import of ~/.ssh/config and a file sent — the commands
// that are not a session. The import is here and nowhere else since ADR-74.
func TestTheToolsMenuHoldsWhatTheWindowCanDo(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: 4, MenuSub: -1}
	items := st.menuItems(4)
	for _, want := range []string{"Command palette…", "New tunnel", "Rediscover shells", "Import SSH config…", "Upload…"} {
		if findItem(items, i18n.T(want)) == nil {
			t.Errorf("the tools menu has no %q: %v", want, items)
		}
	}
	if it := findItem(items, i18n.T("Rediscover shells")); it != nil {
		it.run()
		if !act.probed {
			t.Fatal("the rediscover item did not probe this machine")
		}
	}
	if it := findItem(items, i18n.T("Import SSH config…")); it != nil {
		it.run()
		if !act.imported {
			t.Fatal("the import item did not ask the app for an import")
		}
	}
}

// TestTheWindowMenuHoldsTheDocksAndTheSplit: the panes the title's button
// lists, ticked while a dock shows, and the split it does not do.
func TestTheWindowMenuHoldsTheDocksAndTheSplit(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: 5, MenuSub: -1,
		DockLeft: panes(ViewHosts), DockRight: nil, DockBottom: nil}
	items := st.menuItems(5)
	for _, d := range dockToggles {
		it := findItem(items, i18n.T(d.label))
		if it == nil {
			t.Fatalf("the window menu has no %q: %v", d.label, items)
		}
		if !it.radio {
			t.Errorf("%q is not a radio, so two docks could look ticked", d.label)
		}
		if want := st.dockShown(d.key); it.checked != want {
			t.Errorf("%q is ticked=%v, want %v", d.label, it.checked, want)
		}
	}
	for _, want := range []string{"Split", "Unsplit"} {
		if findItem(items, i18n.T(want)) == nil {
			t.Errorf("the window menu has no %q", want)
		}
	}
}

// TestTheGoMenuMovesAlongTheTabs: next and previous bring the tab beside the
// one in front to the front, going round at either end.
func TestTheGoMenuMovesAlongTheTabs(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: 2, MenuSub: -1}
	st.Tabs.Add(drawnSession("one"))
	st.Tabs.Add(drawnSession("two"))
	items := st.menuItems(2)
	next := findItem(items, i18n.T("Next tab"))
	prev := findItem(items, i18n.T("Previous tab"))
	if next == nil || prev == nil {
		t.Fatalf("the go menu is %v", items)
	}
	p := st.PaneAt(st.Tabs.Focus)
	p.Current = 0
	next.run()
	if p.Current != 1 {
		t.Fatalf("next left the tab at %d, want the second", p.Current)
	}
	next.run()
	if p.Current != 0 {
		t.Fatalf("next went round to %d, want the first", p.Current)
	}
	prev.run()
	if p.Current != 1 {
		t.Fatalf("previous went round to %d, want the last", p.Current)
	}
}

// TestTheSearchMenuOpensTheHistory: the items of the search menu put the
// view they find in where it was, and the history reads the session in front
// as it opens.
func TestTheSearchMenuOpensTheHistory(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: 1, MenuSub: -1}
	st.Tabs.Add(drawnSession("one"))
	items := st.menuItems(1)
	it := findItem(items, i18n.T("History"))
	if it == nil {
		t.Fatalf("the search menu is %v", items)
	}
	it.run()
	if !act.hist {
		t.Fatal("the history item did not read the session's history")
	}
	if !st.Shown(ViewHistory) {
		t.Fatal("the history item did not put the view in a dock")
	}
}

// TestTheSessionMenuShowsTheKeysItBinds: a row shows a key only when the key
// is bound (view.go), an Alt+letter row shows nothing since the terminal
// takes that key, and the row about the selection is grey for good.
func TestTheSessionMenuShowsTheKeysItBinds(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: 0, MenuSub: -1}
	items := st.menuItems(0)
	hinted := map[string]string{
		i18n.T("Close tab"): scCloseTab.label,
		i18n.T("Quit"):      scQuit.label,
	}
	for _, it := range items {
		if want, ok := hinted[it.label]; ok && it.hint != want {
			t.Errorf("%q shows %q, want %q", it.label, it.hint, want)
		}
		if !it.sep && it.hint != "" && it.label != i18n.T("Close tab") && it.label != i18n.T("Quit") {
			t.Errorf("%q shows %q, a key no row binds", it.label, it.hint)
		}
		if !it.sep && !it.off && it.run == nil && len(it.sub) == 0 {
			t.Errorf("%q does nothing and is not grey", it.label)
		}
	}
	sel := findItem(items, i18n.T("Save selection as…"))
	if sel == nil || !sel.off || sel.run != nil {
		t.Fatalf("the row about the selection is %+v", sel)
	}
	// With no session in front both closing rows are grey.
	if all := findItem(items, i18n.T("Close all tabs")); all == nil || !all.off {
		t.Fatalf("the row about every tab is %+v", all)
	}
	if quit := findItem(items, i18n.T("Quit")); quit == nil {
		t.Fatalf("the session menu has no Quit: %v", items)
	}
	// With a session in front both closing rows work, and the first closes
	// one tab, the second all of them.
	st.Tabs.Add(shellSession("one"))
	all := findItem(st.menuItems(0), i18n.T("Close all tabs"))
	if all == nil || all.off || all.run == nil {
		t.Fatalf("the row about every tab is %+v", all)
	}
	all.run()
	if !act.closedAll {
		t.Fatalf("the row about every tab did not close them")
	}
	if quit := findItem(st.menuItems(0), i18n.T("Quit")); quit != nil {
		quit.run()
		if !act.quit {
			t.Fatalf("the quit row did not quit")
		}
	}
}

// TestTheKeysTheMenuShowsDoWhatTheRowsDo: the two keys drawn beside the rows
// of the session menu are bound in view, and they take the key before the
// terminal does -- headless, with the window's own view.
func TestTheKeysTheMenuShowsDoWhatTheRowsDo(t *testing.T) {
	english(t)
	act := &idle{}
	tabs := session.New()
	tabs.Add(shellSession("one"))
	st := &State{Act: act, Tabs: tabs, MenuOpen: -1, MenuSub: -1}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Key(scCloseTab.mods, scCloseTab.key)
	if !act.closedTab {
		t.Fatalf("%s did not close the tab in front", scCloseTab.label)
	}
	tt.Key(scQuit.mods, scQuit.key)
	if !act.quit {
		t.Fatalf("%s did not quit", scQuit.label)
	}
}

// TestTheSessionMenuDisconnectsAndSavesAndKeepsLogs: 断开会话 needs a
// connection to close (a local shell has none to, only a program), 保存会话
// needs a session to save, and the logging submenu follows whether the session
// in front is being kept in a file (ADR-71).
func TestTheSessionMenuDisconnectsAndSavesAndKeepsLogs(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: 0, MenuSub: -1}

	items := st.menuItems(0)
	if it := findItem(items, i18n.T("Save session")); it == nil || !it.off {
		t.Fatalf("the row that saves the session is %+v", it)
	}
	if it := findItem(items, i18n.T("Disconnect")); it == nil || !it.off {
		t.Fatalf("the row that disconnects is %+v", it)
	}

	// A local shell has a session to save and no connection to close.
	st.Tabs.Add(shellSession("one"))
	items = st.menuItems(0)
	saved := findItem(items, i18n.T("Save session"))
	if saved == nil || saved.off || saved.run == nil {
		t.Fatalf("the row that saves the session is %+v", saved)
	}
	saved.run()
	if !act.savedAs {
		t.Fatal("the row about saving the session saved nothing")
	}
	if it := findItem(items, i18n.T("Disconnect")); it == nil || !it.off {
		t.Fatalf("a local shell is offered a disconnect: %+v", it)
	}

	// A session with a connection can be disconnected, and the rows about
	// its log go with whether one is being kept.
	remote := shellSession("two")
	remote.Conn = io.NopCloser(strings.NewReader(""))
	st.Tabs.Add(remote)
	items = st.menuItems(0)
	if it := findItem(items, i18n.T("Disconnect")); it == nil || it.off || it.run == nil {
		t.Fatalf("the row that disconnects is %+v", it)
	}
	findItem(items, i18n.T("Disconnect")).run()
	if !act.detached {
		t.Fatal("the row about disconnecting did not disconnect")
	}

	logs := findItem(items, i18n.T("Logging"))
	if logs == nil || len(logs.sub) == 0 {
		t.Fatalf("the menu keeps no logging submenu: %v", items)
	}
	start, stop := findItem(logs.sub, i18n.T("Start log")), findItem(logs.sub, i18n.T("Stop log"))
	if start == nil || start.off || start.run == nil {
		t.Fatalf("the row that starts the log is %+v", start)
	}
	if stop == nil || !stop.off {
		t.Fatalf("a session with no log is offered to stop one: %+v", stop)
	}
	start.run()
	if !act.logStarted {
		t.Fatal("the row about starting the log started nothing")
	}
	folder := findItem(logs.sub, i18n.T("Open log folder"))
	if folder == nil || folder.off || folder.run == nil {
		t.Fatalf("the row that shows the log folder is %+v", folder)
	}
	folder.run()
	if !act.logFolder {
		t.Fatal("the row about the log folder opened nothing")
	}
}

// TestTheRowUnderThePointerTakesTheAccent: the row the pointer is on, and the
// one the keys are on, stand in the accent colour with the writing that goes
// on it; a greyed row keeps the panel's ground and the muted writing, and the
// row whose submenu shows keeps the accent ground with plain writing.
func TestTheRowUnderThePointerTakesTheAccent(t *testing.T) {
	th := defaultLook(true)
	plain := menuItem{label: "Reconnect"}
	off := menuItem{label: "Save selection as…", off: true}
	cases := []struct {
		name                   string
		it                     menuItem
		under, picked, subOpen bool
		bg, fg                 myui.Color
	}{
		{"resting", plain, false, false, false, th.Background, th.Text},
		{"under the pointer", plain, true, false, false, th.Accent, th.AccentText},
		{"on the keys", plain, false, true, false, th.Accent, th.AccentText},
		{"its submenu shows", plain, true, false, true, th.Accent, th.Text},
		{"greyed, pressed", off, true, true, false, th.Background, th.TextMuted},
	}
	for _, c := range cases {
		bg, fg := menuRowColors(th, c.it, c.under, c.picked, c.subOpen)
		if bg != c.bg || fg != c.fg {
			t.Errorf("%s: ground %v writing %v, wanted %v %v", c.name, bg, fg, c.bg, c.fg)
		}
	}
}

// TestOneRowStandsAtATime: the row the pointer is on is the only one that
// stands out, even where the keys were left on another. The Help menu showed
// both of its rows blue: the first was lit by the pointer as the menu opened
// under it, and the frame in which the pointer moved to the second painted
// that one too — one frame, and it stays on screen until the next event.
func TestOneRowStandsAtATime(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	tt := band(st.Act.(*idle), st)
	tt.Frame()
	if err := tt.Click(i18n.T("Help")); err != nil {
		t.Fatalf("opening the Help menu: %v", err)
	}
	tt.Frame()
	first, ok := tt.Find(i18n.T("About sshterm"))
	if !ok {
		t.Fatal("the Help menu has no About item")
	}
	tt.Move(first.X+first.W/2, first.Y+first.H/2)
	tt.Frame()
	tt.Frame()
	if st.MenuHi != 0 {
		t.Fatalf("the pointer on the first row left the keys on %d", st.MenuHi)
	}
	second, ok := tt.Find(i18n.T("Project page"))
	if !ok {
		t.Fatal("the Help menu has no Project page item")
	}
	tt.Move(second.X+second.W/2, second.Y+second.H/2)
	tt.Frame()
	if st.MenuHi != 1 {
		t.Fatalf("the pointer on the second row left the keys on %d", st.MenuHi)
	}
	// And the paint agrees: one row stands out, the other keeps the panel's
	// own ground.
	shot := tt.Image()
	for _, r := range []struct {
		name string
		rect myui.Rect
		on   bool
	}{{"first", first, false}, {"second", second, true}} {
		if got := accentAt(shot, r.rect); got != r.on {
			t.Errorf("the %s row is in the accent colour: %v, wanted %v", r.name, got, r.on)
		}
	}
}

// accentAt answers whether the ground of the row at x20 of rect r is the
// accent colour: the pixel there is what the screenshot of a menu shows.
func accentAt(img *image.RGBA, r myui.Rect) bool {
	c := img.RGBAAt(int(r.X+20), int(r.Y+r.H/2))
	return c.R < 40 && c.G > 90 && c.G < 150 && c.B > 180
}
