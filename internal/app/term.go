package app

// term.go: the terminal view a session draws in.
// buildTerm makes the terminal for a connection (the theme it takes, the scrollback
// it keeps, the mouse and the bell), and termLook is the look it is given.
// It is called once per session, from openSSH, startLocal and startShell; what it
// returns is what the window draws and what the app writes bytes to.

import (
	"fmt"
	"log"
	"sync/atomic"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/i18n"
	"sshterm/internal/session"

	"sshterm/internal/ui"
)

// buildTerm is the terminal of start, without the tab: a session that dials
// again keeps its tab and gets a new terminal.
func (a *App) buildTerm(s *session.Session, opts terminal.Options) {
	// A dial that failed still gets a terminal, to say why it did: the tab
	// stays, but it is not a live session, so it reads as ended.
	if _, failed := opts.Conn.(*failConn); failed {
		s.SetDead()
	}
	// A server's terminal types through a relay, so that a trigger sees
	// what the server said and the history keeps what was typed.
	if opts.Conn != nil && s.Conn != nil {
		opts.Conn = &relayConn{ReadWriteCloser: opts.Conn, a: a, s: s}
	}
	// The terminal answers a program's color questions (OSC 4, 10, 11,
	// 12), so it needs the colors before the first frame draws, not after.
	font, theme := a.termLook()
	opts.Font = font
	if opts.Theme == nil {
		opts.Theme = theme
	}
	opts.OnTitle = func(title string) {
		s.SetTitle(title)
		a.Invalidate()
	}
	// self is the terminal this callback belongs to, published once New has
	// made it: a reconnect closes the terminal it replaces, and that
	// terminal's exit must not end the session the new one now is.
	var self atomic.Pointer[terminal.Terminal]
	opts.OnExit = func(code int) {
		if staleExit(s, self.Load()) {
			return
		}
		// A program that exits says how the session ended; an SSH session is
		// watched instead, and its connection is the better word.
		if reportsItsOwnEnd(s) {
			s.SetDead()
		} else {
			s.EndWith(fmt.Sprintf(i18n.T("The program exited (code %d)"), code))
		}
		a.Invalidate()
		a.dropped(s)
	}
	// A program's bell rings the machine's own sound, unless the settings
	// say a busy build should keep quiet; it runs on the terminal's
	// goroutine, so the settings are read on the window's.
	opts.CopyOnSelect = terminal.CopyOnSelectNone
	if a.Settings.CopyOnSelect {
		opts.CopyOnSelect = terminal.CopyOnSelectClipboard
	}
	opts.RightClick, _ = rightClickOf(a.Settings.RightClick)
	if mb := a.Settings.Scrollback; mb > 0 {
		opts.Scrollback = mb << 20
	}
	opts.OnBell = func() {
		a.Do(func() {
			if a.bellEnabled() {
				ringBell()
			}
		})
	}
	// What the terminal reads is kept in a file when the settings say so,
	// outside the relay: a trigger writes straight at the server, so the
	// file holds what the server said and not what was typed back. The file
	// is the session's, so 日志 → 开始记录 can open one later on (ADR-71). A
	// program reads nothing of its own, so a local shell keeps no log and
	// reads without one (a logConn over no connection panics the reader).
	if opts.Conn != nil {
		opts.Conn = &logConn{ReadWriteCloser: opts.Conn, log: &s.Log}
		if a.Settings.Log {
			a.startLog(s)
		}
	}
	term, err := terminal.New(opts)
	if err != nil {
		term, err = terminal.New(terminal.Options{Conn: errorConn(err), Font: font, Theme: theme})
		if err != nil {
			log.Printf("terminal: %v", err)
			return
		}
	}
	self.Store(term)
	s.Term = term
}

// termLook is the font and the colors of a new terminal, from the settings:
// the system's font at 13 DIPs when they name none, and the window's colors
// unless the terminal has a theme of its own. A named window palette brings
// its own terminal colors, and none brings the default look's in the system's
// own mode, so a dark window no longer sits beside a light terminal.
func (a *App) termLook() (terminal.Font, *terminal.Theme) {
	s := a.Settings
	theme := ui.DefaultTerminalTheme(ui.SystemDark())
	switch s.TermTheme {
	case "dark":
		theme = terminal.DarkTheme()
	case "light":
		theme = terminal.LightTheme()
	default:
		if th := ui.TerminalThemeFor(s.Palette, ui.SystemDark()); th != nil {
			theme = th
		}
	}
	// A terminal palette of its own wins: the window and the terminal can
	// dress apart.
	if th := ui.TerminalThemeFor(s.TermPalette, ui.SystemDark()); th != nil {
		theme = th
	}
	font := terminal.Font{Family: s.Font, Size: float32(s.FontSize), LineHeight: float32(s.LineHeight)}
	return font, theme
}
