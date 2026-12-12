// panel.go is the frame of a docked view: the box in a dock, its title bar with
// the tabs of the views in it, the gear that splits the box, and the body the
// view's content is drawn in.
// The content itself is another file's: the hosts in hosttree.go, the sessions
// open in sessionlist.go, the files, the history, the snippets, the triggers and
// the tunnels in their own. A new view is a new content and a label here.
package ui

import (
	"fmt"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// What the panel lists.
const (
	ViewHosts = iota
	ViewSessions
	ViewFiles
	ViewSnippets
	ViewTriggers
	ViewHistory
	// ViewTransfers is the copies in flight and the last ones that ended:
	// it opens by itself when a copy starts, so it is not something to put
	// in a dock by hand.
	ViewTransfers
	// panelViewCount is how many views there are, the length of viewNames.
	panelViewCount
)

// panelLabels are the views' headings, by the order of the constants above:
// the menus' items, the tabs of a pane and the tooltip of the ✕ all read this
// one table.
var panelLabels = [panelViewCount]string{
	"Saved connections",
	"Sessions",
	"Files",
	"Snippets",
	"Triggers",
	"History",
	"Transfers",
}

// panelLabel is the heading of a view on show; an unknown one reads as the
// hosts, which is what the panel shows when nothing was asked for.
func panelLabel(view int) string {
	if view < 0 || view >= len(panelLabels) {
		return T(panelLabels[ViewHosts])
	}
	return T(panelLabels[view])
}

// panel is one view of a dock: its heading, what it lists, and the line of
// counts under it. The carry says whether the view is stacked under another
// one, which is what the 1px line above it parts it from. It is a pane of one
// tab seen on its own, which is what tests and the tools that show a single
// view read; a dock draws its panes (ADR-28).
func (st *State) panel(c *myui.Context, view int, side string, stacked bool) {
	t := c.Theme()
	box := myui.Column(c).Key("panel-" + side + "-" + ViewName(view)).FillHeight().MinHeight(48).
		Background(t.Surface)
	if stacked {
		box.BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	}
	box.Children(func() {
		st.paneHeader(c, side, pane{Views: []int{view}}, -1)
		st.paneContent(c, view)
	})
}

// pane is one box of a dock: the heading with the tabs it holds, then the
// view in front, or the note a split leaves for the menu to fill (ADR-28).
func (st *State) pane(c *myui.Context, side string, at int) {
	t := c.Theme()
	p := st.dockPanes(side)[at]
	// A pane fills its box both ways: the side docks lay their panes out in a
	// column, which stretches its children to its width, but the dock under
	// the page lays them out in a row, where a child keeps its content's width
	// unless it says otherwise — a header and a line of counts as wide as the
	// note in between, and an empty state centred on themselves.
	box := myui.Column(c).FillWidth().FillHeight().MinHeight(dockMinPane).Background(t.Surface).Clip()
	if at > 0 {
		box.BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	}
	box.Children(func() {
		st.paneHeader(c, side, p, at)
		if v := p.view(); v >= 0 {
			st.paneContent(c, v)
			return
		}
		st.blankPane(c, side, at)
	})
}

// paneContent is what the view in front shows, the line of counts with it.
// The body shrinks and clips inside its own box: a short pane cuts the rows
// off at its foot instead of letting them run over the line of counts.
func (st *State) paneContent(c *myui.Context, view int) {
	myui.Column(c).Grow(1).Shrink(1).Clip().Children(func() {
		st.panelBody(c, view)
	})
	if view == ViewFiles || view == ViewTransfers {
		st.panelFooter(c, view)
	}
}

// paneHeader is the line over a pane: its tabs, the actions of the view in
// front, the gear that splits, switches and moves the pane, and the button
// that closes the tab in front. at is the pane's place in its dock, -1 for a
// view that stands alone.
func (st *State) paneHeader(c *myui.Context, side string, p pane, at int) {
	t := c.Theme()
	myui.Row(c).Padding(2, 12, 2, 12).MinHeight(30).Shrink(0).Gap(6).AlignItems(myui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		// The tabs scroll sideways rather than push the buttons off the
		// heading of a narrow dock.
		strip := myui.ScrollHorizontal(c).Grow(1).Shrink(1).Height(RowItem).Gap(6).
			AlignItems(myui.Center).Scrollbars(false)
		strip.Children(func() {
			for ti, view := range p.Views {
				ti, view := ti, view
				st.paneTab(c, side, p, at, ti, view)
			}
		})
		if v := p.view(); v >= 0 {
			st.viewActions(c, v)
		}
		st.paneGear(c, side, p, at)
		if v := p.view(); v >= 0 {
			iconButton(c, iconClose, fmt.Sprintf(T(`Hide "%s"`), panelLabel(v)), false).OnClick(func() {
				st.Act.Do(func() { st.closesView(v) })
			})
			return
		}
		if at >= 0 {
			iconButton(c, iconClose, T("Close the pane"), false).OnClick(func() {
				st.Act.Do(func() { st.closePane(side, at) })
			})
		}
	})
}

