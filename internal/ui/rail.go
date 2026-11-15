// rail.go is the two rails of the window: the left one stacks views and
// opens sessions, the right one holds whatever was moved there.
package ui

import (
	"fmt"

	myui "github.com/egoist/mygo/ui"
)

// The rail also has buttons that are not views of a dock: the View menu
// turns those off as well, in the slots after the views.
const (
	railNewConnection = panelViewCount + iota
	railLocalShell
	railSettings
	railButtonCount
)

// railWidth is how wide a rail is: an icon and its mark, as wide as the one
// in NyaTerm. railLabelWidth adds the name of each button under its icon.
const (
	railWidth       = 40
	railLabelWidth  = 92
	railEntryHeight = 36
)

// pick is the icon to draw for a state: the filled one while it shows.
func pick(on bool, yes, no *icon) *icon {
	if on {
		return yes
	}
	return no
}

// railEntry is one row of a rail: a 36 high slot with the icon in it, and an
// accent mark on the inner edge while what it opens is up.
func railEntry(c *myui.Context, side string, ic *icon, label string, on bool) myui.Element {
	t := c.Theme()
	// The mark sits on the edge the page is on, so the rail reads as one
	// strip whichever side it is on.
	mark := [4]float32{0, 0, 0, 2}
	if side == "right" {
		mark = [4]float32{0, 2, 0, 0}
	}
	row := myui.Row(c).Width(railWidth).Height(railEntryHeight).Shrink(0).
		AlignItems(myui.Center).Justify(myui.Center).Radius(4).
		Cursor(myui.CursorPointer).Label(label).Tooltip(label).
		BorderWidth(mark[0], mark[1], mark[2], mark[3]).BorderColor(t.Background)
	switch {
	case row.Pressed():
		row.Background(t.SurfacePressed)
	case row.Hovered():
		row.Background(t.SurfaceHover)
	}
	color := t.TextMuted
	switch {
	case on:
		row.BorderColor(t.Accent)
		color = t.Accent
	case row.Hovered():
		color = t.Text
	}
	row.Children(func() {
		myui.Icon(c, ic.svg).Size(18, 18).TextColor(color)
	})
	return row
}

// railButton is one icon of a rail, which runs fn when clicked.
func railButton(c *myui.Context, side string, ic *icon, label string, on bool, fn func()) {
	b := railEntry(c, side, ic, label, on)
	if b.Clicked() {
		fn()
	}
}

// railSides are the sides a view can sit on: its button and its dock go
// together, so this one setting is both.
var railSides = []struct{ key, label string }{
	{"left", "Left"},
	{"right", "Right"},
}

// railMenu is what a secondary click on a rail button offers: the side the
// view and its dock sit on, whether the button stays at all, and whether the
// rail writes the names under the icons.
func (st *State) railMenu(m *myui.Menu, slot, view int, name string) {
	if view >= 0 {
		m.Submenu(T("Move to"), func(s *myui.Menu) {
			for _, d := range railSides {
				d := d
				if s.Item(T(d.label)).Radio(st.railSideOf(view) == d.key).Chosen() {
					st.Act.Do(func() {
						st.setRailSide(view, d.key)
						st.railOpens(view)
						st.rememberChrome()
					})
				}
			}
		})
	}
	if m.Item(fmt.Sprintf(T(`Hide "%s"`), name)).Chosen() {
		st.Act.Do(func() {
			st.RailOff[slot] = true
			if view >= 0 {
				st.railCloses(view)
			}
			st.rememberChrome()
		})
	}
	if m.Item(T("Show tool names")).Checked(st.RailLabels).Chosen() {
		st.Act.Do(func() {
			st.RailLabels = !st.RailLabels
			st.rememberChrome()
		})
	}
}

// railButtonOf is a rail button with the menu of its own: slot is where it
// lives in RailOff, view the dock view it opens (-1 for none).
func (st *State) railButtonOf(c *myui.Context, side string, slot, view int, ic *icon, label string, on bool, fn func()) {
	draw := func() myui.Element {
		b := railEntry(c, side, ic, label, on)
		b.ContextMenu(func(m *myui.Menu) { st.railMenu(m, slot, view, label) })
		if b.Clicked() {
			st.Act.Do(fn)
		}
		return b
	}
	if !st.RailLabels {
		draw()
		return
	}
	st.railLabel(c, side, label, on, draw)
}

// railLabel puts the name of a button under its icon, for the strip the
// Show tool names entry makes wider.
func (st *State) railLabel(c *myui.Context, side, label string, on bool, draw func() myui.Element) {
	t := c.Theme()
	myui.Column(c).Key("rail-" + label).Width(80).Shrink(0).Gap(1).AlignItems(myui.Center).Children(func() {
		draw()
		color := t.TextMuted
		if on {
			color = t.Text
		}
		myui.Text(c, label).FontSize(9).TextColor(color).MaxWidth(78).SingleLine()
	})
}

// railOpens stacks the view at the bottom of the dock of the button that
// opened it: a view and its button are always on the same side.
func (st *State) railOpens(view int) {
	st.putPanel(st.railSideOf(view), view)
	st.rememberChrome()
}

// railCloses hides the view, whichever dock it is in.
func (st *State) railCloses(view int) {
	st.dropPanel(view)
	st.rememberChrome()
}

// rememberChrome tells the window to keep the docks and the rail as they are
// now, so the next start opens the same way.
func (st *State) rememberChrome() {
	st.Act.RememberUI()
}

