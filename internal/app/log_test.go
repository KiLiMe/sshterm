package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	src := bytes.NewReader([]byte("hello\nworld"))
	c := &logConn{ReadWriteCloser: nopWriteCloser{src}, f: f}
	buf := make([]byte, 5)
	if n, err := c.Read(buf); n != 5 || err != nil || string(buf) != "hello" {
		t.Fatalf("Read gave %q, %v", buf[:n], err)
	}
	rest := make([]byte, 8)
	if n, err := c.Read(rest); n != 6 || err != nil || string(rest[:n]) != "\nworld" {
		t.Fatalf("second Read gave %q, %v", rest[:n], err)
	}
	f.Close()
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
