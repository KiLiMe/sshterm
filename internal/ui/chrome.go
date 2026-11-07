// chrome.go is the band at the top of the window, which the hidden title
// bar leaves to the page.
package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// titleBar draws the band: the menus at its left, the session in front in
// the middle, and room for the window buttons, which the hidden title bar
// keeps over it. The middle drags the window; the menus stay clickable.
func (st *State) titleBar(c *myui.Context) {
	t := c.Theme()
	bar := c.TitleBar()
	h := bar.Height
	if h < 40 {
		h = 40
	}
	myui.Row(c).Key("titlebar").Height(h).Shrink(0).FillWidth().
		Padding(0, bar.Right+10, 0, bar.Left+8).Gap(4).AlignItems(myui.Center).
		Background(t.Background).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		st.menus(c)
		myui.Row(c).Grow(1).Height(h).AlignItems(myui.Center).Justify(myui.Center).
			DragWindow().Children(func() {
			myui.Text(c, st.TitleText()).FontSize(12).TextColor(t.Text).SingleLine()
		})
	})
}

// titleText is what the band names: where the session in front goes, or
// the one open when the pane in front has none.
func (st *State) TitleText() string {
	s := st.Active()
	if s == nil {
		for _, p := range st.Tabs.Panes {
			if s = p.At(); s != nil {
				break
			}
		}
	}
	if s == nil {
		return "sshterm"
	}
	if s.Host.Host == "" && s.Host.Protocol != "serial" && s.Host.Protocol != "shell" {
		if s.Host.Shell != "" {
			return s.Host.Shell
		}
		return T("Local shell")
	}
	return s.Host.Label() + " — " + s.Addr()
}