// viewButton is one rail button that opens a view of the dock: it is not
// drawn while the view is turned off in the View menu, and it shows its
// filled icon while that view is up.
func (st *State) viewButton(c *myui.Context, side string, view int, label string, off, on *icon, fn func()) {
	if st.RailOff[view] {
		return
	}
	shown := st.Shown(view)
	st.railButtonOf(c, side, view, view, pick(shown, on, off), label, shown, fn)
}

// railSlot is a rail button that opens no view of the dock: the View menu
// can turn it off too, and it shows its filled icon while what it opens is
// up.
func (st *State) railSlot(c *myui.Context, side string, slot int, label string, off, on *icon, shown bool, fn func()) {
	if st.RailOff[slot] {
		return
	}
	st.railButtonOf(c, side, slot, -1, pick(shown, on, off), label, shown, fn)
}

// railEmpty is whether every button of the rail was turned off: the strip
// has nothing left to show then, and it goes too.
func (st *State) railEmpty() bool {
	for _, off := range st.RailOff {
		if !off {
			return false
		}
	}
	return true
}

// rail is one side of the strip. The views sit on the left unless they were
// moved; the ways to open a session and the settings stay on the left, where
// they have always been.
func (st *State) rail(c *myui.Context, side string) {
	if !st.railHas(side) {
		return
	}
	t := c.Theme()
	width := float32(railWidth)
	if st.RailLabels {
		width = railLabelWidth
	}
	// The line that parts the strip from the dock is on its inner side.
	border := [4]float32{0, 1, 0, 0}
	if side == "right" {
		border = [4]float32{0, 0, 0, 1}
	}
	b := myui.Column(c).Key("rail-"+side).Width(width).FillHeight().Shrink(0).Padding(6, 0, 6, 0).
		Gap(2).AlignItems(myui.Center).Background(t.Background).
		BorderWidth(border[0], border[1], border[2], border[3]).BorderColor(t.Border)
	b.Children(func() {
		st.railButtons(c, side)
	})
}

// railButtons draws the buttons that belong to one side, in the order they
// always had.
func (st *State) railButtons(c *myui.Context, side string) {
	here := func(slot int) bool { return st.railSideOf(slot) == side }
	if here(ViewHosts) {
		st.railView(c, side, ViewHosts, T("Saved connections"), iconFolder, iconFolderOn, nil)
	}
	if here(ViewSessions) {
		st.railView(c, side, ViewSessions, T("Sessions"), iconTerminal, iconTermOn, nil)
	}
	if here(ViewFiles) {
		st.railView(c, side, ViewFiles, T("Files"), iconCopy, iconCopy, func() {
			st.Act.OpenPath(st.Files.Path)
		})
	}
	if side == "left" {
		st.railSlot(c, side, railNewConnection, T("New connection…"), iconAdd, iconAdd, false, func() {
			st.Act.OpenForm()
		})
		st.railSlot(c, side, railLocalShell, T("Local shell"), iconCode, iconCode, false, func() {
			st.Act.OpenLocal()
		})
	}
	if here(ViewSnippets) {
		st.railView(c, side, ViewSnippets, T("Snippets"), iconBooklet, iconBooklet, nil)
	}
	if here(ViewTriggers) {
		st.railView(c, side, ViewTriggers, T("Triggers"), iconTrigger, iconTrigger, nil)
	}
	if here(ViewHistory) {
		st.railView(c, side, ViewHistory, T("History"), iconHistory, iconHistory, func() {
			st.Act.RefreshHistory()
		})
	}
	// The transfers have a button only while there is something to watch:
	// an empty rail is worth more than a button that never has news.
	if len(st.Transfers) > 0 && here(ViewTransfers) {
		st.railView(c, side, ViewTransfers, T("Transfers"), iconDownload, iconDownload, nil)
	}
	if side != "left" {
		return
	}
	myui.Spacer(c)
	st.railSlot(c, side, railSettings, T("Settings…"), pick(st.SettingsOpen, iconGearOn, iconSettings), iconSettings, st.SettingsOpen, func() {
		st.Act.OpenSettings()
	})
}

// railSideOf is the side a button sits on: the left unless it was moved.
func (st *State) railSideOf(slot int) string {
	return DockName(st.RailSide[slot])
}

// setRailSide puts one button on a side. The view follows its button, so a
// view and its dock never end up on different sides.
func (st *State) setRailSide(slot int, side string) {
	side = DockName(side)
	st.RailSide[slot] = side
	if st.Shown(slot) {
		st.putPanel(side, slot)
	}
}

// SideOf is the side a view's button and dock sit on, for the tools.
func (st *State) SideOf(view int) string {
	return st.railSideOf(view)
}

// PutRail moves a view — its button and the dock it stacks into — to a side.
func (st *State) PutRail(view int, side string) {
	st.setRailSide(view, side)
	st.railOpens(view)
}

// railHas is whether any button is drawn on that side.
func (st *State) railHas(side string) bool {
	for slot := range st.RailOff {
		if st.RailOff[slot] || st.railSideOf(slot) != side {
			continue
		}
		return true
	}
	return false
}

// railView draws the button of one dock view: the press stacks it on that
// side, or takes it away when it is already up, and extra is what that view
// wants when it opens.
func (st *State) railView(c *myui.Context, side string, view int, label string, off, on *icon, extra func()) {
	st.viewButton(c, side, view, label, off, on, func() {
		if st.Shown(view) {
			st.railCloses(view)
			return
		}
		st.railOpens(view)
		if extra != nil {
			extra()
		}
	})
}
