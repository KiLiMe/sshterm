package main

import (
	"strconv"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

// view is the window: the sidebar of hosts, the tabs of sessions, and the
// dialog a click or a connection opens.
func (a *app) view(c *ui.Context) {
	a.dark = c.Theme().Dark
	// The sidebar shows the tab in front, unless a click on it is waiting
	// to be acted on (sel differs from handled then).
	if a.sel == a.handled {
		if s := a.active(); s != nil {
			a.sel = s.id()
			a.handled = a.sel
		}
	}
	ui.Row(c).Fill().AlignItems(ui.Start).Children(func() {
		a.sidebar(c)
		ui.Column(c).Fill().Children(func() {
			a.bar(c)
			a.content(c)
			a.statusBar(c)
		})
	})
	if a.adding {
		a.dialog(c)
	}
	if a.managing {
		a.manageDialog(c)
	}
	if a.settingsOpen {
		a.settingsDialog(c)
	}
	if a.ask != nil {
		a.askDialog(c)
	}
}

// sidebar lists the terminals, the saved hosts, and the ways to add one.
// A choice is acted on once: handled remembers the one done.
func (a *app) sidebar(c *ui.Context) {
	ui.Sidebar(c, &a.sel, func() {
		ui.SidebarSection(c, T("Terminals"), nil, func() {
			ui.SidebarItem(c, localID, nil, T("Local shell"))
		})
		if len(a.hosts) > 0 {
			ui.SidebarSection(c, T("Hosts"), nil, func() {
				for _, h := range a.hosts {
					ui.SidebarItem(c, h.id(), nil, h.label())
				}
			})
		}
		ui.SidebarSection(c, T("More"), nil, func() {
			ui.SidebarItem(c, "new", nil, T("New connection…"))
			if len(a.hosts) > 0 {
				ui.SidebarItem(c, "manage", nil, T("Edit hosts…"))
			}
			ui.SidebarItem(c, "settings", nil, T("Settings…"))
		})
	}).Width(220).FillHeight()
	if a.sel == a.handled {
		return
	}
	a.handled = a.sel
	switch a.sel {
	case "new":
		a.openForm()
	case "manage":
		a.managing = true
	case "settings":
		a.settingsOpen = true
	case localID:
		a.openLocal()
	default:
		for _, h := range a.hosts {
			if h.id() == a.sel {
				a.connect(h, "")
				return
			}
		}
	}
}

// bar is the tab strip and the two buttons beside it.
func (a *app) bar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(8).Gap(8).Shrink(0).AlignItems(ui.Center).Background(t.Background).Children(func() {
		if len(a.sessions) > 0 {
			if a.current >= len(a.sessions) {
				a.current = len(a.sessions) - 1
			}
			labels := make([]string, len(a.sessions))
			for i, s := range a.sessions {
				labels[i] = s.tabLabel()
			}
			ui.Tabs(c, &a.current, labels...).Grow(1).MinWidth(0)
		}
		ui.Row(c).Gap(4).Shrink(0).Children(func() {
			ui.Button(c, T("＋ New")).OnClick(a.openForm)
			if len(a.sessions) > 0 {
				ui.Button(c, T("Close")).OnClick(a.askClose)
			}
		})
	})
}

// content is the terminal of the session in front, or what to do without one.
func (a *app) content(c *ui.Context) {
	if s := a.active(); s != nil {
		a.syncTitle(s)
		a.trackSize(s)
		terminal.View(c, s.term).Fill().AutoFocus()
		return
	}
	a.syncTitle(nil)
	t := c.Theme()
	ui.Column(c).Fill().Center().Gap(6).Children(func() {
		ui.Text(c, T("No session open")).FontSize(16).Bold()
		ui.Text(c, T("Pick a host on the left, or add one with ＋ New.")).FontSize(12).TextColor(t.TextMuted)
	})
}

// trackSize asks for another frame when the terminal got a new size, so
// the status bar's count is the one on screen and not the one before the
// last layout.
func (a *app) trackSize(s *session) {
	cols, rows := s.term.Size()
	size := [2]int{cols, rows}
	if size == a.lastSize {
		return
	}
	a.lastSize = size
	a.invalidate()
}

// statusBar is the line along the bottom: where the session in front goes,
// what it is doing, and how big the terminal is.
func (a *app) statusBar(c *ui.Context) {
	t := c.Theme()
	where := T("No session")
	state := ""
	size := ""
	if s := a.active(); s != nil {
		where = s.addr()
		state = s.state()
		if cols, rows := s.term.Size(); cols > 0 && rows > 0 {
			size = strconv.Itoa(cols) + "×" + strconv.Itoa(rows)
		}
	}
	ui.Row(c).Padding(8).Gap(12).Shrink(0).AlignItems(ui.Center).
		Background(t.Surface).
		Children(func() {
			ui.Text(c, where).FontSize(11).TextColor(t.TextMuted)
			if state != "" {
				ui.Text(c, state).FontSize(11).TextColor(t.TextMuted)
			}
			ui.Row(c).Grow(1)
			if size != "" {
				ui.Text(c, size).FontSize(11).TextColor(t.TextMuted)
			}
		})
}
