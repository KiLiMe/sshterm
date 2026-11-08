package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
)

// TestSettingsPagePicksASection draws the settings page and picks another
// section the way a click does: the row is what changes it.
func TestSettingsPagePicksASection(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New()}
	tt := myui.NewTester(func(c *myui.Context) { st.settingsPage(c) }, 860, 560)

	for _, name := range settingsSections {
		if !tt.HasText(T(name)) {
			t.Fatalf("the page does not list %q", T(name))
		}
	}
	if st.SettingsSection != 0 {
		t.Fatalf("the page starts on section %d, not General", st.SettingsSection)
	}
	r, ok := tt.Find(T("Security"))
	if !ok {
		t.Fatal("no row for Security")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if st.SettingsSection != 2 {
		t.Fatalf("Security is section %d, clicking it picked %d", 2, st.SettingsSection)
	}
}

// TestTheSettingsPageKeepsLogs: the General page offers the log folder and
// the switch that keeps sessions in it.
func TestTheSettingsPageKeepsLogs(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New()}
	tt := myui.NewTester(func(c *myui.Context) { st.settingsPage(c) }, 900, 700)
	if !tt.HasText(T("Logging")) || !tt.HasText(T("Log folder")) {
		t.Fatal("the settings page has no logging card")
	}
	if !tt.HasText(T("Keep what each session shows in a file")) {
		t.Fatal("the logging card has no switch")
	}
}

// TestTheSettingsAreATabOfTheStrip draws the settings over two sessions:
// the strip names all three, the settings' tab last, and a click on a
// session's tab brings that one back.
func TestTheSettingsAreATabOfTheStrip(t *testing.T) {
	i18n.Set("en")
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SettingsOpen: true, MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))
	st.Tabs.Add(shellSession("two"))
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	for _, want := range []string{"one", "two", i18n.T("Settings")} {
		if !tt.HasText(want) {
			t.Fatalf("the strip has no %q: %q", want, tt.Texts())
		}
	}
	r, ok := tt.Find("one")
	if !ok {
		t.Fatalf("the first tab is not there: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if st.SettingsOpen {
		t.Fatalf("the settings stayed in front after a session's tab was picked")
	}
}
