package ui

import (
	"fmt"
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"

	"github.com/egoist/mygo/ui"
)

// paletteOf draws the palette over a window that only has it.
func paletteOf(act *idle, st *State) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		if st.PaletteOpen {
			st.palette(c)
		}
	}, 700, 500)
}

// TestPaletteNarrowsToWhatIsTyped: the letters typed keep only the commands
// whose name holds them.
func TestPaletteNarrowsToWhatIsTyped(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PaletteOpen: true}
	tt := paletteOf(&idle{}, st)
	if !tt.HasText(i18n.T("New connection…")) {
		t.Fatal("the palette does not list the commands")
	}
	st.PaletteQuery = "sett"
	tt.Frame()
	if !tt.HasText(i18n.T("Settings…")) {
		t.Fatal("Settings is not left after typing sett")
	}
	if tt.HasText(i18n.T("New connection…")) {
		t.Fatal("New connection is still there after typing sett")
	}
}

// TestPaletteRunsTheCommandPicked: Enter runs the command the selection is
// on, and the palette closes.
func TestPaletteRunsTheCommandPicked(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), PaletteOpen: true, PaletteQuery: "local"}
	st.runPalette()
	if !act.local {
		t.Fatal("the local shell command did not run")
	}
	if st.PaletteOpen {
		t.Fatal("the palette stayed open after running")
	}
}

// TestPaletteRunsWhatIsClicked: a row runs its command when clicked.
func TestPaletteRunsWhatIsClicked(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), PaletteOpen: true, PaletteQuery: "split right"}
	tt := paletteOf(act, st)
	r, ok := tt.Find(i18n.T("Split right"))
	if !ok {
		t.Fatal("Split right is not in the palette")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !act.split {
		t.Fatal("clicking the row did not run the split")
	}
	if st.PaletteOpen {
		t.Fatal("the palette stayed open after the click")
	}
}

// TestPaletteNamesHowManySessionsItWouldClose: the Close all command says
// how many sessions of the window it would close.
func TestPaletteNamesHowManySessionsItWouldClose(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New()}
	st.Tabs.Add(shellSession("one"))
	st.Tabs.Add(shellSession("two"))
	want := fmt.Sprintf(i18n.T("Close all %d sessions in this window"), 2)
	for _, cmd := range st.commands() {
		if cmd.label == want {
			return
		}
	}
	t.Fatalf("the palette does not name the two sessions: %v", st.commands())
}

// TestPaletteSaysWhenNothingIsLeft: a word no command holds says so.
func TestPaletteSaysWhenNothingIsLeft(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PaletteOpen: true, PaletteQuery: "zzzz"}
	tt := paletteOf(&idle{}, st)
	if !tt.HasText(i18n.T("No command by that name.")) {
		t.Fatal("the palette does not say that nothing is left")
	}
}

// TestPaletteGroupsWhatItLists: a group's name heads the rows it holds.
func TestPaletteGroupsWhatItLists(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PaletteOpen: true, PaletteQuery: "close"}
	tt := paletteOf(&idle{}, st)
	if !tt.HasText(i18n.T("Window")) {
		t.Fatal("the rows are not headed by their group")
	}
	if tt.HasText(i18n.T("View")) {
		t.Fatal("a group with nothing left is still headed")
	}
}

// TestPaletteFollowsThePickPastTheRows: the arrows reach the tail of the
// list, and the window scrolls so the pick stays in it.
func TestPaletteFollowsThePickPastTheRows(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), PaletteOpen: true, PaletteAt: 12}
	tt := paletteOf(&idle{}, st)
	picked := st.paletteHits()[st.PaletteAt].label
	if !tt.HasText(picked) {
		t.Fatalf("the pick %q is out of the window", picked)
	}
	if tt.HasText(i18n.T("New connection…")) {
		t.Fatal("the window did not scroll past the first rows")
	}
}

// TestEscapeClosesThePalette: Escape, from the field, puts the palette away.
func TestEscapeClosesThePalette(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), PaletteOpen: true}
	tt := paletteOf(&idle{}, st)
	tt.Key(0, ui.KeyEscape)
	if st.PaletteOpen {
		t.Fatal("Escape left the palette open")
	}
}
