// rail.go is the two rails of the window: the left one picks what the
// panel shows and opens sessions, the right one acts on the terminal.
package main

import (
	"github.com/egoist/mygo/ui"
)

// pick is the icon to draw for a state: the filled one while it shows.
func pick(on bool, yes, no *icon) *icon {
	if on {
		return yes
	}
	return no
}

// railButton is one icon of a rail, which runs fn when clicked.
func railButton(c *ui.Context, ic *icon, label string, on bool, fn func()) {
	b := iconButton(c, ic, label, on)
	if b.Clicked() {
		fn()
	}
}

// rail is the left side: what the panel shows, the ways to open a
// session, and the ways to split the window.
func (a *app) rail(c *ui.Context) {
	t := c.Theme()
	hosts := a.panelOpen && a.panelView == viewHosts
	sessions := a.panelOpen && a.panelView == viewSessions
	ui.Column(c).Key("rail").Width(46).FillHeight().Shrink(0).Padding(8, 0, 8, 0).
		Gap(4).AlignItems(ui.Center).Background(t.Background).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		railButton(c, pick(hosts, iconFolderOn, iconFolder), T("Saved connections"), hosts, func() {
			a.do(func() {
				if hosts {
					a.panelOpen = false
					return
				}
				a.panelOpen, a.panelView = true, viewHosts
			})
		})
		railButton(c, pick(sessions, iconTermOn, iconTerminal), T("Sessions"), sessions, func() {
			a.do(func() {
				if sessions {
					a.panelOpen = false
					return
				}
				a.panelOpen, a.panelView = true, viewSessions
			})
		})
		railButton(c, iconAdd, T("New connection…"), false, func() {
			a.do(a.openForm)
		})
		railButton(c, iconCode, T("Local shell"), false, func() {
			a.do(a.openLocal)
		})
		ui.Spacer(c)
		railButton(c, iconSplitDown, T("Split down"), len(a.panes) > 1 && !a.sideBySide, func() {
			a.do(func() { a.split(false) })
		})
		railButton(c, iconSplitSide, T("Split right"), len(a.panes) > 1 && a.sideBySide, func() {
			a.do(func() { a.split(true) })
		})
		railButton(c, pick(a.settingsOpen, iconGearOn, iconSettings), T("Settings…"), a.settingsOpen, func() {
			a.do(func() { a.settingsOpen = true })
		})
	})
}

// actions is the right side: what acts on the terminal in front.
func (a *app) actions(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Key("actions").Width(46).FillHeight().Shrink(0).Padding(8, 0, 8, 0).
		Gap(4).AlignItems(ui.Center).Background(t.Background).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		railButton(c, iconReconnect, T("Reconnect"), false, func() {
			a.do(a.reconnect)
		})
		railButton(c, iconBolt, T("Clear screen"), false, func() {
			a.do(a.clearScreen)
		})
		railButton(c, iconClose, T("Close tab"), false, func() {
			a.do(a.closeCurrent)
		})
		ui.Spacer(c)
		railButton(c, iconSplitSide, T("Unsplit"), len(a.panes) > 1, func() {
			a.do(a.unsplit)
		})
	})
}
