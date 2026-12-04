package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// TestTheSessionDialogShowsTheFourFields: 会话设置 is about the local shell
// itself — path, arguments, folder, tags — and says so; OK keeps the copy and
// asks the app to close the window (ADR-68).
func TestTheSessionDialogShowsTheFourFields(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &pageActions{}
	st := &State{Act: act, Tabs: session.New(), SessionOpen: true,
		SessionForm: store.Session{Program: `C:\Program Files\pwsh\pwsh.exe`, Args: "-NoLogo", Dir: `C:\src`, Tags: []string{"dev"}}}
	tt := myui.NewTester(func(c *myui.Context) { SessionView(c, st) }, 620, 560)
	for _, label := range []string{"Session settings", "Terminal path", "Terminal arguments", "Working directory", "Tags"} {
		if !tt.HasText(i18n.T(label)) {
			t.Errorf("the dialog does not say %q", label)
		}
	}
	if tt.HasText(i18n.T("Group")) || tt.HasText(i18n.T("Description")) {
		t.Errorf("the dialog shows fields it does not keep")
	}
	r, ok := tt.Find(i18n.T("OK"))
	if !ok {
		t.Fatal("no OK")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if act.saved.Program != st.SessionForm.Program || act.saved.Dir != `C:\src` || len(act.saved.Tags) != 1 {
		t.Fatalf("saved %+v, want %+v", act.saved, st.SessionForm)
	}
	if len(act.closed) != 1 || act.closed[0] != SurfaceSession {
		t.Errorf("OK asked to close %v, want [SurfaceSession]", act.closed)
	}
}

// TestTheSessionDialogAddsTags: Enter in the tag field keeps the tag, once.
func TestTheSessionDialogAddsTags(t *testing.T) {
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SessionOpen: true, SessionTagDraft: " dev "}
	st.addSessionTag()
	st.SessionTagDraft = "DEV"
	st.addSessionTag()
	if len(st.SessionForm.Tags) != 1 || st.SessionForm.Tags[0] != "dev" {
		t.Fatalf("tags are %v, want one dev", st.SessionForm.Tags)
	}
}
