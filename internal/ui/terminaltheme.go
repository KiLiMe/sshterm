package ui

// terminaltheme.go: the palettes as terminal colors.
// ansi maps the 16 names a program uses to the colors of the palette in force,
// terminalFor builds a terminal theme from them, DefaultTerminalTheme and
// TerminalThemeFor hand one out, and terminalMenu and settingsTermPalette are the
// two places the choice is made.
// The window's own colors are themes.go; this file is the other half of the same
// theme, and the terminal package takes it as it is.

import (
	"github.com/egoist/mygo/plugins/terminal"
	myui "github.com/egoist/mygo/ui"
)

// ansi is the 16 colors programs get from a family's terminal, the dark
// look first: black, red, green, yellow, blue, magenta, cyan and white, then
// their bright kinds, as every terminal theme lists them.
var ansi = map[string][2][16]string{
	"dracula": {{
		"#21222c", "#ff5555", "#50fa7b", "#f1fa8c", "#bd93f9", "#ff79c6", "#8be9fd", "#f8f8f2",
		"#6272a4", "#ff6e6e", "#69ff94", "#ffffa5", "#d6acff", "#ff92df", "#a4ffff", "#ffffff",
	}, {
		"#24135f", "#a94442", "#14710a", "#846e15", "#644ac9", "#a3144d", "#036a96", "#1f1f1f",
		"#4d4d4d", "#a3144d", "#14710a", "#846e15", "#644ac9", "#a3144d", "#036a96", "#1f1f1f",
	}},
	"nord": {{
		"#3b4252", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#88c0d0", "#e5e9f0",
		"#4c566a", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#8fbcbb", "#eceff4",
	}, {
		"#3b4252", "#bf616a", "#a3be8c", "#9d8235", "#5e81ac", "#b48ead", "#0d7d8c", "#2e3440",
		"#4c566a", "#bf616a", "#a3be8c", "#9d8235", "#5e81ac", "#b48ead", "#0d7d8c", "#2e3440",
	}},
	"solarized": {{
		"#073642", "#dc322f", "#859900", "#b58900", "#268bd2", "#d33682", "#2aa198", "#eee8d5",
		"#002b36", "#cb4b16", "#586e75", "#657b83", "#839496", "#6c71c4", "#93a1a1", "#fdf6e3",
	}, {
		"#073642", "#dc322f", "#859900", "#b58900", "#268bd2", "#d33682", "#2aa198", "#eee8d5",
		"#002b36", "#cb4b16", "#586e75", "#657b83", "#839496", "#6c71c4", "#93a1a1", "#fdf6e3",
	}},
	"gruvbox": {{
		"#282828", "#cc241d", "#98971a", "#d79921", "#458588", "#b16286", "#689d6a", "#a89984",
		"#928374", "#fb4934", "#b8bb26", "#fabd2f", "#83a598", "#d3869b", "#8ec07c", "#ebdbb2",
	}, {
		"#fbf1c7", "#cc241d", "#98971a", "#d79921", "#458588", "#b16286", "#689d6a", "#7c6f64",
		"#928374", "#9d0006", "#79740e", "#b57614", "#076678", "#8f3f71", "#427b58", "#3c3836",
	}},
	"tokyo-night": {{
		"#15161e", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#a9b1d6",
		"#414868", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#c0caf5",
	}, {
		"#e9e9ed", "#f52a65", "#587539", "#8c6c3e", "#2e7de9", "#9854f1", "#007197", "#6172b0",
		"#a1a6c5", "#f52a65", "#587539", "#8c6c3e", "#2e7de9", "#9854f1", "#007197", "#3760bf",
	}},
	"one-dark": {{
		"#282c34", "#e06c75", "#98c379", "#e5c07b", "#61afef", "#c678dd", "#56b6c2", "#abb2bf",
		"#5c6370", "#e06c75", "#98c379", "#e5c07b", "#61afef", "#c678dd", "#56b6c2", "#ffffff",
	}, {
		"#383a42", "#e45649", "#50a14f", "#c18401", "#4078f2", "#a626a4", "#0184bc", "#a0a1a7",
		"#696c77", "#e45649", "#50a14f", "#c18401", "#4078f2", "#a626a4", "#0184bc", "#ffffff",
	}},
	"rose-pine": {{
		"#26233a", "#eb6f92", "#31748f", "#f6c177", "#9ccfd8", "#c4a7e7", "#ebbcba", "#e0def4",
		"#6e6a86", "#eb6f92", "#31748f", "#f6c177", "#9ccfd8", "#c4a7e7", "#ebbcba", "#e0def4",
	}, {
		"#f2e9e1", "#b4637a", "#56949f", "#ea9d34", "#286983", "#907aa9", "#d7827e", "#575279",
		"#9893a5", "#b4637a", "#56949f", "#ea9d34", "#286983", "#907aa9", "#d7827e", "#575279",
	}},
	"catppuccin": {{
		"#45475a", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#f5c2e7", "#94e2d5", "#bac2de",
		"#585b70", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#f5c2e7", "#94e2d5", "#a6adc8",
	}, {
		"#5c5f77", "#d20f39", "#40a02b", "#df8e1d", "#1e66f5", "#ea76cb", "#179299", "#acb0be",
		"#6c6f85", "#d20f39", "#40a02b", "#df8e1d", "#1e66f5", "#ea76cb", "#179299", "#bcc0cc",
	}},
	"github": {{
		"#484f58", "#ff7b72", "#3fb950", "#d29922", "#58a6ff", "#bc8cff", "#39c5cf", "#b1bac4",
		"#6e7681", "#ffa198", "#56d364", "#e3b341", "#79c0ff", "#d2a8ff", "#56d4dd", "#f0f6fc",
	}, {
		"#24292f", "#cf222e", "#116329", "#4d2d00", "#0969da", "#8250df", "#1b7c83", "#6e7781",
		"#57606a", "#a40e26", "#1a7f37", "#633c01", "#218bff", "#a475f9", "#3192aa", "#8c959f",
	}},
	// Fluent 2 has no terminal of its own: it wears the two sets the window's
	// default look wears, the VS Code ones, which sit on its canvas and cards
	// without clashing (ADR-76).
	"fluent": {defaultANSI, defaultLightANSI},
}

