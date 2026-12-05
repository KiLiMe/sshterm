package app

import (
	"testing"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// TestATitleBarColorIsBlueInTheLowByte: the frame takes a COLORREF, which is
// 0x00BBGGRR, not the 0xRRGGBB that everything else in the app writes.
func TestATitleBarColorIsBlueInTheLowByte(t *testing.T) {
	if got := colorref(myui.RGB(0x12, 0x34, 0x56)); got != 0x00563412 {
		t.Fatalf("colorref(0x123456) = %#08x, want 0x00563412", got)
	}
}

// fakeAppearance stands in for mygo's menus, which a test has no event loop
// to hand an appearance to.
func fakeAppearance(t *testing.T) *[]mygo.ThemeSource {
	t.Helper()
	var told []mygo.ThemeSource
	old := setAppearance
	setAppearance = func(s mygo.ThemeSource) { told = append(told, s) }
	t.Cleanup(func() { setAppearance = old })
	return &told
}

// TestTintingWithoutAWindowIsQuiet: the first frame is built inside NewWindow,
// before there is a window to hand colors to.
func TestTintingWithoutAWindowIsQuiet(t *testing.T) {
	fakeAppearance(t)
	a := &App{State: &ui.State{}}
	a.syncChrome()
	if a.caption != [4]uint32{} {
		t.Fatalf("a title bar was painted before there was one: %v", a.caption)
	}
}

// TestTheMenusTakeTheWindowsAppearance: the popup menus are the desktop's and
// follow the appearance mygo holds, which is the system's until told, so the
// darkest theme on a light desktop left them white. The default look is the
// system's own mode (ADR-75), and a named palette decides for itself.
func TestTheMenusTakeTheWindowsAppearance(t *testing.T) {
	told := fakeAppearance(t)
	byDefault := mygo.ThemeLight
	if ui.SystemDark() {
		byDefault = mygo.ThemeDark
	}
	for _, tc := range []struct {
		palette string
		want    mygo.ThemeSource
	}{
		{"", byDefault}, // the default look follows the system (ADR-75)
		{"nord-light", mygo.ThemeLight},
		{"nord-dark", mygo.ThemeDark},
	} {
		a := &App{State: &ui.State{Settings: store.Settings{Palette: tc.palette}}}
		a.syncChrome()
		if got := (*told)[len(*told)-1]; got != tc.want {
			t.Errorf("the palette %q gives mygo the appearance %q, want %q", tc.palette, got, tc.want)
		}
	}
	// Another frame of the same theme asks for nothing.
	n := len(*told)
	a := &App{State: &ui.State{Settings: store.Settings{Palette: "nord-light"}}, menus: mygo.ThemeLight}
	a.syncChrome()
	if len(*told) != n {
		t.Fatalf("the appearance was handed over again: %v", (*told)[n:])
	}
}
