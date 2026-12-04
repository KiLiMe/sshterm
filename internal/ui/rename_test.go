package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"

	myui "github.com/egoist/mygo/ui"
)

// TestTheRenameBoxSavesWhatIsTyped: the dialog names the tab it renames and
// hands what is typed to SaveRename, which is what the app keeps.
func TestTheRenameBoxSavesWhatIsTyped(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, RenameOpen: true, RenameText: "build"}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	if !tt.HasText(i18n.T("Rename tab")) {
		t.Fatal("the box does not say what it is")
	}
	r, ok := tt.Find(i18n.T("Save"))
	if !ok {
		t.Fatal("the box has no save button")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if !act.renamedSaved {
		t.Fatalf("save did not reach the app; texts=%q rect=%+v", tt.Texts(), r)
	}
}
