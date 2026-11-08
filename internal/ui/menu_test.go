package ui

import (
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
	searchedOpen  bool
	remembered    bool
	edited        string
	lang          string
	hist          bool
	path          string
	settings      bool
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
	renamed       string
	renamedSaved  bool
}

func (i *idle) Invalidate()                  {}
func (i *idle) SetLang(l string)             { i.lang = l }
func (i *idle) RefreshHistory()              { i.hist = true }
func (i *idle) OpenPath(p string)            { i.path = p }
func (i *idle) OpenSettings()                { i.settings = true }
func (i *idle) OpenSessionSettings()         { i.sessionOpened = true }
func (i *idle) SaveSession(s store.Session)  { i.saved = s }
func (i *idle) OpenLocal()                   { i.local = true }
func (i *idle) OpenLocalNew()                { i.local = true }
func (i *idle) OpenShellNew(s string)        { i.shelled = s }
func (i *idle) HostIndex(id string) int      { return -1 }
func (i *idle) ConnectNew(h host, pw string) { i.connected = h.ID() }
func (i *idle) NewHostOfKind(tab int)        { i.kinded = tab }
func (i *idle) SyncTitle(s *session.Session) {}
func (i *idle) RememberUI()                  { i.remembered = true }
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
// untickes the view that shows: the panel goes, and so does its rail button,
// which is what the tick means.
func TestPanelSubmenuHidesThePanel(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: true, PanelDock: "right-top", PanelView: ViewHosts}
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
	if !st.RailOff[ViewHosts] {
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
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelDock: "right-bottom", RailOff: [railButtonCount]bool{ViewSnippets: true}}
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
	if st.RailOff[ViewSnippets] {
		t.Error("the view is still off")
	}
	if !st.PanelOpen || st.PanelView != ViewSnippets {
		t.Errorf("open=%v view=%d, want the snippets view showing", st.PanelOpen, st.PanelView)
	}
	if st.PanelDock != "left-top" {
		t.Errorf("the panel sits at %q, want the left top beside the rail", st.PanelDock)
	}
}

// TestMenuItemTakesTheChoice ticks a view that was off: its button comes
// back and the panel shows it, beside the rail.
func TestMenuItemTakesTheChoice(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: true, PanelView: ViewHosts, PanelDock: "right-bottom", RailOff: [railButtonCount]bool{ViewHistory: true}}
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
	if st.PanelDock != "left-top" {
		t.Errorf("the panel sits at %q, want the left top beside the rail", st.PanelDock)
	}
}

// TestPanelResetGoesBackToTheRailSide picks the last item of the submenu:
// every view has its button again, the panel shows, beside the rail.
func TestPanelResetGoesBackToTheRailSide(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	off := [railButtonCount]bool{ViewHosts: true, ViewHistory: true}
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, PanelOpen: false, PanelDock: "right-bottom", RailOff: off}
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
	if st.RailOff != [railButtonCount]bool{} {
		t.Errorf("the views are still off: %v", st.RailOff)
	}
	if !st.PanelOpen || st.PanelDock != "left-top" || st.PanelView != ViewHosts {
		t.Errorf("open=%v dock=%q view=%d, want the panel on the hosts, left top", st.PanelOpen, st.PanelDock, st.PanelView)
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
	if len(items) != 3 || items[0].label != i18n.T("Preferences") || items[2].label != i18n.T("Quit") {
		t.Fatalf("the session menu is %v", items)
	}
	if len(items[0].sub) != 2 || items[0].sub[0].label != i18n.T("Settings") || items[0].sub[1].label != i18n.T("Session settings") {
		t.Fatalf("the preferences submenu is %v", items[0].sub)
	}
	items[0].sub[0].run()
	if !act.settings {
		t.Fatalf("the settings item did not open the settings")
	}
	items[0].sub[1].run()
	if !act.sessionOpened {
		t.Fatalf("the session settings item did not open the session")
	}
}

// TestPanelMenuTurnsTheRailOnAndOff: the buttons that open no view are in the
// panel menu too, and unticking one takes it off the rail.
func TestPanelMenuTurnsTheRailOnAndOff(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PanelOpen: true, PanelView: ViewHosts, PanelDock: "left-top"}
	if len(st.RailOff) != railButtonCount {
		t.Fatalf("the rail has %d slots, want %d", len(st.RailOff), railButtonCount)
	}
	var newConn, shell, gear *menuItem
	for i := range st.panelMenu() {
		it := st.panelMenu()[i]
		switch it.label {
		case i18n.T("New connection…"):
			newConn = &it
		case i18n.T("Local shell"):
			shell = &it
		case i18n.T("Settings…"):
			gear = &it
		}
	}
	if newConn == nil || shell == nil || gear == nil {
		t.Fatalf("the panel menu misses a plain button: %v", st.panelMenu())
	}
	if newConn.checked != true {
		t.Fatalf("a button of the rail starts off: %v", newConn.checked)
	}
	st.RailOff[railNewConnection] = true
	newConn = nil
	for i := range st.panelMenu() {
		it := st.panelMenu()[i]
		if it.label == i18n.T("New connection…") {
			newConn = &it
		}
	}
	if newConn.checked {
		t.Fatalf("the new connection button is still ticked while it is off the rail")
	}
	newConn.run()
	if st.RailOff[railNewConnection] {
		t.Fatalf("ticking it did not bring the button back")
	}
	gear.run()
	if !st.RailOff[railSettings] || st.PanelOpen != true || st.PanelView != ViewHosts {
		t.Fatalf("turning the settings off touched the panel: %v %v", st.RailOff, st.PanelOpen)
	}
}
