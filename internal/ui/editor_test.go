package ui

import (
	"strings"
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

func TestEditorJumpRevealsTheHitAndPlacesTheCaret(t *testing.T) {
	prefix := strings.Repeat("旧的一行\r\n", 60)
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1,
		EditorOpen: true, EditorText: prefix + "匹配", EditorSaved: prefix + "匹配", EditorJumpLine: 61}
	tt := myui.NewTester(func(c *myui.Context) { View(c, st) }, 640, 240)
	status, ok := tt.Find("No session")
	if !ok || status.Y >= 240 {
		t.Fatalf("status bar is outside the window: %+v", status)
	}
	if caret, ok := tt.TextCaret(); !ok || caret.Y < 66 || caret.Y+caret.H > status.Y {
		t.Fatalf("caret is outside the editor viewport: %+v, visible %v", caret, ok)
	}
	tt.Type("Here ")
	if st.EditorText != prefix+"Here 匹配" {
		t.Fatal("typing did not start at the matched line")
	}
}
