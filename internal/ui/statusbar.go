// statusbar.go is the line at the foot of the window: what the session in
// front is doing, how the screen it draws is measured, and whether the
// keyboard reaches every pane. WindTerm keeps the same row down there, and it
// is the one place a connection's state and a screen's size are written
// plainly instead of being implied by a colour on a tab.
package ui

import (
	"fmt"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// StatusRowHeight is the height of that line: 24, as tall as the tabs' strip,
// which leaves a 12px label the 6 it needs above and below.
const StatusRowHeight = 24

// statusBar draws it. The session in front owns the left half, so the bar
// empties itself rather than keep the last session's words when the window
// has none.
func (st *State) statusBar(c *myui.Context) {
	t := c.Theme()
	myui.Row(c).Key("statusbar").Height(StatusRowHeight).Shrink(0).FillWidth().
		Padding(0, 10).Gap(8).AlignItems(myui.Center).
		Background(t.Surface).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
		s := st.Active()
		if s == nil {
			myui.Text(c, T("No session")).FontSize(12).TextColor(t.TextMuted)
			myui.Row(c).Grow(1)
			st.transferStatus(c)
			st.statusFacts(c, 0, 0, false)
			return
		}
		myui.Text(c, "●").FontSize(10).TextColor(statusColour(t, s))
		myui.Text(c, s.State()).FontSize(12).TextColor(t.Text)
		st.separator(c)
		myui.Text(c, protocolOf(s.Host)).FontSize(12).TextColor(t.TextMuted)
		st.separator(c)
		// The address is the part that can be long, so it is the part that
		// gives way: the state and the protocol are what a glance needs.
		myui.Text(c, s.Addr()).FontSize(12).TextColor(t.TextMuted).Shrink(1).Clip()
		myui.Row(c).Grow(1)
		st.transferStatus(c)
		cols, rows := 0, 0
		if s.Term != nil {
			cols, rows = s.Term.Size()
		}
		st.statusFacts(c, cols, rows, true)
	})
}

// statusFacts is the right half: the size of the screen in cells and how
// many sessions the window holds. The size is the focused terminal's, which
// is the one whose rows a person is counting.
func (st *State) statusFacts(c *myui.Context, cols, rows int, hasTerm bool) {
	t := c.Theme()
	if hasTerm && cols > 0 && rows > 0 {
		myui.Text(c, fmt.Sprintf("%d × %d", cols, rows)).FontSize(12).TextColor(t.TextMuted)
		st.separator(c)
	}
	n := len(st.Tabs.All())
	if n > 0 {
		myui.Text(c, sessionCount(n)).FontSize(12).TextColor(t.TextMuted)
	}
}

// separator is the faint dot between two facts, so the row reads as fields
// rather than as one run-on sentence.
func (st *State) separator(c *myui.Context) {
	myui.Text(c, "·").FontSize(12).TextColor(c.Theme().Border)
}

// statusColour is the dot: a working session is the theme's accent, one that
// dropped is the danger colour, and one closed on purpose is as quiet as the
// rest of the bar.
func statusColour(t *myui.Theme, s *session.Session) myui.Color {
	if s.Closed() {
		return t.TextMuted
	}
	if s.Dead() {
		return t.Danger
	}
	return t.Accent
}

// protocolOf names how a session reaches its host, in the words the host
// itself uses.
func protocolOf(h store.Host) string {
	switch h.Protocol {
	case "serial":
		return T("Serial")
	case "telnet":
		return T("Telnet")
	case "tcp":
		return "TCP"
	case "shell":
		return T("Shell")
	}
	if h.Host == "" {
		return T("Local")
	}
	return "SSH"
}

// sessionCount says how many sessions the window holds, singular for one.
func sessionCount(n int) string {
	if n == 1 {
		return T("1 session")
	}
	return fmt.Sprintf(T("%d sessions"), n)
}
