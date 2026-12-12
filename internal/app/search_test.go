package app

import (
	"os"
	"path/filepath"
	"testing"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// TestFilterTypesTakesSuffixesAndTypes: what the types box may say, and
// what it means.
func TestFilterTypesTakesSuffixesAndTypes(t *testing.T) {
	cases := []struct {
		name, types string
		want        bool
	}{
		{"main.go", "", true},
		{"main.go", "*", true},
		{"main.go", "*.go", true},
		{"main.go", "go", true},
		{"main.go", ".go", true},
		{"main.go", "*.log", false},
		{"build/server.log", "*.log", true},
		{"build/server.log", "*/*.log", true},
		{"a.md", "*.md, *.go", true},
	}
	for _, c := range cases {
		if got := filterTypes(c.name, c.types); got != c.want {
			t.Errorf("filterTypes(%q, %q) = %v", c.name, c.types, got)
		}
	}
}

// TestSearchContentsAnswersTheLines: a walk over a folder on this machine
// finds the lines and numbers them, and only looks at the types asked for.
func TestSearchContentsAnswersTheLines(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\n// need me\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("need me too\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "hidden.go"), []byte("need me in git\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	a := &App{State: &ui.State{Tabs: session.New()}}
	s := &session.Session{Host: store.Host{Name: "here", Protocol: "shell", Shell: "pwsh"}}

	hits, err := a.searchContents(s, dir, "need me", true, false, "*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Line != 3 || hits[0].Text != "// need me" {
		t.Fatalf("hits = %+v", hits)
	}

	all, err := a.searchContents(s, dir, "need me", true, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("with hidden files there are three: %+v", all)
	}
}

func TestSearchContentsReportsInvalidRoot(t *testing.T) {
	a := &App{}
	s := &session.Session{Host: store.Host{Protocol: "shell"}}
	if _, err := a.searchContents(s, filepath.Join(t.TempDir(), "missing"), "needle", true, false, ""); err == nil {
		t.Fatal("searching a missing folder should report a directory error")
	}
}

func TestRunSearchKeepsAnInFlightSearchAndClearsOldHitsOnRetry(t *testing.T) {
	a := &App{State: &ui.State{Tabs: session.New(), SearchRunning: true,
		SearchHits: []store.SearchHit{{Path: "old.txt"}}, SearchAt: 0}}
	a.RunSearch()
	if len(a.SearchHits) != 1 || a.SearchNote != "" {
		t.Fatal("repeat submission changed the running search")
	}
	a.SearchRunning = false
	a.RunSearch()
	if len(a.SearchHits) != 0 || a.SearchAt != -1 || a.SearchNote == "" {
		t.Fatal("invalid retry should clear old hits and explain the problem")
	}
}

func TestSearchHitUsesItsSourceSessionAndLine(t *testing.T) {
	a := shellTabs("here")
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("first\nmatch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.searchSession = a.Tabs.Active()
	a.SearchHits = []store.SearchHit{{Path: path, Line: 2}}
	a.OpenSearchHit(0)
	if !a.EditorOpen || a.EditorPath != path || a.EditorJumpLine != 2 {
		t.Fatalf("editor opened %q at line %d", a.EditorPath, a.EditorJumpLine)
	}
	a.CloseEditor()
	a.Tabs.Add(&session.Session{Host: store.Host{Protocol: "shell", Name: "other"}})
	a.OpenSearchHit(0)
	if a.EditorOpen || a.SearchNote == "" {
		t.Fatal("a hit from the old session can still open after switching tabs")
	}
}
