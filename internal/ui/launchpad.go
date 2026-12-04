package ui

// launchpad.go: the start page — what a window with no session shows.
// emptyPane is the whole page, launchCard one of its two big buttons, hostChip one
// of the saved hosts below them. The wording lives in i18n; the click handlers are
// the State's own actions (state.go), so this file only lays the page out.
// The palette and the sidebar never reach in here: view.go calls emptyPane.

import (
	myui "github.com/egoist/mygo/ui"
)

// emptyPane is a pane with no tab: a launchpad with quick actions, saved host
// chips, and keyboard shortcuts.
func (st *State) emptyPane(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().AlignItems(myui.Center).Justify(myui.Center).Padding(24).Children(func() {
		myui.Column(c).MaxWidth(560).FillWidth().Gap(22).AlignItems(myui.Center).Children(func() {
			// Primary Quick Start Action Cards
			myui.Column(c).FillWidth().Gap(8).Children(func() {
				myui.Text(c, T("Quick start")).FontSize(11).Bold().TextColor(t.TextMuted)
				myui.Row(c).FillWidth().Gap(10).Children(func() {
					st.launchCard(c, iconAdd, T("New connection…"), T("SSH, SFTP, Serial or Shell"), true, st.Act.OpenForm)
					st.launchCard(c, iconShell, T("Local shell"), T("Open system shell"), false, st.Act.OpenLocal)
				})
			})

			// Quick-connect chips for existing hosts (up to 6)
			if len(st.Hosts) > 0 {
				myui.Column(c).FillWidth().Gap(8).Children(func() {
					myui.Text(c, T("Saved hosts")).FontSize(11).Bold().TextColor(t.TextMuted)
					limit := len(st.Hosts)
					if limit > 6 {
						limit = 6
					}
					myui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
						for _, h := range st.Hosts[:limit] {
							h := h
							st.hostChip(c, h)
						}
					})
				})
			}

			// Keyboard shortcut hint pills
			myui.Row(c).Gap(12).Wrap().Justify(myui.Center).Padding(4, 0, 0, 0).Children(func() {
				st.keyHint(c, scPalette.label, T("Command palette"))
				st.keyHint(c, scFind.label, T("Find in terminal"))
			})
		})
	})
}

func (st *State) launchCard(c *myui.Context, ic *icon, title, desc string, accent bool, onClick func()) {
	t := c.Theme()
	card := myui.Column(c).Grow(1).MinWidth(0).Padding(14).Gap(10).Radius(10).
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
			myui.Box(c).Size(32, 32).Radius(8).Background(iconBg).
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

func (st *State) hostChip(c *myui.Context, h host) {
	t := c.Theme()
	chip := myui.Row(c).Padding(7, 12).Radius(8).Gap(8).AlignItems(myui.Center).
		Background(t.Surface).BorderWidth(1).BorderColor(t.Border).
		Cursor(myui.CursorPointer).Tooltip(h.ID())
	switch {
	case chip.Pressed():
		chip.Background(t.SurfacePressed).BorderColor(t.Accent)
	case chip.Hovered():
		chip.Background(t.SurfaceHover).BorderColor(t.Accent)
	}
	chip.Children(func() {
		myui.Icon(c, hostIcon(h).svg).Size(14, 14).TextColor(t.Accent)
		myui.Text(c, h.Label()).FontSize(12).TextColor(t.Text).SingleLine()
		myui.Box(c).Padding(1, 5).Radius(4).Background(t.Background).Children(func() {
			myui.Text(c, hostProtoTag(h)).FontSize(10).TextColor(t.TextMuted)
		})
	})
	if chip.Clicked() {
		st.Act.Do(func() { st.Act.ConnectNew(h, "") })
	}
}
