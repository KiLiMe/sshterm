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
		Padding(4).Radius(RadiusCard).Background(t.Background).Border(1, t.Border).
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
	under := make([]bool, len(items))
	panel.Children(func() {
		// Every row is made before any is filled: what the pointer is on is
		// then known for all of them at once, and one row stands out at a
		// time. Filling them as they are made let the row the keys were left
		// on light up beside the one the pointer just came to, and that frame
		// stays on screen until the next event.
		for k, it := range items {
			if it.sep {
				rows[k] = myui.Box(c).Height(1).Margin(t.Space(1), t.Space(2)).Background(t.Border).Shrink(0)
				continue
			}
			rows[k] = st.menuRowShell(c, k, it)
			under[k] = !it.off && rows[k].Hovered()
		}
		for k := range items {
			if under[k] {
				// The row the pointer is on is the one the keys stand on:
				// Enter takes what the pointer shows.
				st.MenuHi = k
			}
		}
		for k, it := range items {
			if it.sep {
				continue
			}
			st.fillMenuRow(c, rows[k], k, it, under[k])
			if len(it.sub) > 0 && under[k] {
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

// menuRowShell makes one row of the open menu, empty: what it holds is drawn
// once the pointer has been read for every row of it.
func (st *State) menuRowShell(c *myui.Context, k int, it menuItem) myui.Element {
	return myui.Row(c).Key(menuID{menu: st.MenuOpen, item: k}).Height(RowItem).Shrink(0).
		Padding(0, 8).Radius(RadiusControl).Gap(8).AlignItems(myui.Center).Label(it.label)
}

// fillMenuRow gives a row its ground and its writing, draws what it holds, and
// takes its press.
func (st *State) fillMenuRow(c *myui.Context, row myui.Element, k int, it menuItem, under bool) {
	picked := !it.off && st.MenuHi == k
	bg, fg := menuRowColors(c.Theme(), it, under, picked, st.MenuSub == k)
	if under || picked {
		row.Background(bg)
	}
	row.Children(func() { st.menuRowBody(c, it, fg) })
	if !it.off {
		row.Cursor(myui.CursorPointer)
		if row.Clicked() && len(it.sub) == 0 {
			st.chooseItem(it)
		}
	}
}

// menuRowBody draws what a row holds: the mark of what is ticked, the label,
// the key at the end and, for an item with a submenu, the arrow there too.
func (st *State) menuRowBody(c *myui.Context, it menuItem, fg myui.Color) {
	mark := myui.Box(c).Size(14, 14).Shrink(0).AlignItems(myui.Center).Justify(myui.Center)
	switch {
	case it.checked && it.radio:
		mark.Draw(func(p *myui.Painter, r myui.Rect) {
			d := r.W / 3
			p.Fill(myui.Rect{X: r.X + r.W/2 - d/2, Y: r.Y + r.H/2 - d/2, W: d, H: d}, fg, d/2)
		})
	case it.checked:
		mark.Children(func() {
			myui.Icon(c, iconCheck.svg).Size(12, 12).TextColor(fg)
		})
	}
	myui.Text(c, it.label).FontSize(12).TextColor(fg).SingleLine().Grow(1)
	st.menuHint(c, it, fg)
	if len(it.sub) > 0 {
		myui.Icon(c, iconRight.svg).Size(12, 12).TextColor(fg)
	}
}

// menuRowColors answers the ground and the writing of one row of a menu: what
// is greyed writes muted on the panel's own ground, and the row the pointer is
// on, or the keys are, stands in the accent colour with the writing that goes
// on it — the same blue a menu bar picks a row in. The row whose submenu shows
// keeps the accent ground but not its writing, which would read as the pick.
func menuRowColors(t *myui.Theme, it menuItem, under, picked, subOpen bool) (bg, fg myui.Color) {
	switch {
	case it.off:
		return t.Background, t.TextMuted
	case under || picked:
		if subOpen {
			return t.Accent, t.Text
		}
		return t.Accent, t.AccentText
	}
	return t.Background, t.Text
}

// menuHint draws the key of a row at its right, in the writing of the row it
// sits in, as a menu bar does: the label grows to fill the row, so the key
// sits at the end of it.
func (st *State) menuHint(c *myui.Context, it menuItem, fg myui.Color) {
	if it.hint == "" {
		return
	}
	myui.Text(c, it.hint).FontSize(11).TextColor(fg).SingleLine()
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
		Padding(4).Radius(RadiusCard).Background(t.Background).Border(1, t.Border).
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
	row := myui.Row(c).Key(menuID{menu: st.MenuOpen, item: 100 + k}).Height(RowItem).Shrink(0).
		Padding(0, 8).Radius(RadiusControl).Gap(8).AlignItems(myui.Center).Label(it.label)
	under := !it.off && row.Hovered()
	bg, fg := menuRowColors(c.Theme(), it, under, false, false)
	if under {
		row.Background(bg)
	}
	row.Children(func() { st.menuRowBody(c, it, fg) })
	if !it.off {
		row.Cursor(myui.CursorPointer)
		if row.Clicked() {
			st.chooseItem(it)
		}
	}
}
