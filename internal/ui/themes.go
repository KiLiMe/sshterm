// themes.go is the colors 视图 → 主题 offers: the named palettes of the
// editors, each in both of its looks, built on mygo's own theme so that
// every widget keeps its spacing and only the colors change.
package ui

import (
	"sync"

	myui "github.com/egoist/mygo/ui"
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
// label the menu and the select show, and the theme it stands for.
type palette struct {
	key   string
	label string
	theme *myui.Theme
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
			paletteList = append(paletteList,
				palette{key: f.slug + "-dark", label: f.name + " " + T("Dark"), theme: recolor(dark, f.dark)},
				palette{key: f.slug + "-light", label: f.name + " " + T("Light"), theme: recolor(light, f.light)},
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

// windowTheme is the palette the settings name; nil leaves mygo's own look
// alone, which follows the light and dark mode of the system.
func (st *State) windowTheme() *myui.Theme {
	if st.Settings.Palette == "" {
		return nil
	}
	for _, p := range palettes() {
		if p.key == st.Settings.Palette {
			return p.theme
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
