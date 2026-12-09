package ui

// hosttree.go: the sidebar's content when the panel lists connections.
// The saved hosts in their groups, the row each one draws (hostRow, hostIcon,
// hostProtoTag) and the menu its right click opens (rowMenu, hostMenu).
// panel.go owns the frame around this list and calls hostTree; the commands a row
// runs are the window's own, asked through State.Act (actions.go), so nothing here
// dials or saves. A new row command is read and changed in this file alone.

import (
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// What the panel lists.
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
	row := myui.Row(c).Key("group:"+key).Height(RowList).Shrink(0).Padding(0, 8).Gap(6).
		Radius(RadiusControl).AlignItems(myui.Center).Cursor(myui.CursorPointer)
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
	row := myui.Row(c).Key("host:"+h.ID()).Height(RowList).Shrink(0).Padding(0, 8).Gap(6).
		Radius(RadiusControl).AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(h.ID())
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
		myui.Icon(c, hostIcon(h).svg).Size(14, 14).TextColor(t.Accent)
		myui.Text(c, h.Label()).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
		if n > 1 {
			myui.Text(c, "×"+strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
		} else if tag := hostProtoTag(h); tag != "" {
			myui.Box(c).Padding(1, 6).Radius(RadiusControl).Background(t.Background).
				BorderWidth(1).BorderColor(t.Border).Shrink(0).Children(func() {
				myui.Text(c, tag).FontSize(10).TextColor(t.TextMuted)
			})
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

// hostIcon picks the icon matching a saved host's protocol.
func hostIcon(h host) *icon {
	switch h.Protocol {
	case "shell":
		return iconShell
	case "serial":
		return iconSerial
	case "telnet", "tcp":
		return iconGlobe
	default:
		return iconHost
	}
}

func hostProtoTag(h host) string {
	switch h.Protocol {
	case "shell":
		return "Shell"
	case "serial":
		return "Serial"
	case "telnet":
		return "Telnet"
	case "tcp":
		return "TCP"
	case "sftp":
		return "SFTP"
	default:
		return "SSH"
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
