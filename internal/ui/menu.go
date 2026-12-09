package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// menuID names a label of the band, item -1, the panel of its menu, item
// -2, and an item of it, by its place.
type menuID struct {
	menu, item int
}

// menuItem is a row of a band menu: an item, the rule between items, or an
// item that opens a menu of its own beside it. The hint is the key a menu bar
// shows at the row's right, and it is a key bound in view.go: a row that
// shows a key nobody bound is a lie.
type menuItem struct {
	label   string
	hint    string
	sep     bool
	checked bool
	radio   bool
	off     bool
	sub     []menuItem
	run     func()
}

// menu is one of the band's menus: the name the control interface opens it
// by, and the items it holds as it shows this frame.
type menu struct {
	name  string
	items func(st *State) []menuItem
}

// menus are the band's menus, in the order a menu bar has them: the
// session's own, the two that find things, how the window looks, what the
// window can do besides type, the docks and the panes, and the window
// itself. WindTerm's bar has ten; these seven hold the same commands sshterm
// has, and a menu of its own is a place a command is looked for. A menu's
// name stands beside the items it holds, so neither can be added without the
// other, and the control interface reads the same name the band draws.
var menus = []menu{
	{"Session", (*State).sessionMenu},
	{"Search", (*State).searchMenu},
	{"Go", (*State).goMenu},
	{"View", (*State).viewMenu},
	{"Tools", (*State).toolsMenu},
	{"Window", (*State).windowMenu},
	{"Help", (*State).helpMenu},
}

// menus draws the band's menus, at its left, in the order of a menu bar.
func (st *State) menus(c *myui.Context) {
	if len(st.MenuButtons) != len(menus) {
		st.MenuButtons = make([]myui.Element, len(menus))
	}
	for i := range menus {
		st.MenuButtons[i] = st.menuLabel(c, i, T(menus[i].name))
	}
}

// menuLabel is one label of the band. It opens its menu as it is pressed
// and closes it as it is pressed again, and, while another menu of the
// band shows, it opens its own as the pointer moves onto it.
func (st *State) menuLabel(c *myui.Context, i int, label string) myui.Element {
	t := c.Theme()
	open := st.MenuOpen == i
	b := myui.Row(c).Key(menuID{menu: i, item: -1}).Height(RowItem).Shrink(0).Padding(0, 8).
		Radius(RadiusControl).AlignItems(myui.Center).Cursor(myui.CursorPointer).Label(label)
	// The label of the menu that shows, and the one the pointer is on, stand
	// in the accent colour, as a menu bar's do; a press is a step darker.
	fg := t.Text
	var bg myui.Color
	grounded := true
	switch {
	case b.Pressed():
		bg = t.SurfacePressed
	case open || b.Hovered():
		fg, bg = t.AccentText, t.Accent
	default:
		grounded = false
	}
	if grounded {
		b.Background(bg)
	}
	b.Children(func() {
		myui.Text(c, label).FontSize(12).TextColor(fg)
	})
	switch {
	case b.Clicked():
		st.SetMenu(i)
	case st.MenuOpen >= 0 && st.MenuOpen != i && b.Hovered() && !b.Pressed():
		// The pointer slid along the band onto another menu: that one opens
		// where the last showed. Not while the pointer is down: that press
		// closes the showing menu, and its release is the click that opens
		// this one.
		st.SetMenu(i)
	}
	return b
}

// setMenu opens the menu at i, or closes it where it shows already.
func (st *State) SetMenu(i int) {
	if st.MenuOpen == i {
		st.CloseMenu()
		return
	}
	st.MenuOpen, st.MenuHi, st.MenuSub = i, -1, -1
	st.MenuTakeFocus, st.MenuJustOpened = true, true
	st.Act.Invalidate()
}

// closeMenu closes the menu that shows, if one does.
func (st *State) CloseMenu() {
	if st.MenuOpen < 0 {
		return
	}
	st.MenuOpen, st.MenuHi, st.MenuSub = -1, -1, -1
	st.Act.Invalidate()
}

