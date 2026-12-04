package app

import (
	"bytes"
	"testing"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// TestATriggeredLineIsTypedAtTheServer: a trigger's line goes straight at the
// server, past the terminal, so it is neither the person's typing nor a log
// line: the connection under the terminal is where it lands.
func TestATriggeredLineIsTypedAtTheServer(t *testing.T) {
	var typed bytes.Buffer
	s := &session.Session{Host: store.Host{Name: "box", Host: "box:22"}}
	s.Conn = &bufferConn{w: &typed}
	a := &App{Triggers: []store.Trigger{{Name: "again", Pattern: "denied", Send: "sudo true"}}}

	a.feedTriggers(s, []byte("permission denied\r\n"))
	if got := typed.String(); got != "sudo true\r" {
		t.Fatalf("the trigger typed %q", got)
	}

	// A line that holds nothing the trigger asks for types nothing.
	typed.Reset()
	a.feedTriggers(s, []byte("permission granted\r\n"))
	if got := typed.String(); got != "" {
		t.Fatalf("a line the trigger does not ask for typed %q", got)
	}
}

// bufferConn is a connection that keeps what is written to it and reads
// nothing: the server's side of a test.
type bufferConn struct{ w *bytes.Buffer }

func (c *bufferConn) Read(p []byte) (int, error)  { return 0, nil }
func (c *bufferConn) Write(p []byte) (int, error) { return c.w.Write(p) }
func (c *bufferConn) Close() error                { return nil }
