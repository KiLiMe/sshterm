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

// rail is the left side: what the panel shows, the ways to open a session,
// and the settings. Splitting is not here: it is about the tab in front, so
// it lives in that tab's menu, which knows which tab it was opened on.
func (st *State) rail(c *myui.Context) {
	t := c.Theme()
	hosts := st.PanelOpen && st.PanelView == ViewHosts
	sessions := st.PanelOpen && st.PanelView == ViewSessions
	files := st.PanelOpen && st.PanelView == ViewFiles
	myui.Column(c).Key("rail").Width(46).FillHeight().Shrink(0).Padding(8, 0, 8, 0).
		Gap(4).AlignItems(myui.Center).Background(t.Background).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		railButton(c, pick(hosts, iconFolderOn, iconFolder), T("Saved connections"), hosts, func() {
			st.Act.Do(func() {
				if hosts {
					st.PanelOpen = false
					return
				}
				st.railOpens(ViewHosts)
			})
		})
		railButton(c, pick(sessions, iconTermOn, iconTerminal), T("Sessions"), sessions, func() {
			st.Act.Do(func() {
				if sessions {
					st.PanelOpen = false
					return
				}
				st.railOpens(ViewSessions)
			})
		})
		railButton(c, iconCopy, T("Files"), files, func() {
			st.Act.Do(func() {
				if files {
					st.PanelOpen = false
					return
				}
				st.railOpens(ViewFiles)
				st.Act.OpenPath(st.Files.Path)
			})
		})
		railButton(c, iconAdd, T("New connection…"), false, func() {
			st.Act.Do(st.Act.OpenForm)
		})
		railButton(c, iconCode, T("Local shell"), false, func() {
			st.Act.Do(st.Act.OpenLocal)
		})
		snips := st.PanelOpen && st.PanelView == ViewSnippets
		railButton(c, iconBooklet, T("Snippets"), snips, func() {
			st.Act.Do(func() {
				st.railOpens(ViewSnippets)
			})
		})
		trigs := st.PanelOpen && st.PanelView == ViewTriggers
		railButton(c, iconTrigger, T("Triggers"), trigs, func() {
			st.Act.Do(func() {
				st.railOpens(ViewTriggers)
			})
		})
		hist := st.PanelOpen && st.PanelView == ViewHistory
		railButton(c, iconHistory, T("History"), hist, func() {
			st.Act.Do(func() {
				st.railOpens(ViewHistory)
				st.Act.RefreshHistory()
			})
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
