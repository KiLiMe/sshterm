package ui

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"sshterm/internal/session"
)

// connBarHeight is the room the banner takes over the terminal: a line of
// words with the two ways on, as the search bar beside it.
const connBarHeight = 30

// connBar is what a session that ended says, over the terminal it left: the
// last reason, the way back to the host, the rest of the reasons and the
// cross that puts the banner away. It is the pane's, not the window's, since
// each tab ends on its own.
func (st *State) connBar(c *ui.Context, pi, ti int) {
	p := st.PaneAt(pi)
	if p == nil {
		return
	}
	s := p.At()
	if s == nil {
		return
	}
	endings := s.Endings()
	if len(endings) == 0 {
		return
	}
	t := c.Theme()
	why := endings[len(endings)-1].Why
	ui.Row(c).Height(connBarHeight).Shrink(0).FillWidth().Padding(0, 8).Gap(8).
		AlignItems(ui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		ui.Text(c, T("The session is closed")+"：").FontSize(12).Bold().Shrink(0).
			TextColor(t.Danger)
		ui.Text(c, why).FontSize(12).TextColor(t.TextMuted).Grow(1).Shrink(1).
			SingleLine().Tooltip(why)
		connButton(c, T("Reconnect"), func() { st.Act.ReconnectTab(pi, ti) })
		connButton(c, fmt.Sprintf(T("Details (%d)"), len(endings)), func() { st.openEndings(s) })
		iconButton(c, iconClose, T("Put the banner away"), false).
			OnClick(func() { st.Act.Do(s.DismissEnding) })
	})
}

// connButton is a word with a frame, so that the way on reads as a button and
// not as one more word of the reason. The label is the element's, so that the
// tests find it the way a pointer does.
func connButton(c *ui.Context, label string, on func()) {
	t := c.Theme()
	b := ui.Row(c).Height(22).Shrink(0).Padding(0, 8).Radius(RadiusControl).AlignItems(ui.Center).
		BorderWidth(1).BorderColor(t.Border).Label(label).Tooltip(label).
		Cursor(ui.CursorPointer)
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.Text)
	})
	b.OnClick(on)
}

// openEndings takes the list the card shows, as it stands now: the card is a
// reading of the session, not a live window onto one that may end again.
func (st *State) openEndings(s *session.Session) {
	st.Endings = s.Endings()
	st.EndingsOpen = true
}

// endingsDialog lists the ways the session in front ended, the time of each
// and why: what the banner's details lead to.
func (st *State) endingsDialog(c *ui.Context) {
	t := c.Theme()
	st.EndingsOpen = modalCard(c, st.EndingsOpen, func() {
		ui.Column(c).Gap(10).Padding(20).Width(520).Children(func() {
			ui.Text(c, T("The times this session ended")).FontSize(13).Bold()
			if len(st.Endings) == 0 {
				ui.Text(c, T("No reason was recorded")).FontSize(12).TextColor(t.TextMuted)
			}
			ui.Scroll(c).MaxHeight(240).Children(func() {
				for _, e := range st.Endings {
					ui.Row(c).Gap(10).Children(func() {
						ui.Text(c, e.At.Format("2006-01-02 15:04:05")).FontSize(12).
							TextColor(t.TextMuted).Shrink(0)
						ui.Text(c, e.Why).FontSize(12).TextColor(t.Text).Grow(1).
							SingleLine().Tooltip(e.Why)
					})
				}
			})
			cardFooter(c, "", nil, "Done", func() {
				st.Act.Do(func() { st.EndingsOpen = false })
			})
		})
	})
}
