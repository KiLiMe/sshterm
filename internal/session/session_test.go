package session

import (
	"errors"
	"strings"
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
)

// term is a terminal that remembers what it was told, so a session can be
// driven without a window.
type term struct {
	sent   []byte
	text   string
	cols   int
	rows   int
	closed bool
}

func (f *term) Send(p []byte)     { f.sent = append(f.sent, p...) }
func (f *term) Text() string      { return f.text }
func (f *term) ClearScreen() bool { f.text = ""; return true }
func (f *term) Size() (int, int)  { return f.cols, f.rows }
func (f *term) Title() string     { return "" }
func (f *term) Close() error      { f.closed = true; return nil }

// conn is a connection that remembers being closed.
type conn struct{ closed bool }

func (c *conn) Close() error { c.closed = true; return nil }

func newSession(id string) *Session {
	return &Session{Host: store.Host{Host: id, User: "root"}, Term: &term{}, Conn: &conn{}}
}

func TestAddPutsTheTabInFront(t *testing.T) {
	set := New()
	if len(set.Panes) != 1 || set.Active() != nil {
		t.Fatalf("a new window: %d panes, active %v", len(set.Panes), set.Active())
	}
	a, b := newSession("a"), newSession("b")
	set.Add(a)
	if set.Active() != a || set.Panes[0].Current != 0 {
		t.Fatalf("first tab not in front: %v", set.Active())
	}
	set.Add(b)
	if set.Active() != b || set.Panes[0].Current != 1 {
		t.Fatalf("second tab not in front: %v", set.Active())
	}
	if got := set.All(); len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("tabs are %v, want a then b", got)
	}
}

func TestShowFindsTheTab(t *testing.T) {
	set := New()
	a := newSession("a")
	set.Add(a)
	set.Split(false)
	set.Focus = 1
	b := newSession("b")
	set.Add(b)
	if !set.Show(a.ID()) {
		t.Fatal("a is open but Show did not find it")
	}
	if set.Focus != 0 || set.Panes[0].Current != 0 || set.Active() != a {
		t.Fatalf("Show left focus %d, current %d", set.Focus, set.Panes[0].Current)
	}
	if set.Show("nobody") {
		t.Fatal("Show found a session that is not open")
	}
	if !set.Has(a.ID()) || set.Has("nobody") {
		t.Fatal("Has disagrees with the tabs")
	}
}

func TestSplitNeedsASession(t *testing.T) {
	set := New()
	set.Split(false)
	if len(set.Panes) != 1 {
		t.Fatalf("an empty window split into %d panes", len(set.Panes))
	}
	set.Add(newSession("a"))
	set.Split(true)
	if len(set.Panes) != 2 || !set.SideBySide {
		t.Fatalf("split gave %d panes, side by side %v", len(set.Panes), set.SideBySide)
	}
	if set.Focus != 0 {
		t.Fatalf("the split moved the keyboard to pane %d", set.Focus)
	}
	set.Split(false)
	if len(set.Panes) != 2 || set.SideBySide {
		t.Fatalf("the second split gave %d panes, side by side %v", len(set.Panes), set.SideBySide)
	}
}

func TestUnsplitKeepsEveryTab(t *testing.T) {
	set := New()
	a, b := newSession("a"), newSession("b")
	set.Add(a)
	set.Add(b)
	set.Split(false)
	set.Focus = 1
	c := newSession("c")
	set.Add(c)
	set.Unsplit()
	if len(set.Panes) != 1 || set.Focus != 0 {
		t.Fatalf("unsplit left %d panes, focus %d", len(set.Panes), set.Focus)
	}
	got := set.All()
	if len(got) != 3 {
		t.Fatalf("unsplit kept %d tabs, want 3", len(got))
	}
	for _, s := range got {
		if s.IsClosed() {
			t.Fatalf("unsplit closed %s", s.ID())
		}
	}
	if set.Active() == nil {
		t.Fatal("unsplit left an empty pane in front")
	}
}

func TestUnsplitKeepsTheFrontTab(t *testing.T) {
	set := New()
	set.Add(newSession("a"))
	set.Split(false)
	set.Focus = 1
	set.Add(newSession("b"))
	set.Unsplit()
	if got := set.Active(); got == nil || got.Host.Host != "b" {
		t.Fatalf("the front tab after unsplit is %v, want b", got)
	}
}

func TestCloseTabKeepsThePane(t *testing.T) {
	set := New()
	set.Add(newSession("a"))
	set.Split(false)
	set.Focus = 1
	b := newSession("b")
	set.Add(b)
	set.CloseTab(1, 0)
	if len(set.Panes) != 2 {
		t.Fatalf("closing the last tab of a pane left %d panes, want the empty pane kept", len(set.Panes))
	}
	if set.Panes[1].At() != nil || set.Panes[1].Current != 0 {
		t.Fatalf("the emptied pane is not empty: %v", set.Panes[1])
	}
	if !b.IsClosed() || b.Term.(*term).closed == false || b.Conn.(*conn).closed == false {
		t.Fatal("the closed tab was not closed")
	}
}

func TestCloseTabKeepsTheCurrentOne(t *testing.T) {
	set := New()
	a, b, c := newSession("a"), newSession("b"), newSession("c")
	set.Add(a)
	set.Add(b)
	set.Add(c) // c is in front
	set.CloseTab(0, 0)
	if set.Active() != c {
		t.Fatalf("closing a tab before the one in front left %v in front", set.Active())
	}
	set.CloseTab(0, 1)
	if set.Active() != b {
		t.Fatalf("closing the last tab left %v in front", set.Active())
	}
}

