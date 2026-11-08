// chrome.go is the band at the top of the window, which the hidden title
// bar leaves to the page.
package ui

import (
	"fmt"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/session"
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
		st.themeButton(c)
	})
}

// themeButton is the palette the window wears, in the band: the label of the
// one in use, opening the same list as 视图 → 主题, so the colors are one
// click away rather than three.
func (st *State) themeButton(c *myui.Context) {
	t := c.Theme()
	label := PaletteLabel(st.Settings.Palette)
	b := myui.Row(c).Key("theme-button").Height(22).Shrink(0).Padding(0, 8).Gap(6).
		Radius(5).AlignItems(myui.Center).Cursor(myui.CursorPointer).Label(T("Theme")).
		Tooltip(T("Theme"))
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		myui.Box(c).Size(10, 10).Shrink(0).Radius(5).Background(t.Accent)
		myui.Text(c, label).FontSize(12).TextColor(t.TextMuted).SingleLine().MaxWidth(150)
	})
	b.Menu(func(m *myui.Menu) { st.fillMenu(m, st.themeMenu()) })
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
	// A tab that is coming back says so: a drop reads as work in hand
	// rather than as a window that stopped answering.
	if n := s.Retrying(); n > 0 {
		return fmt.Sprintf(T("Reconnecting (%d)"), n) + " — " + st.nameOf(s)
	}
	return st.nameOf(s)
}

// nameOf is what the band calls a session, without the retry mark.
func (st *State) nameOf(s *session.Session) string {
	// What the user called the tab comes first, then the program that named
	// itself (OSC 0/2): the tab already says it, and a window whose two
	// titles disagree is a window that looks stuck.
	if name := s.Name(); name != "" {
		return name
	}
	if name := s.RemoteTitle(); name != "" {
		return name
	}
	if s.Host.Host == "" && s.Host.Protocol != "serial" && s.Host.Protocol != "shell" {
		if s.Host.Shell != "" {
			return s.Host.Shell
		}
		return T("Local shell")
	}
	return s.Host.Label() + " — " + s.Addr()
}
