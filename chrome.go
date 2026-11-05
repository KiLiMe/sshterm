// chrome.go is the band at the top of the window, which the hidden title
// bar leaves to the page.
package main

import (
	"github.com/egoist/mygo/ui"
)

// titleBar draws the band: the menus at its left, the session in front in
// the middle, and room for the window buttons, which the hidden title bar
// keeps over it. The middle drags the window; the menus stay clickable.
func (a *app) titleBar(c *ui.Context) {
	t := c.Theme()
	bar := c.TitleBar()
	h := bar.Height
	if h < 40 {
		h = 40
	}
	ui.Row(c).Key("titlebar").Height(h).Shrink(0).FillWidth().
		Padding(0, bar.Right+10, 0, bar.Left+8).Gap(4).AlignItems(ui.Center).
		Background(t.Background).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		a.menus(c)
		ui.Row(c).Grow(1).Height(h).AlignItems(ui.Center).Justify(ui.Center).
			DragWindow().Children(func() {
			ui.Text(c, a.titleText()).FontSize(12).TextColor(t.Text).SingleLine()
		})
	})
}

// titleText is what the band names: where the session in front goes, or
// the one open when the pane in front has none.
func (a *app) titleText() string {
	s := a.active()
	if s == nil {
		for _, p := range a.panes {
			if s = p.at(); s != nil {
				break
			}
		}
	}
	if s == nil {
		return "sshterm"
	}
	if s.host.Host == "" {
		return T("Local shell")
	}
	return s.host.label() + " — " + s.addr()
}
