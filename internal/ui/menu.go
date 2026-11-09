package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// fillMenu turns band items into a menu of the platform, as a button's own
// menu: the band draws its menus itself, and this is the same list handed to
// the system for a click away from it.
func (st *State) fillMenu(m *myui.Menu, items []menuItem) {
	for _, it := range items {
		switch {
		case it.sep:
			m.Separator()
		case len(it.sub) > 0:
			m.Submenu(it.label, func(s *myui.Menu) { st.fillMenu(s, it.sub) }).Disabled(it.off)
		default:
			if m.Item(it.label).Checked(it.checked).Radio(it.radio).Disabled(it.off).Chosen() && it.run != nil {
				st.Act.Do(it.run)
			}
		}
	}
}

// menuID names a label of the band, item -1, the panel of its menu, item
// -2, and an item of it, by its place.
type menuID struct {
	menu, item int
}

// menuItem is a row of a band menu: an item, the rule between items, or an
// item that opens a menu of its own beside it.
type menuItem struct {
	label   string
	sep     bool
	checked bool
	radio   bool
	off     bool
	sub     []menuItem
	run     func()
}

// menus draws the band's menus, at its left, in the order of a menu bar.
func (st *State) menus(c *myui.Context) {
	for i, label := range [3]string{T("Session"), T("View"), T("Help")} {
		st.MenuButtons[i] = st.menuLabel(c, i, label)
	}
}

// menuLabel is one label of the band. It opens its menu as it is pressed
// and closes it as it is pressed again, and, while another menu of the
// band shows, it opens its own as the pointer moves onto it.
func (st *State) menuLabel(c *myui.Context, i int, label string) myui.Element {
	t := c.Theme()
	open := st.MenuOpen == i
	b := myui.Row(c).Key(menuID{menu: i, item: -1}).Height(22).Shrink(0).Padding(0, 8).
		Radius(5).AlignItems(myui.Center).Cursor(myui.CursorPointer).Label(label)
	b.Children(func() {
		myui.Text(c, label).FontSize(12).TextColor(t.Text)
	})
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case open || b.Hovered():
		b.Background(t.SurfaceHover)
	}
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
	switch st.MenuOpen {
	case 0:
		return "Session"
	case 1:
		return "View"
	case 2:
		return "Help"
	}
	return ""
}

// menuItems is the menu at i, as it shows this frame.
func (st *State) menuItems(i int) []menuItem {
	switch i {
	case 0:
		// The session menu is about the window as a whole: the preferences,
		// and quitting. The connections are on the rail, the tabs in their
		// own menu.
		return []menuItem{
			{label: T("Preferences"), sub: []menuItem{
				{label: T("Settings"), run: func() { st.Act.Do(st.Act.OpenSettings) }},
				{label: T("Session settings"), run: func() { st.Act.Do(st.Act.OpenSessionSettings) }},
			}},
			{sep: true},
			{label: T("Quit"), run: func() { st.Act.Quit() }},
		}
	case 1:
		// The view menu is about how the window looks: what the panel lists,
		// where it sits, and the colours of everything. Splitting is in the
		// tab's own menu, the language and the passwords in Settings, the
		// broadcast in the tab's menu too.
		return []menuItem{
			{label: T("Panel"), sub: st.panelMenu()},
			{label: T("Theme"), sub: st.themeMenu()},
			{label: T("Terminal theme"), sub: st.terminalMenu()},
		}
	default:
		return []menuItem{
			{label: T("Command palette…"), run: func() { st.Act.Do(st.openPalette) }},
			{sep: true},
			{label: T("About sshterm"), run: func() { st.Act.Do(st.Act.OpenAbout) }},
		}
	}
}

// panelViews is what the panel can list, in the order the menu shows it.
var panelViews = []struct {
	key   int
	label string
}{
	{ViewHosts, "Saved connections"},
	{ViewSessions, "Sessions"},
	{ViewFiles, "Files"},
	{ViewSnippets, "Snippets"},
	{ViewTriggers, "Triggers"},
	{ViewHistory, "History"},
}

// panelMenu is the panel submenu: one checkbox per rail button, ticked
// while that button is on the rail. Unticking one takes its button away, and
// the panel with it while that view is the one it shows; ticking it again
// brings the button back and shows the view. The last item puts everything
// back the way the window starts.
func (st *State) panelMenu() []menuItem {
	out := make([]menuItem, 0, railButtonCount+4)
	for _, v := range panelViews {
		view := v.key
		out = append(out, menuItem{
			label:   T(v.label),
			checked: !st.RailOff[view],
			run: func() {
				if !st.RailOff[view] {
					st.RailOff[view] = true
					st.railCloses(view)
					st.rememberChrome()
					return
				}
				st.RailOff[view] = false
				st.railOpens(view)
				switch view {
				case ViewFiles:
					st.Act.OpenPath(st.Files.Path)
				case ViewHistory:
					st.Act.RefreshHistory()
				}
				st.rememberChrome()
			},
		})
	}
	// The buttons that open no view: ticking one only turns it on the rail.
	for _, b := range []struct {
		label string
		slot  int
	}{
		{"New connection…", railNewConnection},
		{"Local shell", railLocalShell},
		{"Settings…", railSettings},
	} {
		slot := b.slot
		out = append(out, menuItem{
			label:   T(b.label),
			checked: !st.RailOff[slot],
			run: func() {
				st.RailOff[slot] = !st.RailOff[slot]
				st.rememberChrome()
			},
		})
	}
	out = append(out, menuItem{sep: true})
	out = append(out, menuItem{label: T("Reset active layout"), run: func() {
		st.RailOff = [railButtonCount]bool{}
		st.RailSide = [railButtonCount]string{}
		st.Panels = nil
		st.putPanel("left-top", ViewHosts)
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