// menuName is the menu of the band that shows, as the control interface
// names it.
func (st *State) MenuName() string {
	if st.MenuOpen < 0 || st.MenuOpen >= len(menus) {
		return ""
	}
	return menus[st.MenuOpen].name
}

// menuItems is the menu at i, as it shows this frame.
func (st *State) menuItems(i int) []menuItem {
	if i < 0 || i >= len(menus) {
		return nil
	}
	return menus[i].items(st)
}

// sessionMenu is about what the window opens: another connection, a terminal,
// and then the preferences and quitting. The connections themselves are in the
// panel -- importing ~/.ssh/config is there, on the panel's own right-click,
// which is where the hosts land -- and the tabs are in their own menu. Only
// the Ctrl+Shift keys are shown beside the rows: an Alt+letter is a key the
// terminal takes (ESC and the letter), so a menu that bound it would stop the
// shell from reading it.
func (st *State) sessionMenu() []menuItem {
	s := st.Active()
	return []menuItem{
		{label: T("New connection"), run: func() { st.Act.Do(st.Act.OpenForm) }},
		{label: T("Local shell"), run: func() { st.Act.Do(st.Act.OpenLocal) }},
		{label: T("Save session"), off: s == nil, run: func() { st.Act.SaveSessionAs() }},
		{sep: true},
		{label: T("Reconnect"), off: s == nil, run: func() { st.Act.Reconnect() }},
		{label: T("Disconnect"), off: s == nil || s.Conn == nil || s.Dead(), run: func() { st.Act.Disconnect() }},
		{label: T("Close tab"), hint: scCloseTab.label, off: s == nil, run: func() { st.Act.CloseCurrent() }},
		{label: T("Close all tabs"), off: s == nil, run: func() { st.Act.CloseAll() }},
		{sep: true},
		// The terminal cannot hand back what is selected -- mygo gives the
		// whole screen and not the selection (todo.md) -- so the row stays,
		// grey, where a menu bar has it.
		{label: T("Save selection as…"), off: true},
		{sep: true},
		{label: T("Logging"), sub: []menuItem{
			{label: T("Start log"), off: s == nil || s.Conn == nil || s.Log.Writing(), run: func() { st.Act.StartLog() }},
			{label: T("Stop log"), off: s == nil || !s.Log.Writing(), run: func() { st.Act.StopLog() }},
			{sep: true},
			{label: T("Open log folder"), run: func() { st.Act.OpenLogFolder() }},
		}},
		{sep: true},
		{label: T("Preferences"), sub: []menuItem{
			{label: T("Settings"), run: func() { st.Act.Do(st.Act.OpenSettings) }},
			{label: T("Session settings"), run: func() { st.Act.Do(st.Act.OpenSessionSettings) }},
		}},
		{sep: true},
		{label: T("Quit"), hint: scQuit.label, run: func() { st.Act.Quit() }},
	}
}

// searchMenu finds things: inside the files under a folder, and among the
// lines the shell has already run.
func (st *State) searchMenu() []menuItem {
	return []menuItem{
		{label: T("Search in files"), run: func() { st.Act.OpenSearch() }},
		{label: T("History"), run: func() {
			st.showPanel(ViewHistory)
			st.Act.RefreshHistory()
		}},
	}
}

// goMenu moves about without the pointer: along the tabs of the pane in
// front, and to the panels once they are out of sight.
func (st *State) goMenu() []menuItem {
	return []menuItem{
		{label: T("Next tab"), run: func() { st.Act.Do(func() { st.tabBy(1) }) }},
		{label: T("Previous tab"), run: func() { st.Act.Do(func() { st.tabBy(-1) }) }},
		{sep: true},
		{label: panelLabel(ViewHosts), run: func() { st.showPanel(ViewHosts) }},
		{label: panelLabel(ViewFiles), run: func() { st.showPanel(ViewFiles) }},
	}
}

