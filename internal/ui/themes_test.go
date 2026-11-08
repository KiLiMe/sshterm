package ui

import (
	"strings"
	"testing"

	"sshterm/internal/store"
)

// TestEveryFamilyHasBothLooks checks the materials the menu offers: each
// family twice, dark first, with the key and the flag agreeing.
func TestEveryFamilyHasBothLooks(t *testing.T) {
	list := palettes()
	if len(list) != 2*len(families()) {
		t.Fatalf("%d palettes, %d families", len(list), len(families()))
	}
	seen := map[string]bool{}
	for _, p := range list {
		if seen[p.key] {
			t.Errorf("%s twice", p.key)
		}
		seen[p.key] = true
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
// the settings name, and mygo's own for none or for a name nobody knows.
func TestTheWindowThemeFollowsTheKey(t *testing.T) {
	st := &State{Settings: store.Settings{Palette: "nord-dark"}}
	if got := st.windowTheme(); got != palettes()[2].theme {
		t.Errorf("nord-dark: %v, want %v", got, palettes()[2].theme)
	}
	st.Settings.Palette = "nord-light"
	if got := st.windowTheme(); got != palettes()[3].theme {
		t.Errorf("nord-light: %v, want %v", got, palettes()[3].theme)
	}
	st.Settings.Palette = ""
	if st.windowTheme() != nil {
		t.Error("an empty name should leave mygo's own theme alone")
	}
	st.Settings.Palette = "no-such"
	if st.windowTheme() != nil {
		t.Error("an unknown name should leave mygo's own theme alone")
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
