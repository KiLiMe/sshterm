package ui

import (
	"strings"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// TestEveryFamilyHasBothLooks checks the materials the menu offers: each
// family three times — dark, light and following the system — with the key
// and the flag agreeing.
func TestEveryFamilyHasBothLooks(t *testing.T) {
	list := palettes()
	if len(list) != 3*len(families()) {
		t.Fatalf("%d palettes, %d families", len(list), len(families()))
	}
	seen := map[string]bool{}
	for _, p := range list {
		if seen[p.key] {
			t.Errorf("%s twice", p.key)
		}
		seen[p.key] = true
		if p.auto {
			if !strings.HasSuffix(p.key, "-auto") {
				t.Errorf("%s follows without saying so", p.key)
			}
			continue
		}
		if got, want := p.theme.Dark, strings.HasSuffix(p.key, "-dark"); got != want {
			t.Errorf("%s: Dark %v", p.key, got)
		}
	}
	for _, p := range PaletteNames() {
		if p != "" && !seen[p] {
			t.Errorf("PaletteNames has %q, the list does not", p)
		}
	}
}

// TestTheWindowThemeFollowsTheKey is the rule the window follows: the theme
// the settings name, and the default look in the system's own mode for none or
// for a name nobody knows.
func TestTheWindowThemeFollowsTheKey(t *testing.T) {
	if got, want := stTheme("nord-dark").windowTheme(true), palettes()[3].theme; got != want {
		t.Errorf("nord-dark: %v, want %v", got, want)
	}
	if got, want := stTheme("nord-light").windowTheme(false), palettes()[4].theme; got != want {
		t.Errorf("nord-light: %v, want %v", got, want)
	}
	if got, want := stTheme("").windowTheme(true), defaultLook(true); got != want {
		t.Errorf("an empty name on a dark system: %v, want the default look", got)
	}
	if got, want := stTheme("no-such").windowTheme(true), defaultLook(true); got != want {
		t.Errorf("an unknown name: %v, want the default look", got)
	}
}

// TestTheDefaultLookFollowsTheSystem is a fresh install: no palette named, and
// the window wears the default look's dark half on a dark system and its light
// half on a light one — WindTerm's dark UI in both, one of them white.
func TestTheDefaultLookFollowsTheSystem(t *testing.T) {
	if !defaultLook(true).Dark {
		t.Error("the default look's dark half is not dark")
	}
	if defaultLook(false).Dark {
		t.Error("the default look's light half is dark")
	}
	if got, want := stTheme("").windowTheme(false), defaultLook(false); got != want {
		t.Errorf("an empty name on a light system: %v, want the light default", got)
	}
	// The frame asks through SystemDark, which a test can answer for itself.
	was := systemDark
	systemDark = func() bool { return false }
	defer func() { systemDark = was }()
	if got, want := stTheme("").WindowTheme(), defaultLook(false); got != want {
		t.Errorf("through SystemDark: %v, want the light default", got)
	}
}

// TestAFollowingPaletteFollowsTheSystem is 跟随系统: the same name wears the
// light look on a light system and the dark one on a dark system, without
// the settings changing.
func TestAFollowingPaletteFollowsTheSystem(t *testing.T) {
	st := stTheme("nord-auto")
	if got, want := st.windowTheme(false), palettes()[4].theme; got != want {
		t.Errorf("on a light system: %v, want %v", got, want)
	}
	if got, want := st.windowTheme(true), palettes()[3].theme; got != want {
		t.Errorf("on a dark system: %v, want %v", got, want)
	}
	// The frame asks for the system's look through SystemDark, which a test
	// can answer for itself.
	was := systemDark
	systemDark = func() bool { return true }
	defer func() { systemDark = was }()
	if got, want := stTheme("nord-auto").windowTheme(SystemDark()), palettes()[3].theme; got != want {
		t.Errorf("through SystemDark: %v, want %v", got, want)
	}
}

// TestTheThemeMenuTicksTheOneInUse is the menu: mygo's own first, then every
// palette, the one the settings name being the one ticked.
func TestTheThemeMenuTicksTheOneInUse(t *testing.T) {
	act := &idle{}
	st := &State{Act: act, Settings: store.Settings{Palette: "gruvbox-dark"}}
	items := st.themeMenu()
	if len(items) != 1+len(palettes()) {
		t.Fatalf("%d rows, want %d", len(items), 1+len(palettes()))
	}
	if items[0].checked {
		t.Error("mygo's own look is ticked although a palette is in use")
	}
	var ticked int = -1
	for i, it := range items[1:] {
		if it.checked {
			if ticked >= 0 {
				t.Errorf("%q and %q are both ticked", items[ticked+1].label, it.label)
			}
			ticked = i
		}
	}
	if got := items[ticked+1].label; got != "Gruvbox "+T("Dark") {
		t.Fatalf("ticked %q", got)
	}
	if !items[ticked+1].radio {
		t.Error("the ticks of the theme menu are radios")
	}
	items[ticked+1].run()
	if act.palette != "gruvbox-dark" {
		t.Errorf("picked %q", act.palette)
	}
	items[0].run()
	if act.palette != "" {
		t.Errorf("default picked %q", act.palette)
	}
}

// TestTheTerminalWearsTheWindowPalette is the rule that keeps a dark window
// from sitting beside a light terminal: a named palette brings its own
// background, text, cursor and 16 colors, an empty name follows the window's
// look, and a name nobody knows brings nothing.
func TestTheTerminalWearsTheWindowPalette(t *testing.T) {
	if TerminalThemeFor("", true) != nil {
		t.Fatal("an empty name is the window's look, not a palette's")
	}
	if got, want := DefaultTerminalTheme(true).Background, myui.Hex("#1c1c1c"); got != want {
		t.Errorf("the default background is %v, want %v", got, want)
	}
	if got, want := DefaultTerminalTheme(true).Foreground, myui.Hex("#c8c8c8"); got != want {
		t.Errorf("the default text is %v, want %v", got, want)
	}
	// The default look follows the system, and so does its terminal: white
	// paper and the light 16 colors when it is in its light half.
	if got, want := DefaultTerminalTheme(false).Background, myui.Hex("#ffffff"); got != want {
		t.Errorf("the light default background is %v, want %v", got, want)
	}
	if got, want := DefaultTerminalTheme(false).Foreground, myui.Hex("#1f1f1f"); got != want {
		t.Errorf("the light default text is %v, want %v", got, want)
	}
	if got, want := DefaultTerminalTheme(false).Palette[4], myui.Hex("#0451a5"); got != want {
		t.Errorf("the light default blue is %v, want %v", got, want)
	}
	dark := TerminalThemeFor("dracula-dark", true)
	if dark == nil {
		t.Fatal("dracula-dark has no terminal theme")
	}
	if got, want := dark.Background, myui.Hex("#282a36"); got != want {
		t.Errorf("the dark background is %v, want %v", got, want)
	}
	if got, want := dark.Palette[1], myui.Hex("#ff5555"); got != want {
		t.Errorf("the dark red is %v, want %v", got, want)
	}
	light := TerminalThemeFor("dracula-light", true)
	if light == nil || light.Background != myui.Hex("#f8f8f2") {
		t.Errorf("the light background is %v", light)
	}
	if TerminalThemeFor("nobody-knows", true) != nil {
		t.Error("an unknown palette has a terminal theme")
	}
	for _, name := range PaletteNames()[1:] {
		if th := TerminalThemeFor(name, true); th == nil {
			t.Errorf("%s has no terminal theme", name)
		}
	}
	following := TerminalThemeFor("dracula-auto", true)
	if following == nil || following.Background != myui.Hex("#282a36") {
		t.Errorf("following on a dark window: %v", following)
	}
	if got := TerminalThemeFor("dracula-auto", false); got == nil || got.Background != myui.Hex("#f8f8f2") {
		t.Errorf("following on a light window: %v", got)
	}
}

// stTheme is a state with one palette named.
func stTheme(key string) *State {
	return &State{Settings: store.Settings{Palette: key}}
}

// TestTheChromeNamesRoundTrip is what the settings keep of the panel: a
// view and a side by name, and back, with unknown names landing where the
// window starts.
func TestTheChromeNamesRoundTrip(t *testing.T) {
	for view := 0; view < panelViewCount; view++ {
		if got := ParseView(ViewName(view)); got != view {
			t.Errorf("view %d came back as %d", view, got)
		}
	}
	if got := ParseView("nobody-knows"); got != ViewHosts {
		t.Errorf("an unknown view is %d, want the hosts", got)
	}
	for _, side := range []string{"left", "right"} {
		if got := ParseSide(side); got != side {
			t.Errorf("side %q came back as %q", side, got)
		}
	}
	if got := ParseSide("nobody-knows"); got != "" {
		t.Errorf("an unknown side is %q, want none", got)
	}
	// The quadrants of an older start read as the side they sat on.
	if got := ParseSide("right-bottom"); got != "right" {
		t.Errorf("the right-bottom is %q, want the right", got)
	}
}

// TestTheTerminalHasAPaletteOfItsOwn is the point of the second menu: the
// terminal can wear another family than the window, and going back to the
// window's is one radio with an empty key.
func TestTheTerminalHasAPaletteOfItsOwn(t *testing.T) {
	act := &idle{}
	st := &State{Act: act, Settings: store.Settings{Palette: "github-dark", TermPalette: "nord-dark"}}
	items := st.terminalMenu()
	ticked := -1
	for i, it := range items {
		if !it.radio {
			t.Fatalf("item %d is not a radio", i)
		}
		if it.checked {
			if ticked >= 0 {
				t.Fatalf("two items ticked: %d and %d", ticked, i)
			}
			ticked = i
		}
	}
	if ticked < 0 {
		t.Fatal("nothing ticked")
	}
	if got, want := items[ticked].label, "Nord "+T("Dark"); got != want {
		t.Fatalf("ticked %q, want %q", got, want)
	}
	// The window's row does not follow the terminal's, and the other way
	// round: the two lists are separate.
	ticked = -1
	for i, it := range st.themeMenu() {
		if it.checked {
			ticked = i
		}
	}
	if ticked < 0 || st.themeMenu()[ticked].label != "GitHub "+T("Dark") {
		t.Errorf("the window's menu ticks %d, want GitHub dark", ticked)
	}
	items[0].run()
	if act.termPalette != "" {
		t.Errorf("following the window asked for %q, want empty", act.termPalette)
	}
}
