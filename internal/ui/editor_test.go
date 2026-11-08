package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"

	myui "github.com/egoist/mygo/ui"
)

// TestTheEditorCardShowsItsFile: the card names the path, says unsaved when
// the text has moved, and keeps the place where the text goes.
func TestTheEditorCardShowsItsFile(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, EditorOpen: true,
		EditorPath: `C:\src\main.go`, EditorText: "package main", EditorSaved: "package main"}
	draw := func() *myui.Tester {
		return myui.NewTester(func(c *myui.Context) { st.work(c) }, 800, 600)
	}
	tt := draw()
	if !tt.HasText(`C:\src\main.go`) {
		t.Fatal("the card does not name the file")
	}
	if tt.HasText(i18n.T("Unsaved")) {
		t.Fatal("a file just read is not unsaved")
	}
	st.EditorText = "package main\n\nfunc main() {}"
	if !draw().HasText(i18n.T("Unsaved")) {
		t.Fatal("the card does not say the text has moved")
	}
}
