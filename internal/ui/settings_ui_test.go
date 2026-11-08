package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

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
