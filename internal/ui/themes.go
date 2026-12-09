// themes.go is the window's own colors: the ink it starts from, the named
// palettes of the editors in both of their looks (families, palettes), and the
// look built on mygo's own theme so that every widget keeps its spacing and only
// the colors change.
// The palettes as terminal colors are terminaltheme.go; the look the desktop
// asks for and the menu that picks one are themesystem.go.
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
		{
			// The design tokens of Fluent 2: a canvas a step off white, cards
			// that are white on it, and the brand blue. Only the colors are
			// Fluent's; the radii and the control heights are the window's own
			// (ADR-76).
			slug: "fluent", name: "Fluent 2",
			light: ink{"#f3f3f3", "#ffffff", "#d1d1d1", "#242424", "#616161", "#0f6cbd", "#ffffff"},
			dark:  ink{"#1f1f1f", "#292929", "#404040", "#ffffff", "#adadad", "#115ea3", "#ffffff"},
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

// defaultInk is the look the window wears in the system's dark mode, when the
// settings name no palette: WindTerm's dark UI, which the window is modeled
// on. Its panes are all one color, parted by 1px lines, and its fields sit a
// step lighter.
var defaultInk = ink{
	background: "#1c1c1c", surface: "#1c1c1c", border: "#343434",
	text: "#c8c8c8", muted: "#8f8f8f", accent: "#0078d4", onAccent: "#ffffff",
}

// defaultLightInk is the same look in the system's light mode: white panes,
// the same gray lines a step darker, and the same blue for the accent.
var defaultLightInk = ink{
	background: "#ffffff", surface: "#ffffff", border: "#d9d9d9",
	text: "#1f1f1f", muted: "#6f6f6f", accent: "#0078d4", onAccent: "#ffffff",
}

var (
	defaultOnce sync.Once
	defaultPal  [2]*myui.Theme // light, dark
)

// defaultLook is the default palette in the look the system is in, built once:
// the frame asks for it every frame, and the copies do not change. Light is
// the white twin of WindTerm's dark UI, not mygo's own light look, so that the
// default keeps one design in both modes.
func defaultLook(dark bool) *myui.Theme {
	defaultOnce.Do(func() {
		defaultPal[0] = recolor(myui.LightTheme(), defaultLightInk)
		defaultPal[1] = recolor(myui.DarkTheme(), defaultInk)
	})
	if dark {
		return defaultPal[1]
	}
	return defaultPal[0]
}
