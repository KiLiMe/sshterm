// rail.go is the two rails of the window: the left one picks what the
// panel shows and opens sessions, the right one acts on the terminal.
package ui

import (
	"strings"

	myui "github.com/egoist/mygo/ui"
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

// railOpens shows the panel on the side the rail is on: the left one, beside
// the button that opened it. A dock the user picked on that side (the
// halves) stays, anything on the right comes over.
func (st *State) railOpens(view int) {
	st.PanelOpen, st.PanelView = true, view
	if !strings.HasPrefix(st.PanelDock, "left") {
		st.PanelDock = "left"
	}
}

// viewButton is one rail button that opens a view of the panel: it is not
// drawn while the view is turned off in the View menu, and it shows its
// filled icon while that view is the one the panel lists.
func (st *State) viewButton(c *myui.Context, view int, label string, off, on *icon, fn func()) {
	if st.PanelOff[view] {
		return
	}
	shown := st.PanelOpen && st.PanelView == view
	railButton(c, pick(shown, on, off), label, shown, func() { st.Act.Do(fn) })
}

// rail is the left side: what the panel shows, the ways to open a session,
// and the settings. Splitting is not here: it is about the tab in front, so
// it lives in that tab's menu, which knows which tab it was opened on.
func (st *State) rail(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Key("rail").Width(46).FillHeight().Shrink(0).Padding(8, 0, 8, 0).
		Gap(4).AlignItems(myui.Center).Background(t.Background).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		st.viewButton(c, ViewHosts, T("Saved connections"), iconFolder, iconFolderOn, func() {
			if st.PanelOpen && st.PanelView == ViewHosts {
				st.PanelOpen = false
				return
			}
			st.railOpens(ViewHosts)
		})
		st.viewButton(c, ViewSessions, T("Sessions"), iconTerminal, iconTermOn, func() {
			if st.PanelOpen && st.PanelView == ViewSessions {
				st.PanelOpen = false
				return
			}
			st.railOpens(ViewSessions)
		})
		st.viewButton(c, ViewFiles, T("Files"), iconCopy, iconCopy, func() {
			if st.PanelOpen && st.PanelView == ViewFiles {
				st.PanelOpen = false
				return
			}
			st.railOpens(ViewFiles)
			st.Act.OpenPath(st.Files.Path)
		})
		railButton(c, iconAdd, T("New connection…"), false, func() {
			st.Act.Do(st.Act.OpenForm)
		})
		railButton(c, iconCode, T("Local shell"), false, func() {
			st.Act.Do(st.Act.OpenLocal)
		})
		st.viewButton(c, ViewSnippets, T("Snippets"), iconBooklet, iconBooklet, func() {
			st.railOpens(ViewSnippets)
		})
		st.viewButton(c, ViewTriggers, T("Triggers"), iconTrigger, iconTrigger, func() {
			st.railOpens(ViewTriggers)
		})
		st.viewButton(c, ViewHistory, T("History"), iconHistory, iconHistory, func() {
			st.railOpens(ViewHistory)
			st.Act.RefreshHistory()
		})
		myui.Spacer(c)
		railButton(c, pick(st.SettingsOpen, iconGearOn, iconSettings), T("Settings…"), st.SettingsOpen, func() {
			st.Act.Do(st.Act.OpenSettings)
		})
	})
}

// The right rail is gone: reconnect, clear the screen, close, split and
// unsplit are in the tab's own menu now, which knows the tab it was opened
// on instead of taking the one in front.
