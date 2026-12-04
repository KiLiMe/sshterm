package app

import (
	"io"

	"sshterm/internal/session"
)

// relayConn is the connection a terminal reads and writes through, so that a
// trigger sees what the server said and the history keeps what was typed.
type relayConn struct {
	io.ReadWriteCloser
	a *App
	s *session.Session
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

// Write sends the bytes to the server this terminal is on and keeps them in
// the session's history.
func (c *relayConn) Write(p []byte) (int, error) {
	n, err := c.ReadWriteCloser.Write(p)
	if n > 0 {
		c.a.recordInput(c.s, p[:n])
	}
	return n, err
}

// Resize is the terminal's, forwarded: the plugin asks the connection it was
// given, and this one is in the way.
func (c *relayConn) Resize(cols, rows int) error {
	if r, ok := c.ReadWriteCloser.(interface{ Resize(cols, rows int) error }); ok {
		return r.Resize(cols, rows)
	}
	return nil
}