// paneTabDrag is what a tab carries while it is dragged: which tab, in which
// pane of which side, so a drop along the same strip can put it elsewhere.
type paneTabDrag struct {
	side string
	at   int
	tab  int
}

// paneTab is one tab of a pane's heading: the view's name in small capitals,
// the one in front lit, and a line where a tab dragged onto it would land.
func (st *State) paneTab(c *myui.Context, side string, p pane, at, tab, view int) {
	t := c.Theme()
	on := tab == p.Active
	el := myui.Row(c).Height(RowItem).Shrink(0).Padding(0, 8).Radius(RadiusControl).Gap(6).
		AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(panelLabel(view))
	switch {
	case on:
		el.Background(t.Background)
	case el.Hovered():
		el.Background(t.SurfaceHover)
	}
	ink := t.TextMuted
	if on {
		ink = t.Text
	}
	el.Children(func() {
		myui.Text(c, strings.ToUpper(panelLabel(view))).FontSize(11).Bold().TextColor(ink).SingleLine()
	})
	if on {
		// The tab in front carries the accent line, since its own background
		// is the heading's in this theme.
		el.DrawOver(func(pt *myui.Painter, r myui.Rect) {
			pt.Fill(myui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, t.Accent, 0)
		})
	}
	if at < 0 {
		return
	}
	el.Drag(paneTabDrag{side: side, at: at, tab: tab})
	if d, ok := myui.DragOver[paneTabDrag](el); ok && d.side == side && d.at == at && d.tab != tab {
		el.DrawOver(func(pt *myui.Painter, r myui.Rect) {
			pt.Fill(myui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, t.Accent, 0)
		})
	}
	if d, ok := myui.Drop[paneTabDrag](el); ok && d.side == side && d.at == at && d.tab != tab {
		st.Act.Do(func() { st.moveTab(side, at, d.tab, tab) })
		return
	}
	if el.Clicked() {
		st.Act.Do(func() { st.showFront(side, at, tab) })
	}
}

// viewActions are the buttons a view asks for on the right of its heading.
func (st *State) viewActions(c *myui.Context, view int) {
	switch view {
	case ViewHosts:
		iconButton(c, iconAdd, T("New connection…"), false).OnClick(func() {
			st.Act.Do(st.Act.OpenForm)
		})
	case ViewFiles:
		if st.Active() != nil && !st.Files.SFTPFailed {
			iconButton(c, iconSearch, T("Search in files"), false).OnClick(func() {
				st.Act.Do(st.Act.OpenSearch)
			})
		}
	}
}

// paneGear is the menu that changes the pane: split it in two, switch the tab
// in front to another view, or move the whole pane to the other side
// (ADR-27, ADR-28).
func (st *State) paneGear(c *myui.Context, side string, p pane, at int) {
	front := p.view()
	iconButton(c, iconSettings, T("Panel options"), false).Menu(func(m *myui.Menu) {
		if at >= 0 {
			if m.Item(T("Split the pane")).Chosen() {
				st.Act.Do(func() { st.splitPane(side, at) })
			}
			m.Separator()
		}
		m.Submenu(T("Switch panel"), func(s *myui.Menu) {
			for view := range panelLabels {
				if s.Item(panelLabel(view)).Radio(view == front).Disabled(front < 0).Chosen() {
					st.Act.Do(func() { st.switchPanel(front, view) })
				}
			}
		})
		if at < 0 {
			return
		}
		m.Submenu(T("Move to"), func(s *myui.Menu) {
			for _, d := range panelDocks {
				d := d
				if s.Item(T(d.label)).Radio(side == d.key).Chosen() {
					st.Act.Do(func() { st.movePane(side, at, d.key) })
				}
			}
		})
	})
}

// blankPane is the box a split leaves: a note, and a menu that lists what can
// go in it (ADR-28).
func (st *State) blankPane(c *myui.Context, side string, at int) {
	t := c.Theme()
	myui.Column(c).Grow(1).FillWidth().Gap(6).AlignItems(myui.Center).Justify(myui.Center).
		Children(func() {
			myui.Text(c, T("An empty pane")).FontSize(12).TextColor(t.TextMuted)
			b := myui.Row(c).Padding(4, 8).Radius(RadiusControl).Gap(6).AlignItems(myui.Center).
				Cursor(myui.CursorPointer)
			if b.Hovered() {
				b.Background(t.SurfaceHover)
			}
			b.Children(func() {
				myui.Icon(c, iconAdd.svg).Size(12, 12).TextColor(t.TextMuted)
				myui.Text(c, T("Add a panel")).FontSize(12).TextColor(t.TextMuted)
			})
			b.Menu(func(m *myui.Menu) {
				for view := range panelLabels {
					if m.Item(panelLabel(view)).Chosen() {
						st.Act.Do(func() { st.putInPanel(side, at, view) })
					}
				}
			})
		})
}

