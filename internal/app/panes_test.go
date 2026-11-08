package app

import (
	"testing"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// shellTabs is an app with a pane of shell tabs, which need no connection.
func shellTabs(names ...string) *App {
	a := &App{State: &ui.State{Tabs: session.New()}}
	for _, name := range names {
		a.Tabs.Add(&session.Session{Host: store.Host{Name: name, Protocol: "shell", Shell: "pwsh"}})
	}
	return a
}

// TestCloseOthersKeepsTheTabItWasOfferedOn is the menu item on a tab: the
// one the pointer was on stays, in front, and the rest of the pane goes.
func TestCloseOthersKeepsTheTabItWasOfferedOn(t *testing.T) {
	a := shellTabs("one", "two", "three")
	a.CloseOthers(0, 1)

	p := a.PaneAt(0)
	if p == nil {
		t.Fatal("the pane went with its tabs")
	}
	if len(p.Tabs) != 1 {
		t.Fatalf("%d tabs left, want 1", len(p.Tabs))
	}
	if got := p.Tabs[0].Host.Name; got != "two" {
		t.Errorf("kept %q, want two", got)
	}
	if p.Current != 0 {
		t.Errorf("the kept tab is at %d, not in front", p.Current)
	}
}

// TestCloseRightKeepsWhatIsToTheLeft is the other item: the tabs after the
// one the menu was on go, the ones before it stay.
func TestCloseRightKeepsWhatIsToTheLeft(t *testing.T) {
	a := shellTabs("one", "two", "three")
	a.CloseRight(0, 0)

	p := a.PaneAt(0)
	if p == nil || len(p.Tabs) != 1 {
		t.Fatalf("the pane or its tab went: %v", p)
	}
	if got := p.Tabs[0].Host.Name; got != "one" {
		t.Errorf("kept %q, want one", got)
	}
}
