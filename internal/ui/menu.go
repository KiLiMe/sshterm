// menu.go is the menus of the title band: File, View and Help, drawn in
// the window as the rest of the interface is. One opens as its label is
// pressed, and, while one shows, moving the pointer along the band opens
// the next, as a menu bar's menus do.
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

// menuPopup draws the open menu, below its label, as a popover of the band.
func (st *State) menuPopup(c *myui.Context) {
	i := st.MenuOpen
	if i < 0 || i >= len(st.MenuButtons) {
		return
	}
	items := st.menuItems(i)
	panel := st.drawMenu(c, i, items)
	st.menuPressKeys(panel, i, items)
}

// drawMenu lays the open menu under its label, with the submenu of the row
// under the pointer beside it.
func (st *State) drawMenu(c *myui.Context, i int, items []menuItem) myui.Element {
	t := c.Theme()
	panel := myui.Column(c).Key(menuID{menu: i, item: -2}).Focusable().MinWidth(208).
		Padding(4).Radius(8).Background(t.Background).Border(1, t.Border).
		Shadow(0, 6, 20, 0, myui.RGBA(0, 0, 0, 0.18)).
		AttachTo(st.MenuButtons[i], myui.AnchorBottomStart, myui.AnchorTopStart).Margin(4, 0, 0, 0)
	if st.MenuSub >= len(items) || (st.MenuSub >= 0 && len(items[st.MenuSub].sub) == 0) {
		st.MenuSub = -1
	}
	if !st.MenuSubHover && st.MenuHi != st.MenuSub {
		// The pointer left the item, and is not in the menu it opened.
		st.MenuSub = -1
	}
	rows := make([]myui.Element, len(items))
	panel.Children(func() {
		for k, it := range items {
			if it.sep {
				rows[k] = myui.Box(c).Height(1).Margin(t.Space(1), t.Space(2)).Background(t.Border).Shrink(0)
				continue
			}
			rows[k] = st.menuRow(c, k, it)
			if len(it.sub) > 0 && rows[k].Hovered() {
				st.MenuSub = k
			}
		}
	})
	if st.MenuSub >= 0 {
		// Beside the item, as a sibling of the panel and not a child of it:
		// an overlay takes presses only within its own box, and the submenu
		// stands outside the panel's. A press in it is then kept from closing
		// the menu by MenuSubHover, set as it was drawn.
		st.MenuSubHover = st.menuBeside(c, rows[st.MenuSub], items[st.MenuSub].sub)
	}
	if st.MenuTakeFocus {
		// The keys belong to the menu while it shows.
		panel.Focus()
		st.MenuTakeFocus = false
	}
	return panel
}

// menuPressKeys answers the press outside and the keys while a menu shows.
func (st *State) menuPressKeys(panel myui.Element, i int, items []menuItem) {
	switch {
	case st.MenuJustOpened:
		// The press that opened the menu is not a press outside it.
		st.MenuJustOpened = false
	case panel.PressedOutside() && !st.MenuSubHover:
		// Not a press in the submenu, which is beside the panel and so
		// outside it. The pointer was in the submenu as it was drawn last
		// frame: a press there comes after the move that brought it.
		// A press outside closes the menu, unless it lands on another label
		// of the band: that one's menu opens in its place, as a menu bar's
		// does. The overlay takes the press, so the label's own click does
		// not come.
		for j := range st.MenuButtons {
			if j != i && st.MenuButtons[j].Hovered() {
				st.SetMenu(j)
				return
			}
		}
		st.CloseMenu()
	case panel.OverlayShortcut(0, myui.KeyEscape):
		st.CloseMenu()
	case panel.Shortcut(0, myui.KeyDown):
		st.moveHi(items, 1)
	case panel.Shortcut(0, myui.KeyUp):
		st.moveHi(items, -1)
	case panel.Shortcut(0, myui.KeyEnter):
		if k := st.MenuHi; k >= 0 && k < len(items) && !items[k].sep && !items[k].off {
			st.chooseItem(items[k])
		}
	}
}

