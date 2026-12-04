// chrome.go is the row of menus at the top of the window. The window keeps
// the system's title bar, so nothing here draws a title: the session in front
// is named in the window's own title, and its buttons are the desktop's.
package ui

import (
	"fmt"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/session"
)

// MenuRowHeight is the height of the menus' row at the top of the window: a
// menu label is 22 tall, so the row leaves it 4 above and below, and 30 is
// Windows Terminal's DIP for the row it draws in the same place.
const MenuRowHeight = 30

// menuBar draws the row: the menus at its left, and the buttons of the
// window at its right — the tunnels and the docks, which belong to the window
// rather than to a tab.
func (st *State) menuBar(c *myui.Context) {
	t := c.Theme()
	myui.Row(c).Key("menubar").Height(MenuRowHeight).Shrink(0).FillWidth().
		Padding(0, 8).Gap(4).AlignItems(myui.Center).
		Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		st.menus(c)
		myui.Row(c).Grow(1)
		// The docks: one button that puts a side away and brings it back,
		// and the one under the page with them (ADR-35).
		iconButton(c, iconSplitSide, T("Panes"), st.docksPutAway()).Menu(func(m *myui.Menu) {
			for _, d := range dockToggles {
				d := d
				if m.Item(T(d.label)).Radio(st.dockShown(d.key)).Chosen() {
					st.Act.Do(func() { st.toggleDock(d.key) })
				}
			}
		})
		// Focus mode: the same row, one click, and the window is the page.
		// WindTerm puts it here, beside the tunnels, for the same reason.
		if barButton(c, T("Focus mode"), st.FocusMode).Clicked() {
			st.Act.Do(func() { st.FocusMode = true })
		}
		// The tunnels are the window's, not a tab's: the button that lists
		// them sits on the row itself, and says when one of them listens.
		iconButton(c, iconRoute, T("Tunnels"), st.TunnelsRunning).OnClick(func() {
			st.Act.Do(st.Act.OpenTunnelForm)
		})
	})
}

// dockToggles are the docks the title bar lists, in the order the window
// stacks them.
var dockToggles = []struct{ key, label string }{
	{"left", "Left pane"},
	{"right", "Right pane"},
	{"bottom", "Bottom pane"},
}

// titleText is what the window is called: where the session in front goes, or
// the one open when the pane in front has none.
func (st *State) TitleText() string {
	s := st.Active()
	if s == nil {
		for _, p := range st.Tabs.Panes {
			if s = p.At(); s != nil {
				break
			}
		}
	}
	if s == nil {
		return "sshterm"
	}
	// A tab that is coming back says so: a drop reads as work in hand
	// rather than as a window that stopped answering.
	if n := s.Retrying(); n > 0 {
		return fmt.Sprintf(T("Reconnecting (%d)"), n) + " — " + st.nameOf(s)
	}
	return st.nameOf(s)
}

// nameOf is what the band calls a session, without the retry mark.
func (st *State) nameOf(s *session.Session) string {
	// What the user called the tab comes first, then the program that named
	// itself (OSC 0/2): the tab already says it, and a window whose two
	// titles disagree is a window that looks stuck.
	if name := s.Name(); name != "" {
		return name
	}
	if name := s.RemoteTitle(); name != "" {
		return name
	}
	if s.Host.Host == "" && s.Host.Protocol != "serial" && s.Host.Protocol != "shell" {
		if s.Host.Shell != "" {
			return s.Host.Shell
		}
		return T("Local shell")
	}
	return s.Host.Label() + " — " + s.Addr()
}