// terminalFor is the terminal one look asks for: its background and text, its
// accent as the cursor, its muted color as the selection, and its 16 colors.
func terminalFor(in ink, colors [16]string) *terminal.Theme {
	th := &terminal.Theme{
		Foreground: myui.Hex(in.text), Background: myui.Hex(in.background),
		Cursor: myui.Hex(in.accent), Selection: myui.Hex(in.muted).Alpha(0.5),
	}
	for i, hex := range colors {
		th.Palette[i] = myui.Hex(hex)
	}
	return th
}

// defaultANSI is the 16 colors the default look's terminal hands out in the
// system's dark mode: the set VS Code's dark terminal ships, which is what
// WindTerm's own default follows.
var defaultANSI = [16]string{
	"#000000", "#cd3131", "#0dbc79", "#e5e510", "#2472c8", "#bc3fbc", "#11a8cd", "#e5e5e5",
	"#666666", "#f14c4c", "#23d18b", "#f5f543", "#3b8eea", "#d670d6", "#29b8db", "#e5e5e5",
}

// defaultLightANSI is the same set in the system's light mode: the one VS
// Code's light terminal ships, its greens and yellows darkened to be read on
// white.
var defaultLightANSI = [16]string{
	"#000000", "#cd3131", "#00bc00", "#949800", "#0451a5", "#bc05bc", "#0598bc", "#555555",
	"#666666", "#cd3131", "#14ce14", "#b5ba00", "#0451a5", "#bc05bc", "#0598bc", "#a5a5a5",
}

// DefaultTerminalTheme is the terminal of the default look in the look the
// system is in: the window's own background and text, and the 16 colors that
// go with them, so a fresh window opens a terminal that belongs to it.
func DefaultTerminalTheme(dark bool) *terminal.Theme {
	if dark {
		return terminalFor(defaultInk, defaultANSI)
	}
	return terminalFor(defaultLightInk, defaultLightANSI)
}

// TerminalThemeFor is the terminal of a palette: the look's own background
// and text, its accent as the cursor, its muted color as the selection, and
// the 16 colors programs ask for. A following palette takes the look the
// window is in. Nil is no palette of its own, which leaves the terminal on
// what the window's look gives it (DefaultTerminalTheme for none).
func TerminalThemeFor(key string, dark bool) *terminal.Theme {
	if key == "" {
		return nil
	}
	for _, f := range families() {
		looks := [3]struct {
			suffix string
			in     ink
			dark   bool
		}{{"-dark", f.dark, true}, {"-light", f.light, false}, {"-auto", f.dark, dark}}
		for _, look := range looks {
			if f.slug+look.suffix != key {
				continue
			}
			// The 16 colors are a pair: the dark one first.
			ci := 0
			if !look.dark {
				look.in = f.light
				ci = 1
			}
			return terminalFor(look.in, ansi[f.slug][ci])
		}
	}
	return nil
}

// terminalMenu is 视图 → 終端主题: the window's palette, then every palette
// on its own, so that the terminal and the window can dress apart.
func (st *State) terminalMenu() []menuItem {
	out := []menuItem{{
		label: T("Follow window theme"),
		radio: true, checked: st.Settings.TermPalette == "",
		run: func() { st.Act.Do(func() { st.Act.TerminalPalette("") }) },
	}}
	for _, p := range palettes() {
		key := p.key
		out = append(out, menuItem{
			label: p.label,
			radio: true, checked: st.Settings.TermPalette == key,
			run: func() { st.Act.Do(func() { st.Act.TerminalPalette(key) }) },
		})
	}
	return out
}

// settingsTermPalette is the terminal's row of the Theme card: the window's
// palette or one of its own, the same list the View menu shows.
func (st *State) settingsTermPalette(c *myui.Context) {
	labels := []string{T("Follow window theme")}
	keys := []string{""}
	for _, p := range palettes() {
		labels = append(labels, p.label)
		keys = append(keys, p.key)
	}
	now := 0
	for i, k := range keys {
		if k == st.Settings.TermPalette {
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
			st.Act.Do(func() { st.Act.TerminalPalette(key) })
			break
		}
	}
}
