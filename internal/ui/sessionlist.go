package ui

// sessionlist.go: the sidebar's content when the panel lists the tabs open.
// One line per session with what it is: its number when the same host is open
// twice, its icon, and its name over its address (sessionList).
// Called by panel.go, which owns the frame and the note under the list; closing a
// session is a command of the window's (rowMenu, actions.go), never this file's.

import (
	"strconv"

	myui "github.com/egoist/mygo/ui"
)

// sessionList is the tabs open, pane by pane.
func (st *State) sessionList(c *myui.Context) {
	t := c.Theme()
	list := st.All()
	if len(list) == 0 {
		st.panelNote(c, T("No sessions open."))
		return
	}
	for _, s := range list {
		s := s
		pi, ti := st.Find(s.Key())
		sel := pi == st.Tabs.Focus && st.PaneAt(pi).Current == ti
		row := myui.Row(c).Key("tab:"+s.Key()).Height(RowList).Shrink(0).Padding(0, 8).Gap(6).
			Radius(RadiusControl).AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(s.Addr())
		switch {
		case sel:
			row.Background(t.Selection)
		case row.Hovered():
			row.Background(t.SurfaceHover)
		}
		row.Children(func() {
			if st.Count(s.ID()) > 1 {
				myui.Text(c, strconv.Itoa(st.instanceNo(s))).FontSize(10).TextColor(t.TextMuted)
			}
			myui.Icon(c, pick(sel, iconTermOn, iconTerminal).svg).Size(14, 14).TextColor(t.TextMuted)
			myui.Column(c).Grow(1).Gap(0).Children(func() {
				myui.Text(c, s.TabLabel()).FontSize(12).TextColor(t.Text).SingleLine()
				myui.Text(c, s.Addr()).FontSize(10).TextColor(t.TextMuted).SingleLine()
			})
		})
		if row.Clicked() {
			st.Act.Do(func() {
				st.Tabs.Focus = pi
				st.PaneAt(pi).Current = ti
			})
		}
		// A session row brings its own menu too, the same rows have: another
		// login of it, and deleting the row ends the session.
		row.ContextMenu(func(m *myui.Menu) {
			st.rowMenu(m, rowActions{
				open: func() {
					st.Tabs.Focus = pi
					st.PaneAt(pi).Current = ti
				},
				newTab: func() { st.Act.OpenNew(s.ID()) },
				remove: func() { st.Act.CloseTab(pi, ti) },
			})
		})
	}
}
