// panel.go is the right side of the window: the saved connections, in
// their groups, or the tabs open, filtered by its search field.
package ui

import (
	"fmt"
	"strconv"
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
	// it has no button of its own until a copy starts, so the rail stays
	// short until there is something to watch.
	ViewTransfers
	// panelViewCount is how many views there are, the length of RailOff.
	panelViewCount
)

// panel is one view of a dock: its heading, what it lists, and the line of
// counts under it. The carry says whether the view is stacked under another
// one, which is what the 1px line above it parts it from.
func (st *State) panel(c *myui.Context, view int, side string, stacked bool) {
	t := c.Theme()
	box := myui.Column(c).Key("panel-" + side + "-" + ViewName(view)).FillHeight().MinHeight(48).
		Background(t.Surface)
	if stacked {
		box.BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	}
	box.Children(func() {
		st.panelHeader(c, view)
		st.panelBody(c, view)
		st.panelFooter(c, view)
	})
}

// panelInfo is what the heading and the footer of a view say: its name, what
// the footer calls a single thing, how many there are, and what the footer
// adds after the count.
type panelInfo struct {
	title string
	one   string
	count int
	extra string
}

// panelOf is the panelInfo of one view. It is the one table of the views, so
// a new view is named here once and both its heading and its footer follow.
func (st *State) panelOf(view int) panelInfo {
	switch view {
	case ViewSessions:
		return panelInfo{T("Sessions"), "1 session", len(st.All()), ""}
	case ViewFiles:
		return panelInfo{T("Files"), "1 entry", len(st.Files.Entries),
			" · " + humanSize(listedSize(st.Files.Entries))}
	case ViewSnippets:
		return panelInfo{T("Snippets"), "1 snippet", len(st.Snippets), ""}
	case ViewTriggers:
		return panelInfo{T("Triggers"), "1 trigger", len(st.Triggers), ""}
	case ViewHistory:
		return panelInfo{T("History"), "1 line", len(st.History), ""}
	case ViewTransfers:
		return panelInfo{T("Transfers"), "1 transfer", len(st.Transfers), transferSpeed(st.Transfers)}
	}
	return panelInfo{T("Saved connections"), "1 host", len(st.Hosts), ""}
}

// panelHeader is the line over a view: its name in small capitals, how many
// things it has, and its own actions on the right.
func (st *State) panelHeader(c *myui.Context, view int) {
	t := c.Theme()
	info := st.panelOf(view)
	myui.Row(c).Padding(3, 12, 3, 12).MinHeight(36).Shrink(0).Gap(6).AlignItems(myui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		myui.Text(c, strings.ToUpper(info.title)).FontSize(11).Bold().TextColor(t.TextMuted).
			Grow(1).SingleLine()
		myui.Text(c, strconv.Itoa(info.count)).FontSize(11).TextColor(t.TextMuted)
		if view == ViewFiles {
			iconButton(c, iconSearch, T("Search in files"), false).OnClick(func() {
				st.Act.Do(st.Act.OpenSearch)
			})
		}
		iconButton(c, iconMore, T("More"), false).Menu(func(m *myui.Menu) {
			m.Submenu(T("Move to"), func(s *myui.Menu) {
				for _, d := range dockSides {
					if s.Item(T(d.label)).Radio(st.dockOf(view) == d.key).Chosen() {
						st.Act.Do(func() {
							st.setRailSide(view, d.key)
							st.rememberChrome()
						})
					}
				}
			})
			if m.Item(fmt.Sprintf(T(`Hide "%s"`), info.title)).Chosen() {
				st.Act.Do(func() { st.railCloses(view) })
			}
		})
	})
}

// panelFooter is the line under a view: how many things it lists and, for
// the files, how much they weigh. NyaTerm has no status bar for this and
// puts the counts in each panel instead.
func (st *State) panelFooter(c *myui.Context, view int) {
	t := c.Theme()
	note := st.panelStat(view)
	myui.Row(c).Height(26).Shrink(0).Padding(0, 12).Gap(6).AlignItems(myui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
		myui.Text(c, note).FontSize(11).TextColor(t.TextMuted).SingleLine()
	})
}

