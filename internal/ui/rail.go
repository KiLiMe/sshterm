// rail.go is the two rails of the window: the left one picks what the
// panel shows and opens sessions, the right one acts on the terminal.
package ui

import (
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// The rail also has buttons that are not views of the panel: the View menu
// turns those off as well, in the slots after the views.
const (
	railNewConnection = panelViewCount + iota
	railLocalShell
	railSettings
	railButtonCount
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
	st.rememberChrome()
}

// rememberChrome tells the window to keep the panel and the rail as they are
// now, so the next start opens the same way.
func (st *State) rememberChrome() {
	st.Act.RememberUI()
}

// viewButton is one rail button that opens a view of the panel: it is not
// drawn while the view is turned off in the View menu, and it shows its
// filled icon while that view is the one the panel lists.
func (st *State) viewButton(c *myui.Context, view int, label string, off, on *icon, fn func()) {
	if st.RailOff[view] {
		return
	}
	shown := st.PanelOpen && st.PanelView == view
	railButton(c, pick(shown, on, off), label, shown, func() { st.Act.Do(fn) })
}

// railSlot is a rail button that opens no view of the panel: the View menu
// can turn it off too, and it shows its filled icon while what it opens is
// up.
func (st *State) railSlot(c *myui.Context, slot int, label string, off, on *icon, shown bool, fn func()) {
	if st.RailOff[slot] {
		return
	}
	railButton(c, pick(shown, on, off), label, shown, func() { st.Act.Do(fn) })
}

// railEmpty is whether every button of the rail was turned off: the strip
// has nothing left to show then, and it goes too.
func (st *State) railEmpty() bool {
	for _, off := range st.RailOff {
		if !off {
			return false
		}
	}
	return true
}

// rail is the left side: what the panel shows, the ways to open a session,
// and the settings. Splitting is not here: it is about the tab in front, so
// it lives in that tab's menu, which knows which tab it was opened on.
func (st *State) rail(c *myui.Context) {
	if st.railEmpty() {
		// A 46 wide strip of nothing is in the way: the views come back
		// from the View menu.
		return
	}
	t := c.Theme()
	myui.Column(c).Key("rail").Width(46).FillHeight().Shrink(0).Padding(8, 0, 8, 0).
		Gap(4).AlignItems(myui.Center).Background(t.Background).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		st.railView(c, ViewHosts, T("Saved connections"), iconFolder, iconFolderOn, nil)
		st.railView(c, ViewSessions, T("Sessions"), iconTerminal, iconTermOn, nil)
		st.railView(c, ViewFiles, T("Files"), iconCopy, iconCopy, func() {
			st.Act.OpenPath(st.Files.Path)
		})
		st.railSlot(c, railNewConnection, T("New connection…"), iconAdd, iconAdd, false, func() {
			st.Act.OpenForm()
		})
		st.railSlot(c, railLocalShell, T("Local shell"), iconCode, iconCode, false, func() {
			st.Act.OpenLocal()
		})
		st.railView(c, ViewSnippets, T("Snippets"), iconBooklet, iconBooklet, nil)
		st.railView(c, ViewTriggers, T("Triggers"), iconTrigger, iconTrigger, nil)
		st.railView(c, ViewHistory, T("History"), iconHistory, iconHistory, func() {
			st.Act.RefreshHistory()
		})
		myui.Spacer(c)
		st.railSlot(c, railSettings, T("Settings…"), pick(st.SettingsOpen, iconGearOn, iconSettings), iconSettings, st.SettingsOpen, func() {
			st.Act.OpenSettings()
		})
	})
}

// railView draws the button of one panel view: the press opens it, or puts
// the panel away when that view is the one on show, and extra is what else
// that view wants when it opens.
func (st *State) railView(c *myui.Context, view int, label string, off, on *icon, extra func()) {
	st.viewButton(c, view, label, off, on, func() {
		if st.PanelOpen && st.PanelView == view {
			st.PanelOpen = false
			st.rememberChrome()
			return
		}
		st.railOpens(view)
		if extra != nil {
			extra()
		}
	})
}

// The right rail is gone: reconnect, clear the screen, close, split and
// unsplit are in the tab's own menu now, which knows the tab it was opened
// on instead of taking the one in front.
