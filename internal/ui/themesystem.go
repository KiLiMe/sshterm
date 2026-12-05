package ui

// themesystem.go: the looks the window offers, and the one it picks.
// systemDark and SystemDark follow the desktop's own setting, WindowTheme and
// windowTheme are the look in force, themeMenu is 视图 → 主题, and PaletteNames and
// PaletteLabel are the names that menu prints.
// The palettes it names are built in themes.go; the terminal's colors are
// terminaltheme.go. Choosing a look is the palette plugin's business, so this file
// only asks it.

import (
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// systemDark is the system's look, asked for by the window each frame a
// palette follows it. It is a variable so that a test can say which look the
// machine is in.
var systemDark = store.SystemDarkMode

// SystemDark is the system's look, for the terminal, which takes the colors
// of the window without going through its frame.
func SystemDark() bool { return systemDark() }

// WindowTheme is the palette the window is painted with: the one the settings
// name, or the default look in the system's own mode when they name none.
func (st *State) WindowTheme() *myui.Theme { return st.windowTheme(SystemDark()) }

// windowTheme is the palette the settings name; none, or a name nobody knows,
// is the default look in the look the system is in, dark being that mode now.
// A following palette follows the system's light and dark mode the same way.
func (st *State) windowTheme(dark bool) *myui.Theme {
	for _, p := range palettes() {
		if p.key == st.Settings.Palette {
			return p.forLook(dark)
		}
	}
	return defaultLook(dark)
}

// themeMenu is 视图 → 主题: mygo's own look, then one row per palette, the one
// the settings name being the one ticked.
func (st *State) themeMenu() []menuItem {
	out := []menuItem{{
		label: T("Default"),
		radio: true, checked: st.Settings.Palette == "",
		run: func() { st.Act.Do(func() { st.Act.Palette("") }) },
	}}
	for _, p := range palettes() {
		key := p.key
		out = append(out, menuItem{
			label: p.label,
			radio: true, checked: st.Settings.Palette == key,
			run: func() { st.Act.Do(func() { st.Act.Palette(key) }) },
		})
	}
	return out
}

// settingsPalette is the Theme card: mygo's own look, then every palette,
// chosen by the label the select shows, as the terminal's colors are.
func (st *State) settingsPalette(c *myui.Context) {
	list := palettes()
	labels := []string{T("Default")}
	keys := []string{""}
	for _, p := range list {
		labels = append(labels, p.label)
		keys = append(keys, p.key)
	}
	now := 0
	for i, k := range keys {
		if k == st.Settings.Palette {
			now = i
		}
	}
	pick := labels[now]
	if myui.Select(c, &pick, labels).Width(220).Changed() {
		for i, l := range labels {
			if l != pick {
				continue
			}
			key := keys[i]
			st.Act.Do(func() { st.Act.Palette(key) })
			break
		}
	}
	st.settingsNote(c, "The colors of the window and its panes: the open ones change at once, and the next ones start this way.")
}

// PaletteNames are the keys the window honours, for the control tools that
// set and list it.
func PaletteNames() []string {
	out := []string{""}
	for _, p := range palettes() {
		out = append(out, p.key)
	}
	return out
}

// PaletteLabel is the label of a key, for the tools to answer beside it.
func PaletteLabel(key string) string {
	if key == "" {
		return T("Default")
	}
	for _, p := range palettes() {
		if p.key == key {
			return p.label
		}
	}
	return key
}
