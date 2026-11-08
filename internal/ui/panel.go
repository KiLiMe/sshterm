// panel.go is the right side of the window: the saved connections, in
// their groups, or the tabs open, filtered by its search field.
package ui

import (
	myui "github.com/egoist/mygo/ui"
	"strconv"
	"strings"

	"sshterm/internal/store"
)

// What the panel lists.
const (
	ViewHosts = iota
	ViewSessions
	ViewFiles
	ViewSnippets
	ViewTriggers
	ViewHistory
	// panelViewCount is how many views there are, the length of RailOff.
	panelViewCount
)

// panel is the saved connections or the sessions, and the field that
// filters them.
func (st *State) panel(c *myui.Context) {
	if !st.PanelOpen {
		return
	}
	t := c.Theme()
	title, n := st.panelTitle()
	myui.Column(c).Key("panel").Width(272).FillHeight().Shrink(0).Background(t.Surface).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		myui.Row(c).Padding(12, 12, 2, 14).Shrink(0).Gap(6).AlignItems(myui.Center).Children(func() {
			myui.Text(c, strings.ToUpper(title)).FontSize(10).Bold().TextColor(t.TextMuted).
				Grow(1).SingleLine()
			myui.Text(c, strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
		})
		st.panelBody(c)
	})
}

// panelTitle is the heading of the view on show, and how many things it has.
func (st *State) panelTitle() (string, int) {
	switch st.PanelView {
	case ViewSessions:
		return T("Sessions"), len(st.All())
	case ViewFiles:
		return T("Files"), len(st.Files.Entries)
	case ViewSnippets:
		return T("Snippets"), len(st.Snippets)
	case ViewTriggers:
		return T("Triggers"), len(st.Triggers)
	case ViewHistory:
		return T("History"), len(st.History)
	}
	return T("Saved connections"), len(st.Hosts)
}

// panelBody is the view under the heading: the ones with a bar of their own,
// or the host tree with its filter and menus.
func (st *State) panelBody(c *myui.Context) {
	switch st.PanelView {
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
	}
	myui.Row(c).Padding(0, 10, 8, 12).Gap(2).Shrink(0).AlignItems(myui.Center).Children(func() {
		myui.SearchField(c, &st.Query).Placeholder(T("Filter…")).Grow(1).MinWidth(0)
		st.panelMenus(c)
	})
	myui.Scroll(c).Grow(1).ContextMenu(func(m *myui.Menu) {
		if m.Item(T("New session (N)")).Chosen() {
			st.Act.Do(st.Act.OpenForm)
		}
	}).Children(func() {
		myui.Column(c).Gap(1).Padding(0, 8, 8, 10).Children(func() {
			if st.PanelView == ViewSessions {
				st.sessionList(c)
				return
			}
			st.hostTree(c)
		})
	})
}

