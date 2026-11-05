// menu.go is the menus of the title band: File, View and Help, drawn in
// the window as the rest of the interface is. One opens as its label is
// pressed, and, while one shows, moving the pointer along the band opens
// the next, as a menu bar's menus do.
package main

import "github.com/egoist/mygo/ui"

// menuID names a label of the band, item -1, the panel of its menu, item
// -2, and an item of it, by its place.
type menuID struct {
	menu, item int
}

// menuItem is a row of a band menu: an item, or the rule between items.
type menuItem struct {
	label   string
	sep     bool
	checked bool
	radio   bool
	off     bool
	run     func()
}

// menus draws the band's menus, at its left, in the order of a menu bar.
func (a *app) menus(c *ui.Context) {
	for i, label := range [3]string{T("File"), T("View"), T("Help")} {
		a.menuButtons[i] = a.menuLabel(c, i, label)
	}
}

// menuLabel is one label of the band. It opens its menu as it is pressed
// and closes it as it is pressed again, and, while another menu of the
// band shows, it opens its own as the pointer moves onto it.
func (a *app) menuLabel(c *ui.Context, i int, label string) ui.Element {
	t := c.Theme()
	open := a.menuOpen == i
	b := ui.Row(c).Key(menuID{menu: i, item: -1}).Height(22).Shrink(0).Padding(0, 8).
		Radius(5).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(label)
	b.Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.Text)
	})
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case open || b.Hovered():
		b.Background(t.SurfaceHover)
	}
	switch {
	case b.Clicked():
		a.setMenu(i)
	case a.menuOpen >= 0 && a.menuOpen != i && b.Hovered() && !b.Pressed():
		// The pointer slid along the band onto another menu: that one opens
		// where the last showed. Not while the pointer is down: that press
		// closes the showing menu, and its release is the click that opens
		// this one.
		a.setMenu(i)
	}
	return b
}

// setMenu opens the menu at i, or closes it where it shows already.
func (a *app) setMenu(i int) {
	if a.menuOpen == i {
		a.closeMenu()
		return
	}
	a.menuOpen, a.menuHi = i, -1
	a.menuTakeFocus, a.menuJustOpened = true, true
	a.invalidate()
}

// closeMenu closes the menu that shows, if one does.
func (a *app) closeMenu() {
	if a.menuOpen < 0 {
		return
	}
	a.menuOpen, a.menuHi = -1, -1
	a.giveBackFocus = true
	a.invalidate()
}

// menuName is the menu of the band that shows, as the control interface
// names it.
func (a *app) menuName() string {
	switch a.menuOpen {
	case 0:
		return "File"
	case 1:
		return "View"
	case 2:
		return "Help"
	}
	return ""
}

// menuItems is the menu at i, as it shows this frame.
func (a *app) menuItems(i int) []menuItem {
	switch i {
	case 0:
		return []menuItem{
			{label: T("New connection…"), run: a.openForm},
			{label: T("Local shell"), run: a.openLocal},
			{sep: true},
			{label: T("Close tab"), off: a.active() == nil, run: a.closeCurrent},
			{label: T("Close all tabs"), off: len(a.all()) == 0, run: a.closeAll},
			{sep: true},
			{label: T("Edit hosts…"), run: func() { a.managing = true }},
			{label: T("Settings…"), run: func() { a.settingsOpen = true }},
			{sep: true},
			{label: T("Quit"), run: func() { a.win.Close() }},
		}
	case 1:
		return []menuItem{
			{label: T("Saved connections"), checked: a.panelOpen && a.panelView == viewHosts,
				run: func() { a.panelOpen, a.panelView = true, viewHosts }},
			{label: T("Sessions"), checked: a.panelOpen && a.panelView == viewSessions,
				run: func() { a.panelOpen, a.panelView = true, viewSessions }},
			{sep: true},
			{label: T("Split down"), run: func() { a.split(false) }},
			{label: T("Split right"), run: func() { a.split(true) }},
			{label: T("Unsplit"), off: len(a.panes) < 2, run: a.unsplit},
			{sep: true},
			{label: "English", radio: true, checked: lang != "zh", run: func() { a.setLang("en") }},
			{label: "中文", radio: true, checked: lang == "zh", run: func() { a.setLang("zh") }},
			{sep: true},
			{label: T("Remember passwords"), checked: a.settings.SavePasswords, run: a.toggleRemember},
		}
	default:
		return []menuItem{
			{label: T("About sshterm"), run: func() { a.about = true }},
		}
	}
}