// openedExtra is what a view wants as it opens: the files list the folder of
// the session in front, and the history is read again.
func (st *State) openedExtra(view int) {
	switch view {
	case ViewFiles:
		st.Act.OpenPath(st.Files.Path)
	case ViewHistory:
		st.Act.RefreshHistory()
	}
}

// panelFooter is the line under a view: how many things it lists and, for
// the files, how much they weigh. NyaTerm has no status bar for this and
// puts the counts in each panel instead.
func (st *State) panelFooter(c *myui.Context, view int) {
	if view == ViewFiles && (st.Active() == nil || st.Files.Loading || st.Files.Searching || st.Files.Err != "" || st.Files.SFTPFailed) {
		return
	}
	t := c.Theme()
	note := st.panelStat(view)
	myui.Row(c).Height(RowItem).Shrink(0).Padding(0, 12).Gap(6).AlignItems(myui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
		myui.Text(c, note).FontSize(11).TextColor(t.TextMuted).SingleLine()
	})
}

// panelStat is what the footer of a view says.
func (st *State) panelStat(view int) string {
	said := func(n int, one string) string {
		if n == 1 {
			return T(one)
		}
		return fmt.Sprintf(T("%d items"), n)
	}
	switch view {
	case ViewSessions:
		return said(len(st.All()), "1 session")
	case ViewFiles:
		// A search's results are what the rows show, so they are what the
		// foot counts; and where a row is chosen, the foot says which of
		// them it is (WindTerm's 1/13), which is the one number a list
		// scrolled by hand cannot tell you.
		entries := st.Files.Entries
		if st.Files.Results != nil {
			entries = st.Files.Results
		}
		line := said(len(entries), "1 entry") + " · " + humanSize(listedSize(entries))
		if n := len(entries); n > 0 && st.Files.Selected >= 0 && st.Files.Selected < n {
			line += fmt.Sprintf(" · %d/%d", st.Files.Selected+1, n)
		}
		return line
	case ViewSnippets:
		return said(len(st.Snippets), "1 snippet")
	case ViewTriggers:
		return said(len(st.Triggers), "1 trigger")
	case ViewHistory:
		return said(len(st.History), "1 line")
	case ViewTransfers:
		return said(len(st.Transfers), "1 transfer") + transferSpeed(st.Transfers)
	}
	return said(len(st.Hosts), "1 host")
}

// panelBody is the view under the heading: the ones with a bar of their own,
// or the host tree with its filter and menus.
func (st *State) panelBody(c *myui.Context, view int) {
	switch view {
	case ViewFiles:
		st.filesView(c)
		return
	case ViewSnippets:
		st.snippetsView(c)
		return
	case ViewTriggers:
		st.triggersView(c)
		return
	case ViewHistory:
		st.historyView(c)
		return
	case ViewTransfers:
		st.transferView(c)
		return
	}
	myui.Row(c).Padding(8, 10, 8, 12).Gap(4).Shrink(0).AlignItems(myui.Center).Children(func() {
		myui.SearchField(c, &st.Query).Placeholder(T("Filter…")).Grow(1).MinWidth(0)
		st.panelMenus(c, view)
	})
	myui.Scroll(c).Grow(1).ContextMenu(func(m *myui.Menu) {
		if m.Item(T("New session (N)")).Chosen() {
			st.Act.Do(st.Act.OpenForm)
		}
	}).Children(func() {
		myui.Column(c).Gap(1).Padding(0, 8, 8, 10).Children(func() {
			if view == ViewSessions {
				st.sessionList(c)
				return
			}
			st.hostTree(c)
		})
	})
}

// panelMenus is the panel's sort button.
func (st *State) panelMenus(c *myui.Context, view int) {
	sort := iconButton(c, iconSort, T("Sort"), false)
	sort.Menu(func(m *myui.Menu) {
		if m.Item(T("By name")).Checked(st.SortBy == "name").Chosen() {
			st.Act.Do(func() { st.SortBy = "name" })
		}
		if m.Item(T("By address")).Checked(st.SortBy == "addr").Chosen() {
			st.Act.Do(func() { st.SortBy = "addr" })
		}
		m.Separator()
		if m.Item(st.closeAllLabel()).Chosen() {
			st.Act.Do(st.Act.CloseAll)
		}
	})
}

// panelDocks are the docks the panel can sit on.
var panelDocks = []struct{ key, label string }{
	{"left", "Left"},
	{"right", "Right"},
	{"bottom", "Bottom"},
}

// panelNote is what the panel says when it has nothing to list.
func (st *State) panelNote(c *myui.Context, text string) {
	t := c.Theme()
	myui.Text(c, text).FontSize(12).TextColor(t.TextMuted).Padding(12, 8).SingleLine()
}
