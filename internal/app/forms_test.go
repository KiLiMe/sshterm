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

// TestSavingAConnectionDoesNotDialIt: the form's Save only keeps the host and
// closes the window, whether or not the host can be reached (ADR-85).
func TestSavingAConnectionDoesNotDialIt(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Tabs.Add(&session.Session{Host: store.Host{
		Name: "box", Host: "box.example", User: "user", Port: 2222, Protocol: "telnet",
	}})
	a.SaveSessionAs()
	if !a.Adding {
		t.Fatal("the form is not up")
	}
	a.SaveForm()
	if a.Adding || a.Edit != -1 {
		t.Fatalf("the form is still up: adding=%v edit=%d", a.Adding, a.Edit)
	}
	if got := len(a.Hosts); got != 1 {
		t.Fatalf("%d hosts were kept, want the one the form held", got)
	}
	if got, want := len(a.All()), 1; got != want {
		t.Fatalf("%d sessions after Save only, want the %d that were there: saving dialed the host", got, want)
	}
}

// TestSaveAndConnectKeepsTheHost: the other press keeps the same host and
// closes the form; what it does past that is dialing, which needs a terminal
// and is not what this test is about (ADR-85).
func TestSaveAndConnectKeepsTheHost(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Adding, a.Edit, a.NewTab = true, -1, ui.TabTCP
	a.Form.Name, a.Form.Host, a.Form.Port = "box", "127.0.0.1", "9"
	a.Submit()
	if a.Adding || a.Edit != -1 {
		t.Fatalf("the form is still up: adding=%v edit=%d", a.Adding, a.Edit)
	}
	if got := len(a.Hosts); got != 1 {
		t.Fatalf("%d hosts were kept, want one", got)
	}
}

// TestAPasswordThatCannotBeSealedKeepsTheOldOne: a locked vault is a reason to
// ask, not a reason to forget — the save stops and says so, and the row keeps
// the secret it had (ADR-85).
func TestAPasswordThatCannotBeSealedKeepsTheOldOne(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Settings.Vault, a.Settings.SavePasswords = true, true
	a.Hosts = []store.Host{{
		Name: "box", Host: "box.example", User: "user", Protocol: "ssh", Secret: "loc1:kept",
	}}
	a.Adding, a.Edit, a.NewTab = true, 0, ui.TabSSH
	a.Form = formOfHost(a.Hosts[0])
	a.Form.Password = "new-password"
	a.SaveForm()
	if !a.Adding {
		t.Fatal("the form closed on a password it could not keep")
	}
	if a.FormErr == "" {
		t.Fatal("the form said nothing about the locked vault")
	}
	if got := a.Hosts[0].Secret; got != "loc1:kept" {
		t.Fatalf("the row's secret is %q, want the one it had", got)
	}
}

// TestAPasswordIsNotKeptWhenTheSettingSaysNo: the box that keeps passwords off
// leaves the row's own secret alone, typed or not.
func TestAPasswordIsNotKeptWhenTheSettingSaysNo(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Settings.SavePasswords = false
	a.Hosts = []store.Host{{
		Name: "box", Host: "box.example", User: "user", Protocol: "ssh", Secret: "loc1:kept",
	}}
	a.Adding, a.Edit, a.NewTab = true, 0, ui.TabSSH
	a.Form = formOfHost(a.Hosts[0])
	a.Form.Password = "new-password"
	a.SaveForm()
	if a.Adding {
		t.Fatalf("the form did not close: %q", a.FormErr)
	}
	if got := a.Hosts[0].Secret; got != "loc1:kept" {
		t.Fatalf("the row's secret is %q, want the one it had", got)
	}
}

// TestAPasswordTypedIsSealed: with the setting on and no vault, the typed
// password replaces what the row had, sealed.
func TestAPasswordTypedIsSealed(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Settings.SavePasswords = true
	a.Hosts = []store.Host{{
		Name: "box", Host: "box.example", User: "user", Protocol: "ssh", Secret: "loc1:kept",
	}}
	a.Adding, a.Edit, a.NewTab = true, 0, ui.TabSSH
	a.Form = formOfHost(a.Hosts[0])
	a.Form.Password = "new-password"
	a.SaveForm()
	if a.Adding {
		t.Fatalf("the form did not close: %q", a.FormErr)
	}
	got := a.Hosts[0].Secret
	if got == "" || got == "loc1:kept" || got == "new-password" {
		t.Fatalf("the row's secret is %q, want the typed password sealed", got)
	}
}
