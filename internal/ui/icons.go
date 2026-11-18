// icons.go is the interface's icon set: SVGs from Remix Icon, embedded in
// the binary and drawn by myui.Icon in the color of the text around them.
// Remix Icon is licensed under the Apache License 2.0, which its LICENSE
// and NOTICE in icons/ carry.
package ui

import (
	"embed"

	myui "github.com/egoist/mygo/ui"
)

//go:embed icons/svg/*.svg
var iconFiles embed.FS

// icon is one parsed Remix Icon, named as its file in icons/svg.
type icon struct {
	name string
	svg  *myui.SVG
}

// loadIcon parses the icon named name, one of the SVGs embedded in icons.
func loadIcon(name string) *icon {
	data, err := iconFiles.ReadFile("icons/svg/" + name + ".svg")
	if err != nil {
		panic("icons: no Remix Icon " + name + " in icons/svg")
	}
	return &icon{name: name, svg: myui.MustParseSVG(data)}
}

// The icons the interface draws, by what they mean.
var (
	iconFolder    = loadIcon("folder-3-line")
	iconFolderOn  = loadIcon("folder-3-fill")
	iconUp        = loadIcon("arrow-up-s-line")
	iconRefresh   = loadIcon("refresh-line")
	iconCopy      = loadIcon("file-copy-line")
	iconHost      = loadIcon("server-line")
	iconTerminal  = loadIcon("terminal-box-line")
	iconTermOn    = loadIcon("terminal-box-fill")
	iconDownload  = loadIcon("download-cloud-2-line")
	iconCode      = loadIcon("code-s-slash-line")
	iconSettings  = loadIcon("settings-3-line")
	iconGearOn    = loadIcon("settings-3-fill")
	iconLock      = loadIcon("lock-line")
	iconAdd       = loadIcon("add-line")
	iconMore      = loadIcon("more-line")
	iconSearch    = loadIcon("search-line")
	iconSort      = loadIcon("arrow-up-down-line")
	iconDown      = loadIcon("arrow-down-s-line")
	iconRight     = loadIcon("arrow-right-s-line")
	iconSplitSide = loadIcon("layout-column-line")
	iconClose     = loadIcon("close-line")
	iconCheck     = loadIcon("check-line")
	iconBooklet   = loadIcon("booklet-line")
	iconTrigger   = loadIcon("links-line")
	iconFile      = loadIcon("file-3-line")
	iconHistory   = loadIcon("history-line")
)

// iconButton is a square button showing only an icon, lit while the
// pointer rests on it and while it is the one showing. The caller reads
// Clicked, or gives it a Menu.
func iconButton(c *myui.Context, ic *icon, label string, on bool) myui.Element {
	t := c.Theme()
	b := myui.Box(c).Size(26, 26).Shrink(0).Radius(6).Cursor(myui.CursorPointer).
		AlignItems(myui.Center).Justify(myui.Center).Label(label).Tooltip(label)
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered(), on:
		b.Background(t.SurfaceHover)
	}
	color := t.TextMuted
	if on {
		color = t.Text
	}
	b.Children(func() {
		myui.Icon(c, ic.svg).Size(15, 15).TextColor(color)
	})
	return b
}

// closeBox is the ✕ that closes what it sits in: a tab, a dialog's bar and
// the editor all close with this square, which lights up under the pointer.
// hover is the colour it takes then, since the tabs light pressed and the
// bars hovered.
func closeBox(c *myui.Context, size, iconSize float32, hover myui.Color, fn func()) myui.Element {
	t := c.Theme()
	x := myui.Box(c).Size(size, size).Shrink(0).Radius(4).Cursor(myui.CursorPointer).
		AlignItems(myui.Center).Justify(myui.Center).Label(T("Close")).Tooltip(T("Close"))
	if x.Hovered() {
		x.Background(hover)
	}
	x.Children(func() { myui.Icon(c, iconClose.svg).Size(iconSize, iconSize).TextColor(t.TextMuted) })
	if x.Clicked() {
		fn()
	}
	return x
}