// panelMenus is the panel's sort and more buttons.
func (st *State) panelMenus(c *myui.Context) {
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
			for _, d := range panelDocks {
				d := d
				if s.Item(T(d.label)).Radio(st.PanelDock == d.key).Chosen() {
					st.Act.Do(func() {
						st.PanelDock = d.key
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

// panelDocks are the places the panel can sit, as the move-to menu lists
// them: the whole height of a side, or half of one.
var panelDocks = []struct{ key, label string }{
	{"left-top", "Left top"},
	{"left-bottom", "Left bottom"},
	{"left", "Left"},
	{"right-top", "Right top"},
	{"right-bottom", "Right bottom"},
	{"right", "Right"},
}

// hostTree is the local shells and the saved hosts, in their groups, the
// ungrouped ones last.
func (st *State) hostTree(c *myui.Context) {
	if st.shellsMatch() {
		st.shellGroup(c)
	}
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

// shellsMatch is whether the filter lets the local shells through.
func (st *State) shellsMatch() bool {
	q := strings.ToLower(strings.TrimSpace(st.Query))
	if q == "" {
		return true
	}
	return strings.Contains("shell", q) || strings.Contains("local", q) ||
		strings.Contains("cmd", q) || strings.Contains("powershell", q) ||
		strings.Contains(strings.ToLower(T("Shell sessions")), q) ||
		strings.Contains(strings.ToLower(T("Local shell")), q)
}

// shells are the local shells the panel offers beside the local terminal:
// the shell the local terminal runs is not listed twice.
var shells = []string{"cmd", "powershell"}

// shellGroup is the local shells, above the saved hosts.
func (st *State) shellGroup(c *myui.Context) {
	t := c.Theme()
	open := !st.Collapsed["shells"]
	row := myui.Row(c).Key("group:shells").Height(28).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(myui.Center).Cursor(myui.CursorPointer)
	if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		myui.Icon(c, pick(open, iconDown, iconRight).svg).Size(14, 14).TextColor(t.TextMuted)
		myui.Icon(c, pick(open, iconFolderOn, iconFolder).svg).Size(14, 14).TextColor(t.Accent)
		myui.Text(c, T("Shell sessions")).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
	})
	if row.Clicked() {
		st.Act.Do(func() { st.Collapsed["shells"] = open })
	}
	// The group's menu, the same shape every group's has: a new connection in
	// it, and dissolving it, which the built-in ones cannot.
	row.ContextMenu(func(m *myui.Menu) {
		if m.Item(T("New connection here")).Chosen() {
			st.Act.Do(func() { st.Act.NewHostOfKind(TabShell) })
		}
		m.Separator()
		m.Item(T("Ungroup")).Disabled(true)
	})
	if !open {
		return
	}
	st.localRow(c)
	for _, s := range shells {
		if s == st.LocalShell {
			// The local terminal already runs this one.
			continue
		}
		st.shellRow(c, s)
	}
}

// clearSelected lets the pressed shade of a click go once the pointer leaves
// the row, so a single click leaves no marker behind.
func (st *State) clearSelected(id string, row myui.Element) {
	if st.Selected == id && !row.Hovered() {
		st.Selected = ""
	}
}

// localRow is the local terminal: the shell the window runs when no shell
// is named, with the program it runs beside it. A click chooses the row; a
// double click opens a terminal in a new tab.
func (st *State) localRow(c *myui.Context) {
	t := c.Theme()
	n := st.Count(store.LocalID)
	row := myui.Row(c).Key(store.LocalID).Height(28).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(myui.Center).PaddingStart(26).Cursor(myui.CursorPointer)
	st.clearSelected(store.LocalID, row)
	switch {
	case st.activeID() == store.LocalID:
		row.Background(t.Selection)
	case st.Selected == store.LocalID:
		row.Background(t.SurfacePressed)
	case row.Hovered():
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		myui.Icon(c, iconTerminal.svg).Size(14, 14).TextColor(t.TextMuted)
		myui.Text(c, T("Local shell")).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
		if st.LocalShell != "" {
			myui.Text(c, st.LocalShell).FontSize(10).TextColor(t.TextMuted)
		}
		if n > 1 {
			myui.Text(c, "×"+strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
		}
	})
	switch {
	case row.DoubleClicked():
		st.Act.Do(func() {
			st.Selected = store.LocalID
			st.Act.OpenNew(store.LocalID)
		})
	case row.Clicked():
		st.Act.Do(func() { st.Selected = store.LocalID })
	}
	// A row always brings its own menu: the panel's (New session)
	// belongs to the space below the rows, not to a row one right clicks.
	row.ContextMenu(func(m *myui.Menu) {
		st.rowMenu(m, rowActions{
			open:   st.Act.OpenLocal,
			newTab: st.Act.OpenLocalNew,
			edit:   st.Act.OpenSessionSettings,
		})
	})
}

// shellRow is one local shell: a click chooses it, a double click opens a
// tab of it.
func (st *State) shellRow(c *myui.Context, shell string) {
	t := c.Theme()
	id := store.ShellID(shell, false)
	n := st.Count(id)
	row := myui.Row(c).Key(id).Height(28).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(myui.Center).PaddingStart(26).Cursor(myui.CursorPointer)
	st.clearSelected(id, row)
	switch {
	case st.activeID() == id:
		row.Background(t.Selection)
	case st.Selected == id:
		row.Background(t.SurfacePressed)
	case row.Hovered():
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		if shell == "powershell" {
			// The blue mark the shell's own icon has.
			myui.Box(c).Size(14, 14).Shrink(0).Radius(2).Background(t.Accent).
				AlignItems(myui.Center).Justify(myui.Center).Children(func() {
				myui.Text(c, "PS").FontSize(7).Bold().TextColor(t.AccentText)
			})
		} else {
			myui.Icon(c, iconTerminal.svg).Size(14, 14).TextColor(t.TextMuted)
		}
		myui.Text(c, shell).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
		if n > 1 {
			myui.Text(c, "×"+strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
		}
	})
	switch {
	case row.DoubleClicked():
		st.Act.Do(func() {
			st.Selected = id
			st.Act.OpenNew(id)
		})
	case row.Clicked():
		st.Act.Do(func() { st.Selected = id })
	}
	row.ContextMenu(func(m *myui.Menu) {
		st.rowMenu(m, rowActions{
			open:   func() { st.Act.OpenShell(shell, false) },
			newTab: func() { st.Act.OpenShellNew(shell) },
		})
	})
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
				g := g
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
		s := s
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
