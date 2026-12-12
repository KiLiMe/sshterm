// files_test.go holds how the file panel decides whose files it lists: a
// local shell's are this machine's, and a telnet server's are none at all.
package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// filesApp is a window with one session in front and nothing else, so that
// asking it for a listing is the only thing that happens.
func filesApp(t *testing.T, h store.Host) *App {
	t.Helper()
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Tabs.Add(&session.Session{Host: h, Term: nil})
	return a
}

// TestALocalShellListsThisMachinesDisk: a local shell is this machine, so its
// file panel is this machine's disk — the listing WindTerm's local session
// shows in the same panel. Before this, every protocol but SSH answered "no
// files", which left the panel empty in exactly the session that has the
// disk under it.
func TestALocalShellListsThisMachinesDisk(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := filesApp(t, store.Host{Name: "zsh", Protocol: "shell", Command: "/bin/zsh"})
	// The listing is read off the window's thread and fills the view there:
	// the pump is the window's thread, so the flag and the view are the test's
	// own and the goroutine that read the disk only hands over a callback.
	pump := uiThread(a)
	a.OpenPath(dir)
	// The wait is the listing's own flag, not a sleep for its own sake.
	for deadline := time.Now().Add(5 * time.Second); a.State.Files.Loading; pump() {
		if time.Now().After(deadline) {
			t.Fatal("the listing never came back")
		}
		time.Sleep(time.Millisecond)
	}
	f := a.State.Files
	if f.Err != "" {
		t.Fatalf("the shell's files say %q", f.Err)
	}
	if f.Remote {
		t.Fatal("a local shell's files are called remote")
	}
	if f.Path != dir {
		t.Fatalf("the listing is of %q, want %q", f.Path, dir)
	}
	names := make([]string, 0, len(f.Entries))
	for _, e := range f.Entries {
		names = append(names, e.Name)
	}
	if len(names) != 1 || names[0] != "notes.txt" {
		t.Fatalf("the listing is %v, want notes.txt", names)
	}
	if f.Entries[0].When == "" {
		t.Fatal("the row carries no time, which the panel shows beside the size")
	}
}

// TestATelnetServerHasNoFiles: a telnet server's files are not this
// machine's, and there is no listing to show instead of them.
func TestATelnetServerHasNoFiles(t *testing.T) {
	a := filesApp(t, store.Host{Name: "bbs", Protocol: "telnet", Host: "10.0.0.9"})
	a.OpenPath("")
	f := a.State.Files
	if f.Err == "" || len(f.Entries) != 0 {
		t.Fatalf("the telnet session lists %v with note %q", f.Entries, f.Err)
	}
}

func TestFileNavigationDiscardsLateResults(t *testing.T) {
	a := filesApp(t, store.Host{Protocol: "shell"})
	uiThread(a)
	next := func() func() {
		t.Helper()
		select {
		case fn := <-a.uiQueue:
			return fn
		case <-time.After(5 * time.Second):
			t.Fatal("missing file callback")
			return nil
		}
	}
	dir := t.TempDir()
	add := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	add("target.bin")
	a.OpenPath(t.TempDir())
	late := next()
	a.RevealFile(dir, "target.bin")
	next()()
	late()
	f := &a.State.Files
	if f.Path != dir || f.Selected != 0 || !f.Reveal {
		t.Fatalf("wrong selection: %+v", f)
	}
	add("a.txt")
	a.OpenPath(dir)
	if len(f.Entries) != 0 || f.Selected != -1 {
		t.Fatal("old rows visible during navigation")
	}
	next()()
	if f.Selected != 1 {
		t.Fatalf("refresh selected row %d", f.Selected)
	}
	a.SearchFiles("target")
	late = next()
	a.SearchFiles("")
	late()
	if f.Results != nil || f.Searching || f.Selected != -1 || len(f.Entries) != 2 {
		t.Fatalf("stale search: %+v", f)
	}
	a.SearchFiles("target")
	late = next()
	a.OpenPath(t.TempDir())
	next()()
	late()
	if f.Results != nil || len(f.Entries) != 0 || f.Query != "" {
		t.Fatalf("wrong directory: %+v", f)
	}
}
