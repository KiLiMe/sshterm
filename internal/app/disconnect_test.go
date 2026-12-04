// disconnect_test.go: 会话 → 断开会话 closes the connection and keeps the tab
// — 关闭标签页 without the closing (ADR-71). The tab must still be there to be
// dialed again, and the drop must not look like one the window should retry.
package app

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// conn is a connection that remembers being closed.
type conn struct{ closed bool }

func (c *conn) Close() error { c.closed = true; return nil }

// disconnectApp is a window with one session in front and nothing else.
func disconnectApp(h store.Host, c *conn) (*App, *session.Session) {
	a := &App{State: &ui.State{Tabs: session.New()}}
	s := &session.Session{Host: h, Conn: c}
	a.Tabs.Add(s)
	return a, s
}

// TestDisconnectKeepsTheTab: the connection goes, the tab stays with what it
// showed, the banner says the window closed it, and the drop is not dialed
// again — a connection a person closed is not a link that dropped.
func TestDisconnectKeepsTheTab(t *testing.T) {
	c := &conn{}
	a, s := disconnectApp(store.Host{Name: "box", Host: "box", User: "user"}, c)

	a.Disconnect()

	if !c.closed {
		t.Fatal("the connection is still open")
	}
	if a.active() != s {
		t.Fatal("the tab went with the connection")
	}
	if !s.Dead() || !s.EndingShown() {
		t.Fatal("the tab does not say why it stopped")
	}
	if endings := s.Endings(); len(endings) != 1 || endings[0].Why != i18n.T("Disconnected") {
		t.Fatalf("the ending says %v", s.Endings())
	}
	if !s.Detached() {
		t.Fatal("the drop looks like one to dial again")
	}
}

// TestDisconnectLeavesWhatItCannotClose: a local shell has no connection to
// close — only a program — and a session already ended has nothing left to
// close, so asking twice closes once.
func TestDisconnectLeavesWhatItCannotClose(t *testing.T) {
	local := &session.Session{Host: store.Host{Name: "Local shell", Protocol: "shell"}}
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Tabs.Add(local)
	a.Disconnect()
	if local.Dead() || local.Detached() {
		t.Fatal("a local shell was disconnected")
	}

	c := &conn{}
	a, s := disconnectApp(store.Host{Name: "box", Host: "box"}, c)
	a.Disconnect()
	a.Disconnect()
	if endings := s.Endings(); len(endings) != 1 {
		t.Fatalf("two disconnects left %d endings", len(endings))
	}
}

// TestAReconnectTakesTheDisconnectBack: 重新连接 dials a session the window
// disconnected, so the mark goes with the ending it explained.
func TestAReconnectTakesTheDisconnectBack(t *testing.T) {
	a, s := disconnectApp(store.Host{Name: "box", Host: "box"}, &conn{})
	a.Disconnect()
	s.Revive()
	if s.Detached() {
		t.Fatal("a session that came back is still marked as disconnected")
	}
	if s.Dead() || s.EndingShown() {
		t.Fatal("the ending is still up after the dial")
	}
}