// panelStat is what the footer of a view says: how many things it lists,
// then what the view adds to that, the bytes of the files or the speed of
// the transfers.
func (st *State) panelStat(view int) string {
	info := st.panelOf(view)
	if info.count == 1 {
		return T(info.one) + info.extra
	}
	return fmt.Sprintf(T("%d items"), info.count) + info.extra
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
	myui.Row(c).Padding(0, 10, 8, 12).Gap(2).Shrink(0).AlignItems(myui.Center).Children(func() {
		myui.SearchField(c, &st.Query).Placeholder(T("Filter…")).Grow(1).MinWidth(0)
		st.panelMenus(c, view)
	})
	myui.Scroll(c).Grow(1).ContextMenu(func(m *myui.Menu) {
		if m.Item(T("New session (N)")).Chosen() {
			st.Act.Do(st.Act.OpenForm)
		}
		if m.Item(T("Import from ~/.ssh/config")).Chosen() {
			st.Act.Do(st.Act.ImportSSH)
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

// panelMenus is the panel's sort and more buttons.
func (st *State) panelMenus(c *myui.Context, view int) {
	if add := iconButton(c, iconAdd, T("New connection…"), false); add.Clicked() {
		st.Act.Do(st.Act.OpenForm)
	}
	sort := iconButton(c, iconSort, T("Sort"), false)
	sort.Menu(func(m *myui.Menu) {
		if m.Item(T("By name")).Checked(st.SortBy == "name").Chosen() {
			st.Act.Do(func() { st.SortBy = "name" })
		}
		if m.Item(T("By address")).Checked(st.SortBy == "addr").Chosen() {
			st.Act.Do(func() { st.SortBy = "addr" })
		}
	})
	more := iconButton(c, iconMore, T("More"), false)
	more.Menu(func(m *myui.Menu) {
		m.Submenu(T("Move to"), func(s *myui.Menu) {
			for _, d := range dockSides {
				if s.Item(T(d.label)).Radio(st.dockOf(view) == d.key).Chosen() {
					st.Act.Do(func() {
						// setRailSide moves the dock with the button.
						st.setRailSide(view, d.key)
						st.rememberChrome()
					})
				}
			}
		})
		m.Separator()
		if m.Item(T("Edit hosts…")).Chosen() {
			st.Act.Do(st.Act.OpenManage)
		}
		if m.Item(T("Settings…")).Chosen() {
			st.Act.Do(st.Act.OpenSettings)
		}
		m.Separator()
		if m.Item(T("Close all tabs")).Chosen() {
			st.Act.Do(st.Act.CloseAll)
		}
	})
}

// hostTree is the saved hosts, in their groups, the ungrouped ones last.
// The local terminals are hosts too, written once by seedShellHosts, so a
// group of the window's own -- one no menu could rename or dissolve -- is
// not drawn above them.
func (st *State) hostTree(c *myui.Context) {
	list := st.HostsIn()
	if len(list) == 0 {
		st.panelNote(c, T("No hosts yet. Add one with +."))
		return
	}
	tree := groupTree(list)
	// groupRows draws every group with the hosts inside it, the root among
	// them: the loose ones are drawn below, under a row of their own, so the
	// root has none left to draw twice (it was drawn twice).
	loose := tree.Hosts
	tree.Hosts = nil
	st.groupRows(c, tree, 0)
	if len(loose) == 0 {
		return
	}
	if len(tree.Kids) > 0 {
		st.groupRow(c, "", T("Ungrouped"), len(loose), 0)
		if st.Collapsed[""] {
			return
		}
	}
	for _, h := range loose {
		depth := 0
		if len(tree.Kids) > 0 {
			depth = 1
		}
		st.hostRow(c, h, depth)
	}
}

// groupRows draws a level of the session tree: the groups below it, each
// folded away when it is collapsed, then the hosts saved in it.
func (st *State) groupRows(c *myui.Context, n *groupNode, depth int) {
	for _, k := range n.Kids {
		st.groupRow(c, k.Key, k.Label, k.Count(), depth)
		if st.Collapsed[k.Key] {
			continue
		}
		st.groupRows(c, k, depth+1)
	}
	for _, h := range n.Hosts {
		st.hostRow(c, h, depth+1)
	}
}

// groupRow is a group's line, which folds its hosts.
func (st *State) groupRow(c *myui.Context, key, label string, n, depth int) {
	t := c.Theme()
	open := !st.Collapsed[key]
	row := myui.Row(c).Key("group:"+key).Height(28).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(myui.Center).Cursor(myui.CursorPointer)
	if depth > 0 {
		row.PaddingStart(float32(8 + 14*depth))
	}
	if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		myui.Icon(c, pick(open, iconDown, iconRight).svg).Size(14, 14).TextColor(t.TextMuted)
		myui.Icon(c, pick(open, iconFolderOn, iconFolder).svg).Size(14, 14).TextColor(t.Accent)
		myui.Text(c, label).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
		myui.Text(c, strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
	})
	// Every group's menu has the same two items; a group the window made
	// itself cannot be dissolved, so that item is grayed out instead of gone.
	builtin := key == ""
	row.ContextMenu(func(m *myui.Menu) {
		if m.Item(T("New connection here")).Chosen() {
			st.Act.Do(func() { st.Act.NewHostInGroup(key) })
		}
		m.Separator()
		if m.Item(T("Ungroup")).Disabled(builtin).Chosen() {
			st.Act.Do(func() { st.Act.Ungroup(key) })
		}
	})
	if row.Clicked() {
		st.Act.Do(func() { st.Collapsed[key] = open })
	}
}

// clearSelected lets the pressed shade of a click go once the pointer leaves
// the row, so a single click leaves no marker behind.
func (st *State) clearSelected(id string, row myui.Element) {
	if st.Selected == id && !row.Hovered() {
		st.Selected = ""
	}
}

// hostRow is one saved host: a click chooses it, a double click opens
// another login, the right button edits it.
func (st *State) hostRow(c *myui.Context, h host, depth int) {
	t := c.Theme()
	n := st.Count(h.ID())
	row := myui.Row(c).Key("host:"+h.ID()).Height(28).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(h.ID())
	if depth > 0 {
		row.PaddingStart(float32(8 + 14*depth + 4))
	}
	st.clearSelected(h.ID(), row)
	switch {
	case st.activeID() == h.ID():
		row.Background(t.Selection)
	case st.Selected == h.ID():
		row.Background(t.SurfacePressed)
	case row.Hovered():
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		myui.Icon(c, iconHost.svg).Size(14, 14).TextColor(t.Accent)
		myui.Text(c, h.Label()).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
		if n > 1 {
			myui.Text(c, "×"+strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
		}
	})
	row.ContextMenu(func(m *myui.Menu) { st.hostMenu(m, h) })
	switch {
	case row.DoubleClicked():
		st.Act.Do(func() {
			st.Selected = h.ID()
			st.Act.ConnectNew(h, "")
		})
	case row.Clicked():
		st.Act.Do(func() { st.Selected = h.ID() })
	}
}

// hostMenu is the menu of one host of the panel: open it, open another tab
// of it, edit it, move it into another group, or delete it.
func (st *State) hostMenu(m *myui.Menu, h host) {
	a := rowActions{
		open: func() {
			if !st.Act.Show(h.ID()) {
				st.Act.Connect(h, "")
			}
		},
		newTab: func() { st.Act.ConnectNew(h, "") },
	}
	if i := st.Act.HostIndex(h.ID()); i >= 0 {
		a.edit = func() { st.Act.EditHost(i) }
		a.remove = func() { st.Act.DeleteHost(i) }
		id, was := h.ID(), h.Group
		a.moveTo = func(s *myui.Menu) {
			for _, g := range GroupChoices(st.Hosts) {
				if s.Item(g).Radio(strings.EqualFold(g, was)).Chosen() {
					st.Act.Do(func() { st.Act.MoveHost(id, g) })
				}
			}
			if was != "" {
				s.Separator()
				if s.Item(T("Ungrouped")).Chosen() {
					st.Act.Do(func() { st.Act.MoveHost(id, "") })
				}
			}
		}
	}
	st.rowMenu(m, a)
}

// rowActions is what a row's menu can do; a nil one is shown grayed out, so
// every row's menu is the same five items in the same order.
type rowActions struct {
	open   func()
	newTab func()
	edit   func()
	moveTo func(m *myui.Menu)
	remove func()
}

// rowMenu is the menu of every row of the panel: open, another tab, edit,
// move to a group, delete. What a row cannot do is grayed out rather than
// gone, so the menu does not change shape from row to row.
func (st *State) rowMenu(m *myui.Menu, a rowActions) {
	chose := func(it *myui.MenuItem, fn func()) {
		if it.Disabled(fn == nil).Chosen() {
			st.Act.Do(fn)
		}
	}
	chose(m.Item(T("Open")), a.open)
	chose(m.Item(T("New tab")), a.newTab)
	chose(m.Item(T("Edit…")), a.edit)
	if a.moveTo != nil {
		m.Submenu(T("Move to"), a.moveTo)
	} else {
		m.Submenu(T("Move to"), func(s *myui.Menu) {
			s.Item(T("Ungrouped")).Disabled(true)
		}).Disabled(true)
	}
	m.Separator()
	chose(m.Item(T("Delete")), a.remove)
}

// sessionList is the tabs open, pane by pane.
func (st *State) sessionList(c *myui.Context) {
	t := c.Theme()
	list := st.All()
	if len(list) == 0 {
		st.panelNote(c, T("No sessions open."))
		return
	}
	for _, s := range list {
		pi, ti := st.Find(s.Key())
		sel := pi == st.Tabs.Focus && st.PaneAt(pi).Current == ti
		row := myui.Row(c).Key("tab:"+s.Key()).Height(30).Shrink(0).Padding(0, 8).Gap(6).
			Radius(6).AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(s.Addr())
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

// panelNote is what the panel says when it has nothing to list.
func (st *State) panelNote(c *myui.Context, text string) {
	t := c.Theme()
	myui.Text(c, text).FontSize(12).TextColor(t.TextMuted).Padding(12, 8).SingleLine()
}

// listedSize is what the files of a listing weigh together, for the line
// under the file view.
func listedSize(entries []FileEntry) int64 {
	var n int64
	for _, e := range entries {
		n += e.Size
	}
	return n
}
