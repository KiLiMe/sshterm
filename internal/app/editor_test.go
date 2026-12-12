package app

import (
	"os"
	"path/filepath"
	"sshterm/internal/session"
	"sshterm/internal/store"
	"testing"
)

// TestTheEditorReadsAndWritesALocalFile is the editor's two halves: the
// card holds what the file says, and saving puts its text back.
func TestTheEditorReadsAndWritesALocalFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("first line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := shellTabs("one")
	a.OpenEditor(path)
	if !a.EditorOpen || a.EditorText != "first line\n" || a.EditorErr != "" {
		t.Fatalf("opened %v with %q and %q", a.EditorOpen, a.EditorText, a.EditorErr)
	}
	a.EditorText = "second line\n"
	a.SaveEditor()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "second line\n" {
		t.Fatalf("the file says %q", data)
	}
	if a.EditorText != a.EditorSaved {
		t.Fatal("the card still says the text is unsaved")
	}
	a.CloseEditor()
	if a.EditorOpen || a.EditorPath != "" || a.EditorText != "" {
		t.Fatal("the card stayed open")
	}
}

// TestTheEditorSaysWhatItCouldNotRead: a path that is not there opens the
// card anyway, saying why, since a silent nothing looks like a dead window.
func TestTheEditorSaysWhatItCouldNotRead(t *testing.T) {
	a := shellTabs("one")
	a.OpenEditor(filepath.Join(t.TempDir(), "missing.txt"))
	if !a.EditorOpen || a.EditorErr == "" {
		t.Fatalf("opened %v with %q", a.EditorOpen, a.EditorErr)
	}
}

func TestEditorKeepsItsSourceWhenFocusChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := shellTabs("local")
	a.OpenEditor(path)
	a.Tabs.Add(&session.Session{Host: store.Host{Host: "disconnected.example"}})
	a.EditorText = "updated"
	a.SaveEditor()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "updated" || a.EditorErr != "" {
		t.Fatalf("contents %q, read error %v, editor error %q", got, err, a.EditorErr)
	}
	a.OpenEditor(path)
	if a.EditorErr == "" || a.EditorText != "" {
		t.Fatalf("disconnected SSH session opened the local path: %q", a.EditorText)
	}
}
