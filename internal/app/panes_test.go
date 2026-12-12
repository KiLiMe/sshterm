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

// TestMovingATabKeepsTheFrontOne drags a tab along its strip: the order
// changes and the tab that was in front is still in front.
func TestMovingATabKeepsTheFrontOne(t *testing.T) {
	a := shellTabs("one", "two", "three")
	p := a.PaneAt(0)
	p.Current = 2
	a.MoveTab(0, 0, 2)
	got := ""
	for i, s := range p.Tabs {
		if i > 0 {
			got += ","
		}
		got += s.Host.Name
	}
	if got != "two,three,one" {
		t.Fatalf("after the move the tabs are %s, want two,three,one", got)
	}
	if p.At().Host.Name != "three" {
		t.Fatalf("the tab in front is %q, want three", p.At().Host.Name)
	}
}

// TestRenamingATabCallsItWhatTheBoxSays: the box opens with the name the
// tab has, and saving keeps what was typed, in that tab only.
func TestRenamingATabCallsItWhatTheBoxSays(t *testing.T) {
	a := shellTabs("one", "two")
	key := a.PaneAt(0).Tabs[0].Key()
	a.OpenRename(key)
	if !a.RenameOpen || a.RenameKey != key || a.RenameText != "one" {
		t.Fatalf("opened %v on %q saying %q", a.RenameOpen, a.RenameKey, a.RenameText)
	}
	a.RenameText = "build"
	a.SaveRename()
	if a.RenameOpen {
		t.Fatal("the box stayed open")
	}
	if got := a.PaneAt(0).Tabs[0].TabLabel(); got != "build" {
		t.Fatalf("the tab says %q", got)
	}
	if got := a.PaneAt(0).Tabs[1].TabLabel(); got != "two" {
		t.Fatalf("the other tab says %q", got)
	}
	a.OpenRename(a.PaneAt(0).Tabs[0].Key())
	a.RenameText = ""
	a.SaveRename()
	if got := a.PaneAt(0).Tabs[0].TabLabel(); got != "one" {
		t.Fatalf("clearing the name left %q", got)
	}
}

// TestAPinnedTabGoesFirstAndOutlivesCloseOthers: pinning pulls the tab to
// the front of its pane, and Close others leaves it alone.
func TestAPinnedTabGoesFirstAndOutlivesCloseOthers(t *testing.T) {
	a := shellTabs("one", "two", "three")
	a.PaneAt(0).Current = 2
	a.TogglePin(0, 2)
	p := a.PaneAt(0)
	if got := p.Tabs[0].TabLabel(); got != "three" {
		t.Fatalf("the pinned tab is not first: %q", got)
	}
	if p.At().TabLabel() != "three" {
		t.Fatal("pinning moved the tab in front")
	}
	a.CloseOthers(0, 1)
	p = a.PaneAt(0)
	left := []string{}
	for _, s := range p.Tabs {
		left = append(left, s.TabLabel())
	}
	if len(left) != 2 || left[0] != "three" || left[1] != "one" {
		t.Fatalf("close others left %q", left)
	}
	a.TogglePin(0, 0)
	if a.PaneAt(0).Tabs[0].Pinned() {
		t.Fatal("unpinning left the tab pinned")
	}
}

// TestOpeningASessionLeavesThePage: the settings (and 会话设置) take the place
// of the terminals, so a tab opened or brought to front must not stay behind
// them — the tab strip's click and the panel's both land on the session that
// was asked for, and the settings are written on the way out.
func TestOpeningASessionLeavesThePage(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := shellTabs("one")
	a.State.Act = a
	a.SettingsOpen = true
	a.SessionOpen = true

	if !a.Show(a.PaneAt(0).Tabs[0].ID()) {
		t.Fatal("the tab was not found")
	}
	if a.SettingsOpen || a.SessionOpen {
		t.Fatalf("settings %v, session form %v: a page is still in front of the tab", a.SettingsOpen, a.SessionOpen)
	}
}

func TestPanelQueryCountsVisibleTagMatches(t *testing.T) {
	a := shellTabs()
	a.Hosts = []store.Host{{Name: "web", Tags: []string{"prod"}}, {Name: "prod-shell", Hidden: true}, {Name: "prod-db", Hidden: true}}
	result, err := findTool("panel.query").fn(a, map[string]any{"text": "prod"})
	if err != nil {
		t.Fatal(err)
	}
	if got := result.(map[string]any)["shown"]; got != 1 {
		t.Fatalf("shown = %v, want 1", got)
	}
}
