package ui

// launchpad.go: the start page — what a window with no session shows.
// emptyPane is the whole page, launchCard one of its two big buttons. The
// wording lives in i18n; the click handlers are the State's own actions
// (state.go), so this file only lays the page out.
// The palette and the sidebar never reach in here: view.go calls emptyPane.

import (
	myui "github.com/egoist/mygo/ui"
)

// emptyPane is a pane with no tab: a launchpad with quick actions and the
// keyboard shortcut that opens the palette. The hosts are in the panel, which
// lists all of them rather than the six that fit here.
func (st *State) emptyPane(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().Children(func() {
		myui.Scroll(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).AlignItems(myui.Center).Padding(24).Children(func() {
			myui.Column(c).MaxWidth(560).FillWidth().Shrink(0).Gap(22).AlignItems(myui.Center).Children(func() {
				// Primary Quick Start Action Cards
				myui.Column(c).FillWidth().Gap(8).Children(func() {
					myui.Text(c, T("Quick start")).FontSize(11).Bold().TextColor(t.TextMuted)
					myui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
						st.launchCard(c, iconAdd, T("New connection…"), T("SSH, Telnet, TCP or Serial"), true, st.Act.OpenForm)
						st.launchCard(c, iconShell, T("Local shell"), T("Open system shell"), false, st.Act.OpenLocal)
					})
				})

				st.keyHint(c, scPalette.label, T("Command palette"))
			})
		})
	})
}

func (st *State) launchCard(c *myui.Context, ic *icon, title, desc string, accent bool, onClick func()) {
	t := c.Theme()
	// Use a preferred width so the row wraps before the labels are clipped.
	card := myui.Column(c).Basis(190).Grow(1).MinWidth(0).Padding(14).Gap(10).Radius(RadiusCard).
		Background(t.Surface).BorderWidth(1).BorderColor(t.Border).
		Cursor(myui.CursorPointer)
	switch {
	case card.Pressed():
		card.Background(t.SurfacePressed).BorderColor(t.Accent)
	case card.Hovered():
		card.Background(t.SurfaceHover).BorderColor(t.Accent)
	}
	card.Children(func() {
		myui.Row(c).FillWidth().AlignItems(myui.Center).Children(func() {
			iconBg := t.Background
			iconFg := t.Text
			if accent {
				iconBg = t.Selection
				iconFg = t.Accent
			}
			myui.Box(c).Size(32, 32).Radius(RadiusCard).Background(iconBg).
				BorderWidth(1).BorderColor(t.Border).
				AlignItems(myui.Center).Justify(myui.Center).Children(func() {
				myui.Icon(c, ic.svg).Size(16, 16).TextColor(iconFg)
			})
		})
		myui.Column(c).Gap(2).Children(func() {
			myui.Text(c, title).FontSize(13).Bold().TextColor(t.Text).SingleLine()
			myui.Text(c, desc).FontSize(11).TextColor(t.TextMuted).SingleLine()
		})
	})
	if card.Clicked() {
		st.Act.Do(onClick)
	}
}
