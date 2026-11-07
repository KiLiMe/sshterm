package app

import (
	"io"

	"sshterm/internal/session"
)

// relayConn is the connection a terminal reads and writes through when the
// window can send its typing to the other servers: the bytes go where they
// would, and on to the rest when Broadcast is on.
type relayConn struct {
	io.ReadWriteCloser
	raw io.Writer
	a   *App
	s   *session.Session
}

// Read passes the server's output to the terminal and looks at it first,
// since that is where a trigger's pattern is.
func (c *relayConn) Read(p []byte) (int, error) {
	n, err := c.ReadWriteCloser.Read(p)
	if n > 0 {
		c.a.feedTriggers(c.s, p[:n])
	}
	return n, err
}

// Write sends the bytes to the server this terminal is on, and copies them
// to the other servers when the window broadcasts.
func (c *relayConn) Write(p []byte) (int, error) {
	n, err := c.raw.Write(p)
	if n > 0 {
		c.a.recordInput(c.s, p[:n])
	}
	if c.a.State.Broadcast && n > 0 {
		c.a.relay(c.s, p[:n])
	}
	return n, err
}

// Resize is the terminal's, forwarded: the plugin asks the connection it was
// given, and this one is in the way.
func (c *relayConn) Resize(cols, rows int) error {
	if r, ok := c.raw.(interface{ Resize(cols, rows int) error }); ok {
		return r.Resize(cols, rows)
	}
	return nil
}

// relay types what was typed on one server into the others, off the UI
// thread's back, since a keystroke must not wait for a frame.
func (a *App) relay(from *session.Session, b []byte) {
	text := append([]byte(nil), b...)
	a.Do(func() {
		// One session per pane, the one each pane shows: a tab behind
		// another is not on screen, so typing into it would be a surprise.
		for _, p := range a.Tabs.Panes {
			if p.Current < 0 || p.Current >= len(p.Tabs) {
				continue
			}
			s := p.Tabs[p.Current]
			// A local shell has no server to type into, and the one that
			// typed must not hear itself.
			if s == from || s.IsLocal() || s.Conn == nil {
				continue
			}
			a.rawMu.RLock()
			w, ok := a.raw[s]
			a.rawMu.RUnlock()
			if ok && w != nil {
				// A server that went away is the redial's business.
				_, _ = w.Write(text)
			}
		}
	})
}
