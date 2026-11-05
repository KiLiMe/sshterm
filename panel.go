// panel.go is the right side of the window: the saved connections, in
// their groups, or the tabs open, filtered by its search field.
package main

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// What the panel lists.
const (
	viewHosts = iota
	viewSessions
)

// panel is the saved connections or the sessions, and the field that
// filters them.
func (a *app) panel(c *ui.Context) {
	if !a.panelOpen {
		return
	}
	t := c.Theme()
	title, n := T("Saved connections"), len(a.hosts)
	if a.panelView == viewSessions {
		title, n = T("Sessions"), len(a.all())
	}
	ui.Column(c).Key("panel").Width(272).FillHeight().Shrink(0).Background(t.Surface).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		ui.Row(c).Padding(12, 12, 2, 14).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, strings.ToUpper(title)).FontSize(10).Bold().TextColor(t.TextMuted).
				Grow(1).SingleLine()
			ui.Text(c, strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
		})
		ui.Row(c).Padding(0, 10, 8, 12).Gap(2).Shrink(0).AlignItems(ui.Center).Children(func() {
			ui.SearchField(c, &a.query).Placeholder(T("Filter…")).Grow(1).MinWidth(0)
			a.panelMenus(c)
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(1).Padding(0, 8, 8, 10).Children(func() {
				if a.panelView == viewSessions {
					a.sessionList(c)
					return
				}
				a.hostTree(c)
			})
		})
	})
}

// panelMenus is the panel's sort and more buttons.
func (a *app) panelMenus(c *ui.Context) {
	if add := iconButton(c, iconAdd, T("New connection…"), false); add.Clicked() {
		a.do(a.openForm)
	}
	sort := iconButton(c, iconSort, T("Sort"), false)
	sort.Menu(func(m *ui.Menu) {
		if m.Item(T("By name")).Checked(a.sortBy == "name").Chosen() {
			a.do(func() { a.sortBy = "name" })
		}
		if m.Item(T("By address")).Checked(a.sortBy == "addr").Chosen() {
			a.do(func() { a.sortBy = "addr" })
		}
	})
	more := iconButton(c, iconMore, T("More"), false)
	more.Menu(func(m *ui.Menu) {
		if m.Item(T("Edit hosts…")).Chosen() {
			a.do(func() { a.managing = true })
		}
		if m.Item(T("Settings…")).Chosen() {
			a.do(func() { a.settingsOpen = true })
		}
		m.Separator()
		if m.Item(T("Close all tabs")).Chosen() {
			a.do(a.closeAll)
		}
	})
}

// hostTree is the saved hosts, in their groups, the ungrouped ones last.
func (a *app) hostTree(c *ui.Context) {
	list := a.hostsIn()
	if len(list) == 0 {
		a.panelNote(c, T("No hosts yet. Add one with +."))
		return
	}
	names := groups(list)
	for _, g := range names {
		a.groupRow(c, g, g, len(hostsIn(list, g)))
		if a.collapsed[g] {
			continue
		}
		for _, h := range hostsIn(list, g) {
			a.hostRow(c, h, true)
		}
	}
	loose := hostsIn(list, "")
	if len(loose) == 0 {
		return
	}
	if len(names) > 0 {
		a.groupRow(c, "", T("Ungrouped"), len(loose))
		if a.collapsed[""] {
			return
		}
	}
	for _, h := range loose {
		a.hostRow(c, h, len(names) > 0)
	}
}

// hostsIn is the hosts of this list in group g.
func hostsIn(list []host, g string) []host {
	var out []host
	for _, h := range list {
		if h.Group == g {
			out = append(out, h)
		}
	}
	return out
}

// groupRow is a group's line, which folds its hosts.
func (a *app) groupRow(c *ui.Context, key, label string, n int) {
	t := c.Theme()
	open := !a.collapsed[key]
	row := ui.Row(c).Key("group:"+key).Height(28).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		ui.Icon(c, pick(open, iconDown, iconRight).svg).Size(14, 14).TextColor(t.TextMuted)
		ui.Icon(c, pick(open, iconFolderOn, iconFolder).svg).Size(14, 14).TextColor(t.Accent)
		ui.Text(c, label).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
		ui.Text(c, strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
	})
	if row.Clicked() {
		a.do(func() { a.collapsed[key] = open })
	}
}

// hostRow is one saved host: a click opens it, the right button edits it.
func (a *app) hostRow(c *ui.Context, h host, indent bool) {
	t := c.Theme()
	open := a.hasSession(h.id())
	row := ui.Row(c).Key("host:"+h.id()).Height(28).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).Tooltip(h.id())
	if indent {
		row.PaddingStart(26)
	}
	switch {
	case open:
		row.Background(t.Selection)
	case row.Hovered():
		row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		ui.Icon(c, iconHost.svg).Size(14, 14).TextColor(t.Accent)
		ui.Text(c, h.label()).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
	})
	row.Menu(func(m *ui.Menu) {
		if m.Item(T("Open")).Chosen() {
			a.do(func() {
				if !a.show(h.id()) {
					a.connect(h, "")
				}
			})
		}
		if i := a.hostIndex(h.id()); i >= 0 {
			if m.Item(T("Edit…")).Chosen() {
				a.do(func() { a.editHost(i) })
			}
			m.Separator()
			if m.Item(T("Delete")).Chosen() {
				a.do(func() { a.deleteHost(i) })
			}
		}
	})
	if row.Clicked() {
		a.do(func() {
			if !a.show(h.id()) {
				a.connect(h, "")
			}
		})
	}
}

// sessionList is the tabs open, pane by pane.
func (a *app) sessionList(c *ui.Context) {
	t := c.Theme()
	list := a.all()
	if len(list) == 0 {
		a.panelNote(c, T("No sessions open."))
		return
	}
	for _, s := range list {
		s := s
		pi, ti := a.findSession(s.id())
		sel := pi == a.focus && a.paneAt(pi).current == ti
		row := ui.Row(c).Key("tab:"+s.id()).Height(30).Shrink(0).Padding(0, 8).Gap(6).
			Radius(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).Tooltip(s.addr())
		switch {
		case sel:
			row.Background(t.Selection)
		case row.Hovered():
			row.Background(t.SurfaceHover)
		}
		row.Children(func() {
			ui.Icon(c, pick(sel, iconTermOn, iconTerminal).svg).Size(14, 14).TextColor(t.TextMuted)
			ui.Column(c).Grow(1).Gap(0).Children(func() {
				ui.Text(c, s.tabLabel()).FontSize(12).TextColor(t.Text).SingleLine()
				ui.Text(c, s.addr()).FontSize(10).TextColor(t.TextMuted).SingleLine()
			})
		})
		if row.Clicked() {
			a.do(func() {
				a.focus = pi
				a.paneAt(pi).current = ti
			})
		}
	}
}

// panelNote is what the panel says when it has nothing to list.
func (a *app) panelNote(c *ui.Context, text string) {
	t := c.Theme()
	ui.Text(c, text).FontSize(12).TextColor(t.TextMuted).Padding(12, 8).SingleLine()
}
