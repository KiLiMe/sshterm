// menu.go is the menus of the title band: File, View and Help, drawn in
// the window as the rest of the interface is. One opens as its label is
// pressed, and, while one shows, moving the pointer along the band opens
// the next, as a menu bar's menus do.
package ui

import (
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
)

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
func (st *State) menus(c *myui.Context) {
	for i, label := range [3]string{T("File"), T("View"), T("Help")} {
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
	st.MenuOpen, st.MenuHi = i, -1
	st.MenuTakeFocus, st.MenuJustOpened = true, true
	st.Act.Invalidate()
}

// closeMenu closes the menu that shows, if one does.
func (st *State) CloseMenu() {
	if st.MenuOpen < 0 {
		return
	}
	st.MenuOpen, st.MenuHi = -1, -1
	st.Act.Invalidate()
}

// menuName is the menu of the band that shows, as the control interface
// names it.
func (st *State) MenuName() string {
	switch st.MenuOpen {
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
func (st *State) menuItems(i int) []menuItem {
	switch i {
	case 0:
		return []menuItem{
			{label: T("New connection…"), run: st.Act.OpenForm},
			{label: T("Local shell"), run: st.Act.OpenLocal},
			{sep: true},
			{label: T("Close tab"), off: st.Active() == nil, run: st.Act.CloseCurrent},
			{label: T("Close all tabs"), off: len(st.All()) == 0, run: st.Act.CloseAll},
			{sep: true},
			{label: T("Edit hosts…"), run: func() { st.Act.Do(st.Act.OpenManage) }},
			{label: T("Settings…"), run: func() { st.Act.Do(st.Act.OpenSettings) }},
			{sep: true},
			{label: T("Quit"), run: func() { st.Act.Quit() }},
		}
	case 1:
		return []menuItem{
			{label: T("Saved connections"), checked: st.PanelOpen && st.PanelView == ViewHosts,
				run: func() { st.PanelOpen, st.PanelView = true, ViewHosts }},
			{label: T("Sessions"), checked: st.PanelOpen && st.PanelView == ViewSessions,
				run: func() { st.PanelOpen, st.PanelView = true, ViewSessions }},
			{label: T("Files"), checked: st.PanelOpen && st.PanelView == ViewFiles,
				run: func() { st.PanelOpen, st.PanelView = true, ViewFiles; st.Act.OpenPath(st.Files.Path) }},
			{label: T("Snippets"), checked: st.PanelOpen && st.PanelView == ViewSnippets,
				run: func() { st.PanelOpen, st.PanelView = true, ViewSnippets }},
			{label: T("Triggers"), checked: st.PanelOpen && st.PanelView == ViewTriggers,
				run: func() { st.PanelOpen, st.PanelView = true, ViewTriggers }},
			{label: T("History"), checked: st.PanelOpen && st.PanelView == ViewHistory,
				run: func() { st.PanelOpen, st.PanelView = true, ViewHistory; st.Act.RefreshHistory() }},
			{sep: true},
			{label: T("Split down"), run: func() { st.Act.Split(false) }},
			{label: T("Split right"), run: func() { st.Act.Split(true) }},
			{label: T("Unsplit"), off: len(st.Tabs.Panes) < 2, run: st.Act.Unsplit},
			{sep: true},
			{label: T("Broadcast input"), checked: st.Broadcast, run: func() { st.Broadcast = !st.Broadcast }},
			{sep: true},
			{label: "English", radio: true, checked: i18n.Lang() != "zh", run: func() { st.Act.SetLang("en") }},
			{label: "中文", radio: true, checked: i18n.Lang() == "zh", run: func() { st.Act.SetLang("zh") }},
			{sep: true},
			{label: T("Remember passwords"), checked: st.Settings.SavePasswords, run: st.toggleRemember},
		}
	default:
		return []menuItem{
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
	t := c.Theme()
	items := st.menuItems(i)
	panel := myui.Column(c).Key(menuID{menu: i, item: -2}).Focusable().MinWidth(208).
		Padding(4).Radius(8).Background(t.Background).Border(1, t.Border).
		Shadow(0, 6, 20, 0, myui.RGBA(0, 0, 0, 0.18)).
		AttachTo(st.MenuButtons[i], myui.AnchorBottomStart, myui.AnchorTopStart).Margin(4, 0, 0, 0)
	panel.Children(func() {
		for k, it := range items {
			if it.sep {
				myui.Box(c).Height(1).Margin(t.Space(1), t.Space(2)).Background(t.Border).Shrink(0)
				continue
			}
			st.menuRow(c, k, it)
		}
	})
	if st.MenuTakeFocus {
		// The keys belong to the menu while it shows.
		panel.Focus()
		st.MenuTakeFocus = false
	}
	switch {
	case st.MenuJustOpened:
		// The press that opened the menu is not a press outside it.
		st.MenuJustOpened = false
	case panel.PressedOutside():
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
		return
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
func (st *State) menuRow(c *myui.Context, k int, it menuItem) {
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
		if row.Clicked() {
			st.chooseItem(it)
		}
	}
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

// toggleRemember flips the setting the menus show, and the checkbox of
// the prompt with it.
func (st *State) toggleRemember() {
	st.Settings.SavePasswords = !st.Settings.SavePasswords
	st.Remember = st.Settings.SavePasswords
	st.Act.SaveSettings()
}