// viewMenu is about how the window looks: what the panel lists, where it sits,
// and the colours of everything. Splitting is in the tab's own menu, the
// language and the passwords in Settings.
func (st *State) viewMenu() []menuItem {
	return []menuItem{
		{label: T("Focus mode"), checked: st.FocusMode, run: func() {
			st.Act.Do(func() { st.FocusMode = !st.FocusMode })
		}},
		{sep: true},
		{label: T("Panel"), sub: st.panelMenu()},
		{label: T("Theme"), sub: st.themeMenu()},
		{label: T("Terminal theme"), sub: st.terminalMenu()},
	}
}

// toolsMenu is what the window can do besides hold a session: the palette that
// finds a command, the tunnels, this machine's shells, an import of
// ~/.ssh/config, and sending a file. It is where the import lives since
// ADR-74: the start page's button and the panel's second context item said
// nothing about what came in.
func (st *State) toolsMenu() []menuItem {
	return []menuItem{
		{label: T("Command palette…"), run: func() { st.Act.Do(st.openPalette) }},
		{label: T("New tunnel"), run: func() { st.Act.NewTunnel() }},
		{label: T("Rediscover shells"), run: func() { st.Act.RediscoverShells() }},
		{label: T("Import SSH config…"), run: func() { st.Act.Do(st.Act.ImportSSH) }},
		{sep: true},
		{label: T("Upload…"), off: st.Active() == nil, run: func() { st.Act.Upload() }},
	}
}

// windowMenu lists the docks and the panes: what the title's panes button
// lists, and the split that button does not.
func (st *State) windowMenu() []menuItem {
	out := make([]menuItem, 0, len(dockToggles)+4)
	for _, d := range dockToggles {
		out = append(out, menuItem{
			label:   T(d.label),
			checked: st.dockShown(d.key),
			radio:   true,
			run:     func() { st.Act.Do(func() { st.toggleDock(d.key) }) },
		})
	}
	return append(out, menuItem{sep: true},
		menuItem{label: T("Split"), run: func() { st.Act.Split(true) }},
		menuItem{label: T("Unsplit"), run: func() { st.Act.Unsplit() }},
	)
}

// helpMenu is the window itself: what it is, and where it comes from.
func (st *State) helpMenu() []menuItem {
	return []menuItem{
		{label: T("About sshterm"), run: func() { st.Act.Do(st.Act.OpenAbout) }},
		{label: T("Project page"), run: func() { st.Act.OpenProjectPage() }},
	}
}

// showPanel puts a view in the dock it belongs to unless it is up already:
// what the items that go to a panel do, without re-reading what the view
// lists.
func (st *State) showPanel(view int) {
	if !st.Shown(view) {
		st.opensView(view)
	}
}

// panelMenu is the panel submenu: one checkbox per view, ticked while the
// view is in a dock. Ticking one stacks it at the bottom of the dock it was
// last in, unticking takes it out of the window. The last item puts the
// panels back the way the window starts.
func (st *State) panelMenu() []menuItem {
	out := make([]menuItem, 0, len(panelLabels)+3)
	for view := range panelLabels {
		out = append(out, menuItem{
			label:   panelLabel(view),
			checked: st.Shown(view),
			run: func() {
				if st.Shown(view) {
					st.closesView(view)
					return
				}
				st.opensView(view)
				st.openedExtra(view)
			},
		})
	}
	out = append(out, menuItem{sep: true})
	out = append(out, menuItem{label: T("Reset active layout"), run: func() {
		st.DockLeft, st.DockRight = nil, nil
		st.DockWeights = nil
		st.putPanel("left", ViewHosts)
		st.rememberChrome()
	}})
	return out
}

// chooseItem runs the item chosen, and closes the menu it was in.
func (st *State) chooseItem(it menuItem) {
	st.CloseMenu()
	if it.run != nil {
		it.run()
	}
}

// moveHi moves the highlight among the items that can be chosen.
func (st *State) moveHi(items []menuItem, step int) {
	n := len(items)
	for i := 1; i <= n; i++ {
		j := ((st.MenuHi+step*i)%n + n) % n
		if !items[j].sep && !items[j].off {
			st.MenuHi = j
			return
		}
	}
}