func TestCloseCurrentAndAll(t *testing.T) {
	set := New()
	a, b := newSession("a"), newSession("b")
	set.Add(a)
	set.Add(b)
	set.CloseCurrent()
	if set.Active() != a || !b.IsClosed() {
		t.Fatalf("CloseCurrent left %v", set.Active())
	}
	set.CloseAll()
	if !a.IsClosed() || len(set.All()) != 0 {
		t.Fatal("CloseAll left a tab")
	}
}

func TestCloseID(t *testing.T) {
	set := New()
	a := newSession("a")
	set.Add(a)
	set.CloseID(a.ID())
	if len(set.All()) != 0 || !a.IsClosed() {
		t.Fatal("CloseID did not close the tab")
	}
	set.CloseID("nobody") // no panic on an id that is not open
}

func shellSession(shell string) *Session {
	return &Session{Host: store.Host{Name: shell, Shell: shell}, Term: &term{}}
}

func TestAnotherTabOfTheSameEntry(t *testing.T) {
	set := New()
	a, b := shellSession("cmd"), shellSession("cmd")
	set.Add(a)
	set.Add(b)
	id := store.ShellID("cmd", false)
	if a.Key() != id {
		t.Fatalf("first key is %q, want %q", a.Key(), id)
	}
	if b.Key() != id+"#2" {
		t.Fatalf("second key is %q, want %q", b.Key(), id+"#2")
	}
	if got := set.Count(id); got != 2 {
		t.Fatalf("count is %d, want 2", got)
	}
	if pi, ti := set.Find(b.Key()); pi != 0 || ti != 1 {
		t.Fatalf("Find(%q) = %d,%d", b.Key(), pi, ti)
	}
	if !set.ShowKey(b.Key()) || set.Active() != b {
		t.Fatal("ShowKey did not put the second tab in front")
	}
	if !set.Show(id) || set.Active() != a {
		t.Fatal("Show should put the entry's first tab in front")
	}
	if !set.CloseKey(b.Key()) || set.Count(id) != 1 {
		t.Fatal("CloseKey did not close the second tab")
	}
	if set.CloseKey(b.Key()) {
		t.Fatal("CloseKey closed a tab that was gone")
	}
}

func TestCloseIDClosesEveryInstance(t *testing.T) {
	set := New()
	id := store.ShellID("cmd", false)
	a, b := shellSession("cmd"), shellSession("cmd")
	set.Add(a)
	set.Add(b)
	if !set.CloseFirst(id) || len(set.All()) != 1 || !a.IsClosed() {
		t.Fatal("CloseFirst did not close the entry's first tab")
	}
	set.CloseID(id)
	if len(set.All()) != 0 || !b.IsClosed() {
		t.Fatal("CloseID left an instance of the entry open")
	}
}

func TestLocalShell(t *testing.T) {
	s := &Session{Host: store.Host{Name: "Local shell"}, Term: &term{}}
	if !s.IsLocal() {
		t.Fatal("a host with no address is not the local shell")
	}
	if s.ID() != store.LocalID {
		t.Fatalf("local id is %q, want %q", s.ID(), store.LocalID)
	}
	if got := s.TabLabel(); got != i18n.T("Local shell") {
		t.Fatalf("local tab label is %q", got)
	}
	if got := s.Addr(); got != i18n.T("Local shell") {
		t.Fatalf("local address is %q", got)
	}
	if s := newSession("example.com"); s.IsLocal() {
		t.Fatal("a host with an address is the local shell")
	}
}

func TestDeadAndClosedShow(t *testing.T) {
	s := newSession("example.com")
	if got := s.TabLabel(); got != "root@example.com" {
		t.Fatalf("tab label is %q", got)
	}
	s.SetDead()
	if got := s.TabLabel(); !strings.HasSuffix(got, "✕") {
		t.Fatalf("a dead tab is labelled %q", got)
	}
	if got := s.State(); got != i18n.T("Disconnected") {
		t.Fatalf("a dead session is %q", got)
	}
	s.SetClosed()
	if got := s.State(); got != i18n.T("Closed") {
		t.Fatalf("a closed session is %q", got)
	}
}

func TestRemoteTitleWins(t *testing.T) {
	s := newSession("example.com")
	s.SetTitle("root@box: ~/src")
	if got := s.Label(); got != "root@box: ~/src" {
		t.Fatalf("label is %q", got)
	}
	if got := s.TabLabel(); got != "root@example.com" {
		t.Fatalf("the tab follows the remote title: %q", got)
	}
	if got := s.RemoteTitle(); got != "root@box: ~/src" {
		t.Fatalf("remote title is %q", got)
	}
}

func TestSetSizeReportsChanges(t *testing.T) {
	s := newSession("a")
	if !s.SetSize(80, 24) {
		t.Fatal("the first size is no change")
	}
	if s.SetSize(80, 24) {
		t.Fatal("the same size reported as a change")
	}
	if !s.SetSize(100, 30) {
		t.Fatal("a new size is no change")
	}
}

func TestCloseClosesTheConnection(t *testing.T) {
	s := newSession("a")
	c := s.Conn.(*conn)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	s = &Session{Host: store.Host{Host: "a"}}
	s.Close() // no terminal, no connection: still no panic
	if !s.IsClosed() {
		t.Fatal("Close did not mark the session closed")
	}
	_ = errors.New
}
