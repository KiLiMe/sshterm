package ui

import (
	"fmt"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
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

// TestTheAdvancedSectionShowsWhereTheFilesAre: the section names both
// folders, shows where each is, and offers the two buttons that open them
// and the one that starts over from the defaults.
func TestTheAdvancedSectionShowsWhereTheFilesAre(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SettingsSection: SettingsSectionOf("Advanced"),
		SettingsDir: `C:\Users\me\AppData\Roaming\sshterm`,
		ProgramDir:  `C:\Program Files\sshterm`}
	// Tall enough for the whole section: the probe card sits above the
	// folders and the reset card, and a card below the foot is a card the
	// pointer cannot reach.
	tt := myui.NewTester(func(c *myui.Context) { st.settingsPage(c) }, 900, 760)
	for _, want := range []string{i18n.T("Settings folder"), i18n.T("Program folder"),
		st.SettingsDir, st.ProgramDir, i18n.T("Delete settings.json"), i18n.T("Delete and restart")} {
		if !tt.HasText(want) {
			t.Fatalf("the advanced section has no %q: %q", want, tt.Texts())
		}
	}
	// The first Open is the settings folder's, the second the program's.
	r, ok := tt.Find(i18n.T("Open"))
	if !ok {
		t.Fatalf("no button opens the settings folder: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if act.folder != "settings" {
		t.Fatalf("the first Open opened %q", act.folder)
	}
	r, ok = tt.Find(i18n.T("Delete and restart"))
	if !ok {
		t.Fatalf("no button deletes the settings: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if act.reset {
		t.Fatal("the first click deleted the settings without asking")
	}
	// It asks now: the question is on the card, a Cancel is beside the
	// button, and only the second click deletes anything.
	if !tt.HasText(i18n.T("Delete settings.json and start again? The hosts, the snippets and the rest stay.")) {
		t.Fatalf("the card does not ask: %q", tt.Texts())
	}
	if !tt.HasText(i18n.T("Cancel")) {
		t.Fatalf("the question has no way out: %q", tt.Texts())
	}
	r, ok = tt.Find(i18n.T("Delete and restart"))
	if !ok {
		t.Fatalf("the question lost its button: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !act.reset {
		t.Fatal("the second click asked for no reset")
	}
}

// TestCancelPutsTheResetQuestionAway: Cancel leaves the file alone and the
// card as it was, and a click on another section does the same.
func TestCancelPutsTheResetQuestionAway(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SettingsSection: SettingsSectionOf("Advanced"), ResetAsk: true}
	tt := myui.NewTester(func(c *myui.Context) { st.settingsPage(c) }, 900, 620)
	r, ok := tt.Find(i18n.T("Cancel"))
	if !ok {
		t.Fatalf("the question has no Cancel: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if st.ResetAsk || act.reset {
		t.Fatalf("Cancel left the question at %v and reset %v", st.ResetAsk, act.reset)
	}
	if tt.HasText(i18n.T("Delete settings.json and start again? The hosts, the snippets and the rest stay.")) {
		t.Fatal("the card still asks after Cancel")
	}
	// Going to another section drops the question too.
	st.ResetAsk = true
	r, ok = tt.Find(i18n.T("Panel"))
	if !ok {
		t.Fatalf("no section list: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if st.ResetAsk {
		t.Fatal("the question followed the pointer to the Panel section")
	}
}

// TestTheSettingsAreAWindowOfTheirOwn: the settings are not a tab of the strip
// any more (ADR-67). The strip names the sessions and nothing else, and a press
// on a session's tab neither shuts the settings nor writes them: the window is
// what closes them.
func TestTheSettingsAreAWindowOfTheirOwn(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SettingsOpen: true, PanelOpen: true, MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))
	st.Tabs.Add(shellSession("two"))
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	for _, want := range []string{"one", "two"} {
		if !tt.HasText(want) {
			t.Fatalf("the strip has no %q: %q", want, tt.Texts())
		}
	}
	if tt.HasText(i18n.T("Settings")) {
		t.Fatalf("the strip still names the settings: %q", tt.Texts())
	}
	r, ok := tt.Find("one")
	if !ok {
		t.Fatalf("the first tab is not there: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !st.SettingsOpen {
		t.Fatal("picking a session's tab shut the settings window")
	}
	if act.settingsSaved {
		t.Fatal("picking a session's tab wrote the settings")
	}
}

// TestTheSettingsWindowClosesItself: Escape drops what the page changed, as
// Cancel does, and asks the app to close the window it opened (ADR-67); its ✕
// is the desktop's (ADR-73), and the app settles the same thing when it fires
// (forms.go).
func TestTheSettingsWindowClosesItself(t *testing.T) {
	english(t)
	act := &pageActions{}
	st := &State{Act: act}
	st.Settings = store.Settings{Lang: "en"}
	st.SettingsBefore = st.Settings
	tt := myui.NewTester(func(c *myui.Context) { SettingsView(c, st) }, 900, 680)
	if !tt.HasText(i18n.T("General")) {
		t.Fatalf("the window has no sections, texts were %q", tt.Texts())
	}
	tt.Key(0, myui.KeyEscape)
	tt.Frame()
	if len(act.closed) != 1 || act.closed[0] != SurfaceSettings {
		t.Fatalf("Escape asked to close %v, want [SurfaceSettings]", act.closed)
	}
}

// TestClosingWithoutAButtonIsACancel: the ✕ of a window whose title bar is the
// desktop's (ADR-73) arrives with no press of Cancel or OK, and a close that is
// not OK is a Cancel: the copy goes back. A close that kept them has already
// moved the copy on, so the same call after it has nothing to undo.
func TestClosingWithoutAButtonIsACancel(t *testing.T) {
	act := &pageActions{}
	st := &State{Act: act}
	st.Settings = store.Settings{Palette: "light"}
	st.SettingsBefore = st.Settings
	st.Settings.Palette = "dark"
	st.ResetAsk = true
	st.ProbeNote = "found two"

	st.RestoreSettings()
	if st.Settings.Palette != "light" {
		t.Fatalf("the ✕ kept the theme %q, want the one the window opened with", st.Settings.Palette)
	}
	if st.ResetAsk || st.ProbeNote != "" {
		t.Fatalf("the ✕ left reset %v and note %q", st.ResetAsk, st.ProbeNote)
	}
	if act.settingsSaved {
		t.Fatal("the ✕ wrote what the page changed")
	}

	// OK settles them: the copy is what was kept, and the call after it puts
	// nothing back.
	st.Settings.Palette = "dark"
	st.CloseSettings(true)
	st.RestoreSettings()
	if st.Settings.Palette != "dark" {
		t.Fatalf("the call after OK put back %q, want what OK kept", st.Settings.Palette)
	}
}

// TestPickingATabLeavesASessionWindowAlone: 会话设置 is a window of its own
// (ADR-68), so a click on a session's tab brings that session to the front and
// nothing else — the draft is not a tab's business, and it is not saved.
func TestPickingATabLeavesASessionWindowAlone(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &pageActions{}
	st := &State{Act: act, Tabs: session.New(), SessionOpen: true, PanelOpen: true, MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	r, ok := tt.Find("one")
	if !ok {
		t.Fatalf("the tab is not there: %q", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if len(act.closed) != 0 {
		t.Fatalf("picking a tab closed %v", act.closed)
	}
	if act.saved.Program != "" || act.saved.Dir != "" || len(act.saved.Tags) != 0 {
		t.Fatalf("picking a tab saved the form: %+v", act.saved)
	}
}

// TestTheSettingsLeaveThePanelBe: the settings are a tab of the panes' room,
// so the panel keeps its view beside them — opening them used to take the
// panel away and bring the saved connections back.
func TestTheSettingsLeaveThePanelBe(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SettingsOpen: true, PanelOpen: true,
		PanelView: ViewFiles, PanelDock: "left", MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	if !tt.HasText("FILES") {
		t.Fatalf("the panel is not beside the settings: %q", tt.Texts())
	}
	if tt.HasText("SAVED CONNECTIONS") {
		t.Fatalf("the panel went back to the saved connections: %q", tt.Texts())
	}
}

// TestTheSessionSettingsHaveAWindowOfTheirOwn: 会话设置 is not a tab of the
// strip any more (ADR-68). Its ✕ is the desktop's and Escape is the page's
// (ADR-73), and the strip keeps saying only "one" while it is up.
func TestTheSessionSettingsHaveAWindowOfTheirOwn(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &pageActions{}
	st := &State{Act: act, Tabs: session.New(), SessionOpen: true, MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(shellSession("one"))

	tt := myui.NewTester(func(c *myui.Context) { SessionView(c, st) }, 620, 560)
	tt.Key(0, myui.KeyEscape)
	tt.Frame()
	if len(act.closed) != 1 || act.closed[0] != SurfaceSession {
		t.Fatalf("Escape asked to close %v, want [SurfaceSession]", act.closed)
	}

	// The strip of the window beside it is the sessions', not the page's.
	main := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	if !main.HasText("one") {
		t.Fatalf("the strip has no session: %q", main.Texts())
	}
	if main.HasText(i18n.T("Session settings")) {
		t.Fatalf("the session settings are still a tab: %q", main.Texts())
	}
}

// TestTheProbeButtonSaysWhatItFound: the advanced section's probe asks the app
// for this machine's shells and says what it found, and says nothing else
// afterwards — the note replaces the explanation of the button.
func TestTheProbeButtonSaysWhatItFound(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{found: 4, added: 1}
	st := &State{Act: act, Tabs: session.New(), SettingsSection: SettingsSectionOf("Advanced")}
	tt := myui.NewTester(func(c *myui.Context) { st.settingsPage(c) }, 900, 620)
	if !tt.HasText(i18n.T("Probe the shells again")) {
		t.Fatalf("the section has no probe row: %q", tt.Texts())
	}
	if err := tt.Click(i18n.T("Probe")); err != nil {
		t.Fatalf("no button probes: %v", err)
	}
	if !act.probed {
		t.Fatal("the button did not ask the app")
	}
	want := fmt.Sprintf(i18n.T("This machine has %d shells: %d added."), 4, 1)
	if !tt.HasText(want) {
		t.Fatalf("the section does not say %q: %q", want, tt.Texts())
	}

	// A second probe with nothing new says so instead.
	act.added = 0
	if err := tt.Click(i18n.T("Probe")); err != nil {
		t.Fatalf("no button probes: %v", err)
	}
	want = fmt.Sprintf(i18n.T("This machine has %d shells, none new."), 4)
	if !tt.HasText(want) {
		t.Fatalf("the section does not say %q: %q", want, tt.Texts())
	}
}

// TestTheGoneShellsRowSaysWhichAndDeletesThem: shells probing hid are named on
// the card, and the button beside them asks the app to delete the rows.
func TestTheGoneShellsRowSaysWhichAndDeletesThem(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{dropped: 2}
	st := &State{Act: act, Tabs: session.New(), SettingsSection: SettingsSectionOf("Advanced")}
	st.Hosts = []host{
		{Name: "bash", Protocol: "shell", Command: "/bin/bash", Discovered: true},
		{Name: "zsh", Protocol: "shell", Command: "/bin/zsh", Discovered: true, Hidden: true},
		{Name: "fish", Protocol: "shell", Command: "/usr/bin/fish", Discovered: true, Hidden: true},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.settingsPage(c) }, 900, 760)
	want := fmt.Sprintf(i18n.T("%d shells are gone from this machine"), 2)
	if !tt.HasText(want) {
		t.Fatalf("the card does not say %q: %q", want, tt.Texts())
	}
	// The names are on the card, so the user knows what goes.
	note := fmt.Sprintf(i18n.T("Probing hid the rows of %s instead of deleting them: reinstall a shell and probing brings its row back. Deleting the rows is what this button does."), "fish, zsh")
	if !tt.HasText(note) {
		t.Fatalf("the card does not name the shells: %q", tt.Texts())
	}
	if err := tt.Click(i18n.T("Delete the rows")); err != nil {
		t.Fatalf("no button deletes the rows: %v", err)
	}
	if !act.forgot {
		t.Fatal("the button did not ask the app")
	}
	if got := fmt.Sprintf(i18n.T("%d shells were deleted."), 2); !tt.HasText(got) {
		t.Fatalf("the card does not say %q: %q", got, tt.Texts())
	}
}

// TestNoGoneRowWithoutGoneShells: a panel with nothing hidden has no delete
// row, so the button cannot be pressed on an empty list.
func TestNoGoneRowWithoutGoneShells(t *testing.T) {
	i18n.Set("en")
	defer i18n.Set(i18n.Lang())
	st := &State{Act: &idle{}, Tabs: session.New(), SettingsSection: SettingsSectionOf("Advanced")}
	st.Hosts = []host{{Name: "bash", Protocol: "shell", Command: "/bin/bash", Discovered: true}}
	tt := myui.NewTester(func(c *myui.Context) { st.settingsPage(c) }, 900, 760)
	if tt.HasText(i18n.T("Delete the rows")) {
		t.Fatalf("the card offers to delete nothing: %q", tt.Texts())
	}
}
