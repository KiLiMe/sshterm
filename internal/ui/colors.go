package ui

// colors.go: the colors of a tab.
// tabColors are the palette a tab's title, its icon and its glow take, and colorOf
// picks one for a session so that a window of tabs is told apart by color.
// Both tabbar.go and the panel's session list ask it. Nothing here draws: it hands
// out colors, and the drawing code decides where they go.

import (
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// tabColors is the palette a tab's colour comes from, in the order the
// dialog offers it. The empty name means the theme's own colour.
var tabColors = []string{"", "blue", "green", "orange", "red", "purple", "gray"}

// colorLabel is the name the menu offers a colour by: the palette keeps these
// lower case, the way a file holds them, and the translation table has them
// with a capital, the way the rest of the labels are written.
func colorLabel(name string) string {
	if name == "" {
		return ""
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// colorOf is the colour the palette names, or no colour at all.
func colorOf(name string) myui.Color {
	switch name {
	case "blue":
		return myui.RGBA(0x35, 0x7a, 0xd6, 1)
	case "green":
		return myui.RGBA(0x2f, 0x9e, 0x54, 1)
	case "orange":
		return myui.RGBA(0xd8, 0x86, 0x1f, 1)
	case "red":
		return myui.RGBA(0xc4, 0x3b, 0x3b, 1)
	case "purple":
		return myui.RGBA(0x8b, 0x5c, 0xd6, 1)
	case "gray":
		return myui.RGBA(0x77, 0x7d, 0x86, 1)
	}
	return myui.Color{}
}
