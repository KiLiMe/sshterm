// rail.go is the two rails of the window: the left one picks what the
// panel shows and opens sessions, the right one acts on the terminal.
package ui

import (
	"fmt"

	myui "github.com/egoist/mygo/ui"
)

// The rail also has buttons that are not views of the panel: the View menu
// turns those off as well, in the slots after the views.
const (
	railNewConnection = panelViewCount + iota
	railLocalShell
	railSettings
	railButtonCount
)

// pick is the icon to draw for a state: the filled one while it shows.
func pick(on bool, yes, no *icon) *icon {
	if on {
		return yes
	}
	return no
}

// railButton is one icon of a rail, which runs fn when clicked.
func railButton(c *myui.Context, ic *icon, label string, on bool, fn func()) {
	b := iconButton(c, ic, label, on)
	if b.Clicked() {
		fn()
	}
}

// railMenu is what a secondary click on a rail button offers: the side the
// view and its panel sit on, whether the button stays at all, and whether the
// rail writes the names under the icons.

// railSides are the edges a view can sit on: its button and its panel go
// together, so this one setting is both.
var railSides = []struct{ key, label string }{
	{"left", "Left"},
	{"right", "Right"},
	{"top", "Top"},
	{"bottom", "Bottom"},
}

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
// lives in RailOff, view the panel view it opens (-1 for none).
func (st *State) railButtonOf(c *myui.Context, slot, view int, ic *icon, label string, on bool, fn func()) {
	draw := func() myui.Element {
		b := iconButton(c, ic, label, on)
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
	st.railLabel(c, label, on, draw)
}

// railLabel puts the name of a button under its icon, for the strip the
// Show tool names entry makes wider.
func (st *State) railLabel(c *myui.Context, label string, on bool, draw func() myui.Element) {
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

// railOpens shows the panel on the edge of the button that opened it, and
// leaves whatever the other edges show alone: a view and its button are
// always on the same edge.
func (st *State) railOpens(view int) {
	st.putPanel(st.railSideOf(view), view)
	st.rememberChrome()
}

// railCloses hides the view, whichever edge it is on.
func (st *State) railCloses(view int) {
	for _, edge := range edgeNames {
		if v, ok := st.panelOn(edge); ok && v == view {
			st.dropPanel(edge)
		}
	}
	st.rememberChrome()
}

// rememberChrome tells the window to keep the panel and the rail as they are
// now, so the next start opens the same way.
func (st *State) rememberChrome() {
	st.Act.RememberUI()
}

// viewButton is one rail button that opens a view of the panel: it is not
// drawn while the view is turned off in the View menu, and it shows its
// filled icon while that view is the one the panel lists.
func (st *State) viewButton(c *myui.Context, view int, label string, off, on *icon, fn func()) {
	if st.RailOff[view] {
		return
	}
	shown := st.Shown(view)
	st.railButtonOf(c, view, view, pick(shown, on, off), label, shown, fn)
}

// railSlot is a rail button that opens no view of the panel: the View menu
// can turn it off too, and it shows its filled icon while what it opens is
// up.
func (st *State) railSlot(c *myui.Context, slot int, label string, off, on *icon, shown bool, fn func()) {
	if st.RailOff[slot] {
		return
	}
	st.railButtonOf(c, slot, -1, pick(shown, on, off), label, shown, fn)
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
	if side == "top" || side == "bottom" {
		// Across the window the strip is a row of icons, with no room for
		// names under them.
		border := [4]float32{1, 0, 0, 0}
		if side == "top" {
			border = [4]float32{0, 0, 1, 0}
		}
		b := myui.Row(c).Key("rail-"+side).Height(46).FillWidth().Shrink(0).Padding(0, 8, 0, 8).
			Gap(4).AlignItems(myui.Center).Background(t.Background).
			BorderWidth(border[0], border[1], border[2], border[3]).BorderColor(t.Border)
		b.Children(func() {
			st.railButtons(c, side)
		})
		return
	}
	width := float32(46)
	if st.RailLabels {
		width = 92
	}
	// The line that parts the strip from the page is on its inner side.
	border := [4]float32{0, 1, 0, 0}
	if side == "right" {
		border = [4]float32{0, 0, 0, 1}
	}
	b := myui.Column(c).Key("rail-"+side).Width(width).FillHeight().Shrink(0).Padding(8, 0, 8, 0).
		Gap(4).AlignItems(myui.Center).Background(t.Background).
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
		st.railView(c, ViewHosts, T("Saved connections"), iconFolder, iconFolderOn, nil)
	}
	if here(ViewSessions) {
		st.railView(c, ViewSessions, T("Sessions"), iconTerminal, iconTermOn, nil)
	}
	if here(ViewFiles) {
		st.railView(c, ViewFiles, T("Files"), iconCopy, iconCopy, func() {
			st.Act.OpenPath(st.Files.Path)
		})
	}
	if side == "left" {
		st.railSlot(c, railNewConnection, T("New connection…"), iconAdd, iconAdd, false, func() {
			st.Act.OpenForm()
		})
		st.railSlot(c, railLocalShell, T("Local shell"), iconCode, iconCode, false, func() {
			st.Act.OpenLocal()
		})
	}
	if here(ViewSnippets) {
		st.railView(c, ViewSnippets, T("Snippets"), iconBooklet, iconBooklet, nil)
	}
	if here(ViewTriggers) {
		st.railView(c, ViewTriggers, T("Triggers"), iconTrigger, iconTrigger, nil)
	}
	if here(ViewHistory) {
		st.railView(c, ViewHistory, T("History"), iconHistory, iconHistory, func() {
			st.Act.RefreshHistory()
		})
	}
	if side != "left" {
		return
	}
	myui.Spacer(c)
	st.railSlot(c, railSettings, T("Settings…"), pick(st.SettingsOpen, iconGearOn, iconSettings), iconSettings, st.SettingsOpen, func() {
		st.Act.OpenSettings()
	})
}

// railSideOf is the edge a button sits on: the left, unless it was moved.
func (st *State) railSideOf(slot int) string {
	switch st.RailSide[slot] {
	case "left", "right", "top", "bottom":
		return st.RailSide[slot]
	}
	return "left"
}

// setRailSide puts one button on an edge. The panel follows the view it is
// showing, so a view and its button never end up on different edges.
func (st *State) setRailSide(slot int, side string) {
	if side == "left" {
		side = ""
	}
	st.RailSide[slot] = side
	if st.Shown(slot) {
		st.putPanel(st.railSideOf(slot), slot)
	}
}

// SideOf is the edge a view's button and panel sit on, for the tools.
func (st *State) SideOf(view int) string {
	return st.railSideOf(view)
}

// PutRail moves a view — its button and the panel it opens — to a side.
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

// railView draws the button of one panel view: the press opens it, or puts
// the panel away when that view is the one on show, and extra is what else
// that view wants when it opens.
func (st *State) railView(c *myui.Context, view int, label string, off, on *icon, extra func()) {
	st.viewButton(c, view, label, off, on, func() {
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

// The right rail is gone: reconnect, clear the screen, close, split and
// unsplit are in the tab's own menu now, which knows the tab it was opened
// on instead of taking the one in front.
