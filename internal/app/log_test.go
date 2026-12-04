package app

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// TestNoConnectionKeepsNoLog: a local shell reads nothing of its own, and a
// logConn over no connection is a reader that panics the terminal -- mygo
// takes any Conn for what it reads, even one wrapping nothing -- so starting a
// log on a session without one must mean no file at all, not an empty one.
func TestNoConnectionKeepsNoLog(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := &App{State: &ui.State{Settings: store.Settings{Log: true}}}
	s := &session.Session{Host: store.Host{Name: "Local shell"}}
	if a.startLog(s) || s.Log.Writing() {
		t.Fatal("a session with no connection was kept")
	}
	if got := a.startLog(nil); got {
		t.Fatal("no session at all was kept")
	}
	s.Conn = nopWriteCloser{bytes.NewReader(nil)}
	if !a.startLog(s) || !s.Log.Writing() {
		t.Fatal("a connection was not kept")
	}
	if a.startLog(s) {
		t.Fatal("a session was kept twice")
	}
	s.Log.Stop()
}

// TestTheLogStartsAndStopsWhileTheSessionRuns: the file is the session's, so
// 日志 → 开始记录 opens one on a running session and 停止记录 closes it, and
// what the terminal reads afterwards still arrives (ADR-71).
func TestTheLogStartsAndStopsWhileTheSessionRuns(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	a := &App{State: &ui.State{Settings: store.Settings{LogDir: dir}}}
	src := bytes.NewReader([]byte("hello\nworld"))
	s := &session.Session{Host: store.Host{Name: "box", Host: "box"}, Conn: nopWriteCloser{src}}
	c := &logConn{ReadWriteCloser: s.Conn.(io.ReadWriteCloser), log: &s.Log}

	buf := make([]byte, 5)
	if n, _ := c.Read(buf); n != 5 || string(buf) != "hello" {
		t.Fatalf("first read = %q", buf[:n])
	}
	if a.startLog(s) != true {
		t.Fatal("the log did not start")
	}
	rest := make([]byte, 8)
	if n, _ := c.Read(rest); n != 6 || string(rest[:n]) != "\nworld" {
		t.Fatalf("second read = %q", rest[:n])
	}
	path := s.Log.Path()
	s.Log.Stop()
	if s.Log.Writing() {
		t.Fatal("the log is still being kept")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "\nworld" {
		t.Fatalf("the log holds %q", got)
	}
}

// TestLogFileName: a key keeps the characters a file system takes, and the
// stamp tells two sessions of one host apart.
func TestLogFileName(t *testing.T) {
	name := logFileName("me@box:22")
	if !strings.HasPrefix(name, "me-box-22-") || !strings.HasSuffix(name, ".log") {
		t.Fatalf("logFileName = %q", name)
	}
	if strings.ContainsAny(name, "@:/?\\*") {
		t.Fatalf("logFileName kept a character a file name cannot have: %q", name)
	}
	if got := logFileName("///"); !strings.HasPrefix(got, "session-") {
		t.Fatalf("a key of nothing gave %q", got)
	}
}

// TestLogConnKeepsWhatItReads: the file holds the same bytes the terminal
// was handed, and the reader's bytes and errors come through unchanged.
func TestLogConnKeepsWhatItReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.log")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	var lg session.Log
	lg.Keep(f, path)
	src := bytes.NewReader([]byte("hello\nworld"))
	c := &logConn{ReadWriteCloser: nopWriteCloser{src}, log: &lg}
	buf := make([]byte, 5)
	if n, err := c.Read(buf); n != 5 || err != nil || string(buf) != "hello" {
		t.Fatalf("Read gave %q, %v", buf[:n], err)
	}
	rest := make([]byte, 8)
	if n, err := c.Read(rest); n != 6 || err != nil || string(rest[:n]) != "\nworld" {
		t.Fatalf("second Read gave %q, %v", rest[:n], err)
	}
	lg.Stop()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello\nworld" {
		t.Fatalf("the log holds %q", got)
	}
}

// nopWriteCloser is a reader that says Writes go nowhere and Close is done.
type nopWriteCloser struct{ r *bytes.Reader }

func (n nopWriteCloser) Read(p []byte) (int, error)  { return n.r.Read(p) }
func (n nopWriteCloser) Write(p []byte) (int, error) { return len(p), nil }
func (n nopWriteCloser) Close() error                { return nil }
