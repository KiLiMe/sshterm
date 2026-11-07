// rail.go is the two rails of the window: the left one picks what the
// panel shows and opens sessions, the right one acts on the terminal.
package ui

import (
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/layout"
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

// rail is the left side: what the panel shows, the ways to open a
// session, and the ways to split the window.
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
				st.PanelOpen, st.PanelView = true, ViewHosts
			})
		})
		railButton(c, pick(sessions, iconTermOn, iconTerminal), T("Sessions"), sessions, func() {
			st.Act.Do(func() {
				if sessions {
					st.PanelOpen = false
					return
				}
				st.PanelOpen, st.PanelView = true, ViewSessions
			})
		})
		railButton(c, iconCopy, T("Files"), files, func() {
			st.Act.Do(func() {
				if files {
					st.PanelOpen = false
					return
				}
				st.PanelOpen, st.PanelView = true, ViewFiles
				st.Act.OpenPath(st.Files.Path)
			})
		})
		railButton(c, iconAdd, T("New connection…"), false, func() {
			st.Act.Do(st.Act.OpenForm)
		})
		railButton(c, iconCode, T("Local shell"), false, func() {
			st.Act.Do(st.Act.OpenLocal)
		})
		// Broadcast sits with the ways to open a session: it is about where
		// what is typed goes.
		railButton(c, iconBroadcast, T("Broadcast input"), st.Broadcast, func() {
			st.Act.Do(func() { st.Broadcast = !st.Broadcast })
		})
		snips := st.PanelOpen && st.PanelView == ViewSnippets
		railButton(c, iconBooklet, T("Snippets"), snips, func() {
			st.Act.Do(func() {
				st.PanelOpen, st.PanelView = true, ViewSnippets
			})
		})
		trigs := st.PanelOpen && st.PanelView == ViewTriggers
		railButton(c, iconTrigger, T("Triggers"), trigs, func() {
			st.Act.Do(func() {
				st.PanelOpen, st.PanelView = true, ViewTriggers
			})
		})
		hist := st.PanelOpen && st.PanelView == ViewHistory
		railButton(c, iconHistory, T("History"), hist, func() {
			st.Act.Do(func() {
				st.PanelOpen, st.PanelView = true, ViewHistory
				st.Act.RefreshHistory()
			})
		})
		myui.Spacer(c)
		railButton(c, iconSplitDown, T("Split down"), st.Tabs.Layout.HasDir(layout.Col), func() {
			st.Act.Do(func() { st.Act.Split(false) })
		})
		railButton(c, iconSplitSide, T("Split right"), st.Tabs.Layout.HasDir(layout.Row), func() {
			st.Act.Do(func() { st.Act.Split(true) })
		})
		railButton(c, pick(st.SettingsOpen, iconGearOn, iconSettings), T("Settings…"), st.SettingsOpen, func() {
			st.Act.Do(func() { st.SettingsOpen = true })
		})
	})
}

// actions is the right side: what acts on the terminal in front.
func (st *State) actions(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Key("actions").Width(46).FillHeight().Shrink(0).Padding(8, 0, 8, 0).
		Gap(4).AlignItems(myui.Center).Background(t.Background).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		railButton(c, iconReconnect, T("Reconnect"), false, func() {
			st.Act.Do(st.Act.Reconnect)
		})
		railButton(c, iconBolt, T("Clear screen"), false, func() {
			st.Act.Do(st.Act.ClearScreen)
		})
		railButton(c, iconClose, T("Close tab"), false, func() {
			st.Act.Do(st.Act.CloseCurrent)
		})
		myui.Spacer(c)
		railButton(c, iconSplitSide, T("Unsplit"), len(st.Tabs.Panes) > 1, func() {
			st.Act.Do(st.Act.Unsplit)
		})
	})
}