// menuPopup draws the open menu, below its label, as a popover of the band.
func (a *app) menuPopup(c *ui.Context) {
	i := a.menuOpen
	if i < 0 || i >= len(a.menuButtons) {
		return
	}
	t := c.Theme()
	items := a.menuItems(i)
	panel := ui.Column(c).Key(menuID{menu: i, item: -2}).Focusable().MinWidth(208).
		Padding(4).Radius(8).Background(t.Background).Border(1, t.Border).
		Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, 0.18)).
		AttachTo(a.menuButtons[i], ui.AnchorBottomStart, ui.AnchorTopStart).Margin(4, 0, 0, 0)
	panel.Children(func() {
		for k, it := range items {
			if it.sep {
				ui.Box(c).Height(1).Margin(t.Space(1), t.Space(2)).Background(t.Border).Shrink(0)
				continue
			}
			a.menuRow(c, k, it)
		}
	})
	if a.menuTakeFocus {
		// The keys belong to the menu while it shows.
		panel.Focus()
		a.menuTakeFocus = false
	}
	switch {
	case a.menuJustOpened:
		// The press that opened the menu is not a press outside it.
		a.menuJustOpened = false
	case panel.PressedOutside():
		// A press outside closes the menu, unless it lands on another label
		// of the band: that one's menu opens in its place, as a menu bar's
		// does. The overlay takes the press, so the label's own click does
		// not come.
		for j := range a.menuButtons {
			if j != i && a.menuButtons[j].Hovered() {
				a.setMenu(j)
				return
			}
		}
		a.closeMenu()
		return
	case panel.OverlayShortcut(0, ui.KeyEscape):
		a.closeMenu()
	case panel.Shortcut(0, ui.KeyDown):
		a.moveHi(items, 1)
	case panel.Shortcut(0, ui.KeyUp):
		a.moveHi(items, -1)
	case panel.Shortcut(0, ui.KeyEnter):
		if k := a.menuHi; k >= 0 && k < len(items) && !items[k].sep && !items[k].off {
			a.chooseItem(items[k])
		}
	}
}

// menuRow is one item of the open menu.
func (a *app) menuRow(c *ui.Context, k int, it menuItem) {
	t := c.Theme()
	color := t.Text
	if it.off {
		color = t.TextMuted
	}
	row := ui.Row(c).Key(menuID{menu: a.menuOpen, item: k}).Height(26).Shrink(0).
		Padding(0, 8).Radius(5).Gap(8).AlignItems(ui.Center).Label(it.label)
	row.Children(func() {
		mark := ui.Box(c).Size(14, 14).Shrink(0).AlignItems(ui.Center).Justify(ui.Center)
		switch {
		case it.checked && it.radio:
			mark.Draw(func(p *ui.Painter, r ui.Rect) {
				d := r.W / 3
				p.Fill(ui.Rect{X: r.X + r.W/2 - d/2, Y: r.Y + r.H/2 - d/2, W: d, H: d}, color, d/2)
			})
		case it.checked:
			mark.Children(func() {
				ui.Icon(c, iconCheck.svg).Size(12, 12).TextColor(color)
			})
		}
		ui.Text(c, it.label).FontSize(12).TextColor(color).SingleLine().Grow(1)
	})
	switch {
	case it.off:
	case row.Hovered():
		row.Background(t.SurfaceHover)
		a.menuHi = k
	case a.menuHi == k:
		row.Background(t.SurfaceHover)
	}
	if !it.off {
		row.Cursor(ui.CursorPointer)
		if row.Clicked() {
			a.chooseItem(it)
		}
	}
}

// chooseItem runs the item chosen, and closes the menu it was in.
func (a *app) chooseItem(it menuItem) {
	a.closeMenu()
	if it.run != nil {
		it.run()
	}
}

// moveHi moves the highlight among the items that can be chosen.
func (a *app) moveHi(items []menuItem, step int) {
	n := len(items)
	for i := 1; i <= n; i++ {
		j := ((a.menuHi+step*i)%n + n) % n
		if !items[j].sep && !items[j].off {
			a.menuHi = j
			return
		}
	}
}

// toggleRemember flips the setting the menus show, and the checkbox of
// the prompt with it.
func (a *app) toggleRemember() {
	a.settings.SavePasswords = !a.settings.SavePasswords
	a.remember = a.settings.SavePasswords
	a.saveSettingsNow()
}
