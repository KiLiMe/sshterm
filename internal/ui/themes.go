// themes.go is the colors 视图 → 主题 offers: the named palettes of the
// editors, each in both of its looks, built on mygo's own theme so that
// every widget keeps its spacing and only the colors change.
package ui

import (
	"sync"

	"github.com/egoist/mygo/plugins/terminal"
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// ink is what one look overrides of a mygo theme: the surface colors it
// stands on and the accent it points with.
type ink struct {
	background string
	surface    string
	border     string
	text       string
	muted      string
	accent     string
	onAccent   string
}

// palette is one row of the theme menu: the key the settings store, the
// label the menu and the select show, and the theme it stands for. The
// following row has no theme of its own: it takes the one the system's light
// or dark mode asks for, as the window's own look does.
type palette struct {
	key         string
	label       string
	theme       *myui.Theme
	light, dark *myui.Theme
	auto        bool
}

// forLook is the theme a row stands for, dark being the look the system asks
// for now.
func (p palette) forLook(dark bool) *myui.Theme {
	if !p.auto {
		return p.theme
	}
	if dark {
		return p.dark
	}
	return p.light
}

// family is one named set of colors and the two looks it comes in.
type family struct {
	slug        string
	name        string
	light, dark ink
}

// families are the palettes the menus offer, in their order: a pair of looks
// each, dark first, as NyaTerm lists them.
func families() []family {
	return []family{
		{
			slug: "dracula", name: "Dracula",
			light: ink{"#f8f8f2", "#ffffff", "#d6d6cd", "#282a36", "#6272a4", "#7c3aed", "#ffffff"},
			dark:  ink{"#282a36", "#21222c", "#44475a", "#f8f8f2", "#6272a4", "#bd93f9", "#282a36"},
		},
		{
			slug: "nord", name: "Nord",
			light: ink{"#eceff4", "#ffffff", "#d8dee9", "#2e3440", "#4c566a", "#5e81ac", "#ffffff"},
			dark:  ink{"#2e3440", "#3b4252", "#4c566a", "#eceff4", "#7b88a1", "#88c0d0", "#2e3440"},
		},
		{
			slug: "solarized", name: "Solarized",
			light: ink{"#fdf6e3", "#eee8d5", "#d5cdb6", "#073642", "#657b83", "#268bd2", "#ffffff"},
			dark:  ink{"#002b36", "#073642", "#586e75", "#eee8d5", "#93a1a1", "#268bd2", "#fdf6e3"},
		},
		{
			slug: "gruvbox", name: "Gruvbox",
			light: ink{"#fbf1c7", "#ebdbb2", "#d5c4a1", "#3c3836", "#7c6f64", "#af3a03", "#ffffff"},
			dark:  ink{"#282828", "#3c3836", "#504945", "#ebdbb2", "#a89984", "#d79921", "#282828"},
		},
		{
			slug: "tokyo-night", name: "Tokyo Night",
			light: ink{"#e1e2e7", "#d5d6db", "#c4c8da", "#3760bf", "#6172b0", "#2e7de9", "#ffffff"},
			dark:  ink{"#1a1b26", "#16161e", "#2f334d", "#c0caf5", "#565f89", "#7aa2f7", "#1a1b26"},
		},
		{
			slug: "one-dark", name: "One Dark",
			light: ink{"#fafafa", "#eaeaeb", "#d5d5d6", "#383a42", "#a0a1a7", "#4078f2", "#ffffff"},
			dark:  ink{"#282c34", "#21252b", "#3b4048", "#abb2bf", "#5c6370", "#61afef", "#282c34"},
		},
		{
			slug: "rose-pine", name: "Rosé Pine",
			light: ink{"#faf4ed", "#fffaf3", "#dfd8ce", "#575279", "#9893a5", "#907aa9", "#ffffff"},
			dark:  ink{"#191724", "#1f1d2e", "#403d52", "#e0def4", "#6e6a86", "#c4a7e7", "#191724"},
		},
		{
			slug: "catppuccin", name: "Catppuccin",
			light: ink{"#eff1f5", "#e6e9ef", "#ccd0da", "#4c4f69", "#8c8fa1", "#8839ef", "#ffffff"},
			dark:  ink{"#1e1e2e", "#313244", "#45475a", "#cdd6f4", "#7f849c", "#cba6f7", "#1e1e2e"},
		},
		{
			slug: "github", name: "GitHub",
			light: ink{"#ffffff", "#f6f8fa", "#d0d7de", "#1f2328", "#656d76", "#0969da", "#ffffff"},
			dark:  ink{"#0d1117", "#161b22", "#30363d", "#e6edf3", "#8b949e", "#58a6ff", "#0d1117"},
		},
	}
}

var (
	paletteOnce sync.Once
	paletteList []palette
)

// palettes is every look of every family, built once: it is asked for every
// frame, and the themes it copies do not change.
func palettes() []palette {
	paletteOnce.Do(func() {
		light, dark := myui.LightTheme(), myui.DarkTheme()
		for _, f := range families() {
			seenDark, seenLight := recolor(dark, f.dark), recolor(light, f.light)
			paletteList = append(paletteList,
				palette{key: f.slug + "-dark", label: f.name + " " + T("Dark"), theme: seenDark},
				palette{key: f.slug + "-light", label: f.name + " " + T("Light"), theme: seenLight},
				palette{key: f.slug + "-auto", label: f.name + " " + T("Follow system"), auto: true, light: seenLight, dark: seenDark},
			)
		}
	})
	return paletteList
}

// recolor copies base and paints the ink over it: what the ink leaves out,
// as the danger line and the radii, stays as mygo drew it.
func recolor(base *myui.Theme, in ink) *myui.Theme {
	t := *base
	bg, surface := myui.Hex(in.background), myui.Hex(in.surface)
	border, text := myui.Hex(in.border), myui.Hex(in.text)
	muted, accent := myui.Hex(in.muted), myui.Hex(in.accent)
	t.Background, t.Surface, t.Border = bg, surface, border
	t.Text, t.TextMuted, t.Accent = text, muted, accent
	t.AccentText = myui.Hex(in.onAccent)
	t.SurfaceHover = surface.Mix(text, 0.07)
	t.SurfacePressed = surface.Mix(text, 0.14)
	t.AccentHover = accent.Mix(text, 0.14)
	t.AccentPressed = accent.Mix(bg, 0.2)
	t.Selection = accent.Alpha(0.26)
	t.Focus = accent.Alpha(0.75)
	t.Scrollbar = text.Alpha(0.3)
	t.Inverse, t.InverseText = text, bg
	return &t
}

// systemDark is the system's look, asked for by the window each frame a
// palette follows it. It is a variable so that a test can say which look the
// machine is in.
var systemDark = store.SystemDarkMode

// SystemDark is the system's look, for the terminal, which takes the colors
// of the window without going through its frame.
func SystemDark() bool { return systemDark() }

// windowTheme is the palette the settings name; nil leaves mygo's own look
// alone, which follows the light and dark mode of the system. A following
// palette follows that mode too, dark being the look the system is in now.
func (st *State) windowTheme(dark bool) *myui.Theme {
	if st.Settings.Palette == "" {
		return nil
	}
	for _, p := range palettes() {
		if p.key == st.Settings.Palette {
			return p.forLook(dark)
		}
	}
	return nil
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
}

// TerminalTheme is the terminal of a window palette, the dark look of it.
func TerminalTheme(key string) *terminal.Theme {
	return TerminalThemeFor(key, true)
}

// TerminalThemeFor is the terminal of a palette: the look's own background
// and text, its accent as the cursor, its muted color as the selection, and
// the 16 colors programs ask for. A following palette takes the look the
// window is in. Nil is mygo's own, which follows the window's light or dark
// mode.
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
			bg, text := myui.Hex(look.in.background), myui.Hex(look.in.text)
			accent, muted := myui.Hex(look.in.accent), myui.Hex(look.in.muted)
			th := &terminal.Theme{
				Foreground: text, Background: bg,
				Cursor: accent, Selection: muted.Alpha(0.5),
			}
			for j, hex := range ansi[f.slug][ci] {
				th.Palette[j] = myui.Hex(hex)
			}
			return th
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
