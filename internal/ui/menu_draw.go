package ui

import (
	myui "github.com/egoist/mygo/ui"
)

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
