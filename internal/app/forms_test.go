package app

import (
	"slices"
	"testing"

	mygo "github.com/egoist/mygo"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// TestTheWindowsAreTheOnesThatAreOpen: the app's own windows are a list, not a
// single "current" one (ADR-67), and the control interface is told all of them,
// in a fixed order, so a script's answer does not depend on map iteration.
func TestTheWindowsAreTheOnesThatAreOpen(t *testing.T) {
	a := &App{State: &ui.State{}}
	if got := a.Windows(); len(got) != 0 {
		t.Fatalf("no window is open, Windows() said %v", got)
	}
	if got, want := a.DialogName(), ""; got != want {
		t.Fatalf("DialogName() = %q, want %q", got, want)
	}

	a.forms = map[form]*mygo.Window{
		formAbout:   {},
		formConnect: {},
		formImport:  {},
	}
	if got, want := a.Windows(), []string{"connection", "about", "import"}; !slices.Equal(got, want) {
		t.Fatalf("Windows() = %v, want %v", got, want)
	}
	// DialogName keeps answering the one a script that knew the old shape
	// expects, from the state the window stands for.
	a.Adding = true
	if got, want := a.DialogName(), "connection"; got != want {
		t.Fatalf("DialogName() = %q, want %q", got, want)
	}
}

// TestClosingAWindowThatIsNotOpenIsQuiet: Escape and ✕ both ask the app to
// close a window (ADR-67), and a second Escape arrives after the window is
// gone. It must not panic, and must not put state back twice: the flags are
// left alone when there is no window to report as closed.
func TestClosingAWindowThatIsNotOpenIsQuiet(t *testing.T) {
	a := &App{State: &ui.State{}}
	a.CloseSurface(ui.SurfaceAbout)
	a.CloseSurface(ui.SurfaceConnect)
	if len(a.Windows()) != 0 {
		t.Fatalf("Windows() = %v", a.Windows())
	}
}

// TestSaveSessionAsStartsTheFormOnTheSession: 保存会话 opens the form with
// what the session in front was dialed with, as a host the panel does not
// have yet, on the tab of its protocol.
func TestSaveSessionAsStartsTheFormOnTheSession(t *testing.T) {
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Tabs.Add(&session.Session{Host: store.Host{
		Name: "box", Host: "box.example", User: "user", Port: 2222, Protocol: "telnet",
	}})
	a.SaveSessionAs()

	if a.Edit != -1 {
		t.Fatalf("the form edits the host at %d, not a new one", a.Edit)
	}
	if a.Form.Name != "box" || a.Form.Host != "box.example" || a.Form.User != "user" || a.Form.Port != "2222" {
		t.Fatalf("the form holds %+v", a.Form)
	}
	if a.NewTab != ui.TabTelnet {
		t.Fatalf("the form opens on tab %d", a.NewTab)
	}
	if !a.Adding {
		t.Fatal("the form is not added")
	}
	// Nothing to save, nothing to open.
	empty := &App{State: &ui.State{Tabs: session.New()}}
	empty.SaveSessionAs()
	if empty.Adding {
		t.Fatal("a window with no session opened a form")
	}
}

// TestEveryWindowHasATitleOfItsOwn: the desktop draws the title bar now
// (ADR-73), so its title is the only thing saying what a window is — and it is
// made when the window opens, because 新建连接 is 新建会话 or 编辑连接 depending
// on the form it holds.
func TestEveryWindowHasATitleOfItsOwn(t *testing.T) {
	a := &App{State: &ui.State{}}
	for _, f := range []form{formAbout, formConnect, formTunnels, formSettings, formSession, formImport} {
		if got := a.specOf(f).title(a); got == "" {
			t.Fatalf("%v has no title for the desktop's bar", f)
		}
	}
	a.Edit = 0
	if got, want := a.specOf(formConnect).title(a), ui.T("Edit connection"); got != want {
		t.Fatalf("the form for a host that exists is titled %q, want %q", got, want)
	}
}
