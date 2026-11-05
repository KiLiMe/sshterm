// view.go is the window: the title bar, the rail of views, the panes of
// terminals, the panel of saved connections, and the dialog a click opens.
package main

import (
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

// view builds a frame of the window.
func (a *app) view(c *ui.Context) {
	a.dark = c.Theme().Dark
	a.syncTitle(a.active())
	ui.Column(c).Fill().Children(func() {
		a.titleBar(c)
		ui.Row(c).Fill().Grow(1).AlignItems(ui.Stretch).Children(func() {
			a.rail(c)
			a.panesView(c)
			a.panel(c)
			a.actions(c)
		})
	})
	if a.menuOpen >= 0 {
		a.menuPopup(c)
	}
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
	if a.about {
		a.aboutDialog(c)
	}
	if a.giveBackFocus {
		// A menu closed: the keys go back to the terminal, unless a dialog
		// took them.
		a.giveBackFocus = false
		if a.hasTermFocus && a.dialogName() == "" {
			a.termFocus.Focus()
		}
	}
}

// panesView is the middle of the window: one pane, or two split, each
// with its own tabs.
func (a *app) panesView(c *ui.Context) {
	if len(a.panes) < 2 {
		a.paneView(c, 0)
		return
	}
	first := func() { a.paneView(c, 0) }
	second := func() { a.paneView(c, 1) }
	if a.sideBySide {
		ui.SplitPercent(c, &a.splitPct, first, second).Fill()
		return
	}
	ui.SplitVerticalPercent(c, &a.splitPct, first, second).Fill()
}

// paneView is one pane: its tabs, and the terminal of the tab in front.
func (a *app) paneView(c *ui.Context, i int) {
	p := a.paneAt(i)
	if p == nil {
		return
	}
	t := c.Theme()
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		a.tabStrip(c, i)
		s := p.at()
		if s == nil {
			a.emptyPane(c)
			return
		}
		a.trackSize(s)
		v := terminal.View(c, s.term).Fill()
		if i == a.focus {
			v.AutoFocus()
			a.termFocus, a.hasTermFocus = v, true
			return
		}
		if v.Focused() {
			// The pointer picked this pane's terminal, so the tabs and the
			// title bar follow it.
			a.focus = i
			a.invalidate()
		}
	})
}

// tabStrip is a pane's tabs and the button that adds one.
func (a *app) tabStrip(c *ui.Context, i int) {
	p := a.paneAt(i)
	t := c.Theme()
	ui.Row(c).Height(36).Shrink(0).FillWidth().Padding(6, 8, 0, 8).Gap(2).
		AlignItems(ui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		for j, s := range p.sessions {
			a.tab(c, i, j, s)
		}
		plus := ui.Box(c).Size(24, 24).Shrink(0).Radius(6).Cursor(ui.CursorPointer).
			AlignItems(ui.Center).Justify(ui.Center).Label(T("New connection…")).
			Tooltip(T("New connection…"))
		switch {
		case plus.Pressed():
			plus.Background(t.SurfacePressed)
		case plus.Hovered():
			plus.Background(t.SurfaceHover)
		}
		plus.Children(func() {
			ui.Icon(c, iconAdd.svg).Size(14, 14).TextColor(t.TextMuted)
		})
		if plus.Clicked() {
			a.do(a.openForm)
		}
		ui.Spacer(c)
	})
}

// tab is one tab of a pane, with the button that closes it.
func (a *app) tab(c *ui.Context, pi, ti int, s *session) {
	t := c.Theme()
	sel := pi == a.focus && ti == a.paneAt(pi).current
	tab := ui.Row(c).Key(s.id()).Height(26).Shrink(0).Padding(0, 6, 0, 10).Gap(6).
		Radius(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).Tooltip(s.addr())
	switch {
	case sel:
		tab.Background(t.Background).Border(1, t.Border)
	case tab.Hovered():
		tab.Background(t.SurfaceHover)
	}
	tab.Children(func() {
		ui.Icon(c, pick(sel, iconTermOn, iconTerminal).svg).Size(12, 12).TextColor(t.TextMuted)
		ui.Text(c, s.tabLabel()).FontSize(12).SingleLine().TextColor(t.Text)
		x := ui.Box(c).Size(16, 16).Shrink(0).Radius(4).Cursor(ui.CursorPointer).
			AlignItems(ui.Center).Justify(ui.Center).Label(T("Close")).Tooltip(T("Close"))
		if x.Hovered() {
			x.Background(t.SurfacePressed)
		}
		x.Children(func() {
			ui.Icon(c, iconClose.svg).Size(10, 10).TextColor(t.TextMuted)
		})
		if x.Clicked() {
			a.do(func() { a.closeTab(pi, ti) })
		}
	})
	if tab.Clicked() {
		a.do(func() {
			a.focus = pi
			a.paneAt(pi).current = ti
		})
	}
}

// emptyPane is a pane with no tab, telling how to open one.
func (a *app) emptyPane(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Gap(10).Children(func() {
		ui.Icon(c, iconTerminal.svg).Size(26, 26).TextColor(t.TextMuted)
		ui.Text(c, T("No session open")).FontSize(13).Bold().TextColor(t.Text)
		ui.Text(c, T("Pick a host in the panel, or add one with +.")).FontSize(12).TextColor(t.TextMuted)
		ui.Button(c, T("New connection…")).OnClick(a.openForm)
	})
}