// menuRow is one item of the open menu.
func (st *State) menuRow(c *myui.Context, k int, it menuItem) myui.Element {
	t := c.Theme()
	color := t.Text
	if it.off {
		color = t.TextMuted
	}
	row := myui.Row(c).Key(menuID{menu: st.MenuOpen, item: k}).Height(26).Shrink(0).
		Padding(0, 8).Radius(5).Gap(8).AlignItems(myui.Center).Label(it.label)
	row.Children(func() {
		mark := myui.Box(c).Size(14, 14).Shrink(0).AlignItems(myui.Center).Justify(myui.Center)
		switch {
		case it.checked && it.radio:
			mark.Draw(func(p *myui.Painter, r myui.Rect) {
				d := r.W / 3
				p.Fill(myui.Rect{X: r.X + r.W/2 - d/2, Y: r.Y + r.H/2 - d/2, W: d, H: d}, color, d/2)
			})
		case it.checked:
			mark.Children(func() {
				myui.Icon(c, iconCheck.svg).Size(12, 12).TextColor(color)
			})
		}
		myui.Text(c, it.label).FontSize(12).TextColor(color).SingleLine().Grow(1)
		if len(it.sub) > 0 {
			myui.Icon(c, iconRight.svg).Size(12, 12).TextColor(t.TextMuted)
		}
	})
	switch {
	case it.off:
	case row.Hovered():
		row.Background(t.SurfaceHover)
		st.MenuHi = k
	case st.MenuHi == k:
		row.Background(t.SurfaceHover)
	}
	if !it.off {
		row.Cursor(myui.CursorPointer)
		if row.Clicked() && len(it.sub) == 0 {
			st.chooseItem(it)
		}
	}
	return row
}

// menuBeside draws the menu of the item hovered, beside it, as a menu bar's
// submenus do. It shows while the pointer is on its item: slide off, and the
// next frame leaves it out.
func (st *State) menuBeside(c *myui.Context, beside myui.Element, items []menuItem) bool {
	t := c.Theme()
	row := beside.Bounds()
	dx := row.X + row.W - 6
	dy := row.Y - 2
	if row.H == 0 {
		dx, dy = -400, -400
	}
	panel := myui.Column(c).Key(menuID{menu: st.MenuOpen, item: -3}).MinWidth(160).
		Padding(4).Radius(8).Background(t.Background).Border(1, t.Border).
		Shadow(0, 6, 20, 0, myui.RGBA(0, 0, 0, 0.18)).
		Absolute().Left(dx).Top(dy)
	panel.Children(func() {
		for k, it := range items {
			if it.sep {
				myui.Box(c).Height(1).Margin(t.Space(1), t.Space(2)).Background(t.Border).Shrink(0)
				continue
			}
			st.besideRow(c, k, it)
		}
	})
	return panel.Hovered()
}

// besideRow is one item of a submenu: the same row as a menu's, with the
// same marks, under its own keys.
func (st *State) besideRow(c *myui.Context, k int, it menuItem) {
	t := c.Theme()
	color := t.Text
	if it.off {
		color = t.TextMuted
	}
	row := myui.Row(c).Key(menuID{menu: st.MenuOpen, item: 100 + k}).Height(26).Shrink(0).
		Padding(0, 8).Radius(5).Gap(8).AlignItems(myui.Center).Label(it.label)
	row.Children(func() {
		mark := myui.Box(c).Size(14, 14).Shrink(0).AlignItems(myui.Center).Justify(myui.Center)
		switch {
		case it.checked && it.radio:
			mark.Draw(func(p *myui.Painter, r myui.Rect) {
				d := r.W / 3
				p.Fill(myui.Rect{X: r.X + r.W/2 - d/2, Y: r.Y + r.H/2 - d/2, W: d, H: d}, color, d/2)
			})
		case it.checked:
			mark.Children(func() {
				myui.Icon(c, iconCheck.svg).Size(12, 12).TextColor(color)
			})
		}
		myui.Text(c, it.label).FontSize(12).TextColor(color).SingleLine().Grow(1)
	})
	if !it.off && row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	if !it.off {
		row.Cursor(myui.CursorPointer)
		if row.Clicked() {
			st.chooseItem(it)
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
					if st.PanelOpen && st.PanelView == view {
						st.PanelOpen = false
					}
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
		st.PanelOpen, st.PanelView, st.PanelDock = true, ViewHosts, "left"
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
