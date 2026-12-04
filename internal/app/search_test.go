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
