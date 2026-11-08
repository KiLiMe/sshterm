// view.go is the window: the title bar, the rail of views, the panes of
// terminals, the panel of saved connections, and the dialog a click opens.
package ui

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/layout"
	"sshterm/internal/session"
)

// view builds a frame of the window.
func (st *State) view(c *myui.Context) {
	// The palette rides on the theme the system hands out, so this has to
	// come first: the widgets below ask c.Theme() for their colors.
	if th := st.windowTheme(); th != nil {
		c.SetTheme(th)
	}
	st.Dark = c.Theme().Dark
	st.WindowW, st.WindowH = c.Size()
	st.HasTermFocus = false
	st.Act.SyncTitle(st.Active())
	// The file view follows the session in front, listing its home the
	// first time the panel shows it.
	if st.PanelOpen && st.PanelView == ViewFiles {
		if s := st.Active(); s != nil && st.Files.Key != s.Key() {
			st.Act.OpenPath("")
		}
	}
	myui.Column(c).Fill().Children(func() {
		st.titleBar(c)
		myui.Row(c).Fill().Grow(1).AlignItems(myui.Stretch).Children(func() {
			st.rail(c)
			st.body(c)
		})
	})
	if st.MenuOpen >= 0 {
		st.menuPopup(c)
	}
	if st.Managing {
		st.manageDialog(c)
	}
	if st.Ask != nil {
		st.askDialog(c)
	}
	if st.VaultPrompt {
		st.vaultDialog(c)
	}
	if st.About {
		st.aboutDialog(c)
	}
	if st.SessionOpen {
		st.sessionDialog(c)
	}
	if st.PaletteOpen {
		st.palette(c)
	}
	// Ctrl+Shift+P is the command palette, from anywhere, the terminal
	// included: it is the keyboard's way to the menus.
	c.OnShortcut(myui.Ctrl|myui.Shift, myui.KeyP, func() {
		st.Act.Do(st.openPalette)
	})
	// The filter has had its say by now: the terminal takes the keys back
	// unless a dialog, a menu or the filter has them.
	st.SearchFocused = st.HasSearchField && st.SearchField.FocusWithin()
	if st.HasTermFocus && st.takeKeys() && !st.TermFocus.Focused() {
		st.TermFocus.Focus()
	}
}

// body is what sits between the rails: the panes, and the panel beside them
// or in a corner of the window, as the dock says.
func (st *State) body(c *myui.Context) {
	// The settings are a tab of their own, with the whole width: nothing of
	// the panel is drawn beside them.
	if st.SettingsOpen {
		st.settingsView(c)
		return
	}
	dock := st.PanelDock
	if !st.PanelOpen {
		dock = ""
	}
	left := strings.HasPrefix(dock, "left")
	if strings.HasSuffix(dock, "top") || strings.HasSuffix(dock, "bottom") {
		myui.Column(c).Fill().Children(func() {
			if strings.HasSuffix(dock, "top") {
				st.dockRow(c, left)
			}
			st.panesView(c)
			if strings.HasSuffix(dock, "bottom") {
				st.dockRow(c, left)
			}
		})
		return
	}
	myui.Row(c).Fill().AlignItems(myui.Stretch).Children(func() {
		if left {
			st.panel(c)
		}
		st.panesView(c)
		if !left {
			st.panel(c)
		}
	})
}

// settingsView is the settings as a tab of the window: a strip with the one
// tab it has, and the page under it. The strip is drawn like a pane's, so
// that the tab reads as the tab it is; the panel is not beside it, which is
// what the whole width is for.
func (st *State) settingsView(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().Background(t.Background).Children(func() {
		myui.Row(c).Height(36).Shrink(0).FillWidth().Padding(6, 8, 0, 8).Gap(2).
			AlignItems(myui.Center).Background(t.Surface).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			tab := myui.Row(c).Key("settings-tab").Height(26).Shrink(0).
				Padding(0, 6, 0, 10).Gap(6).Radius(6).AlignItems(myui.Center).
				Cursor(myui.CursorPointer).Background(t.Background).
				Border(1, t.Border).Tooltip(T("Settings"))
			tab.Children(func() {
				myui.Icon(c, iconGearOn.svg).Size(12, 12).TextColor(t.TextMuted)
				myui.Text(c, T("Settings")).FontSize(12).SingleLine().TextColor(t.Text)
				x := myui.Box(c).Size(16, 16).Shrink(0).Radius(4).
					Cursor(myui.CursorPointer).AlignItems(myui.Center).
					Justify(myui.Center).Label(T("Close")).Tooltip(T("Close"))
				if x.Hovered() {
					x.Background(t.SurfacePressed)
				}
				x.Children(func() {
					myui.Icon(c, iconClose.svg).Size(10, 10).TextColor(t.TextMuted)
				})
				if x.Clicked() {
					st.CloseSettings(true)
				}
			})
		})
		st.settingsPage(c)
	})
}

// dockRow is the panel in a corner: half the height of the window, on the
// left or the right of the panes. The height is given, not grown into: the
// tree of hosts is taller than the half it may have, and growing would let
// it take the whole window.
func (st *State) dockRow(c *myui.Context, left bool) {
	height := (st.WindowH - 40) / 2
	myui.Row(c).Height(height).Shrink(0).FillWidth().AlignItems(myui.Stretch).Children(func() {
		if !left {
			myui.Spacer(c)
		}
		st.panel(c)
		if left {
			myui.Spacer(c)
		}
	})
}

// panesView is the middle of the window: the panes, arranged as the
// workspace has them, each with its own tabs and the one in front.
func (st *State) panesView(c *myui.Context) {
	if st.Tabs.Layout == nil || len(st.Tabs.Panes) < 2 {
		st.paneView(c, 0)
		return
	}
	st.nodeView(c, st.Tabs.Layout)
}

// nodeView draws a place in the layout: a leaf is one pane, a split is two
// places side by side or one above the other, and its ratio is the share of
// the room the first one takes, which the pointer can drag and a saved
// workspace keeps.
func (st *State) nodeView(c *myui.Context, n *layout.Node) {
	if n == nil {
		return
	}
	if n.IsLeaf() {
		if i := st.Tabs.PaneIndex(n.Pane); i >= 0 {
			st.paneView(c, i)
		}
		return
	}
	first := func() { st.nodeView(c, n.First) }
	second := func() { st.nodeView(c, n.Second) }
	if n.Dir == layout.Row {
		myui.SplitPercent(c, &n.Ratio, first, second).Fill()
		return
	}
	myui.SplitVerticalPercent(c, &n.Ratio, first, second).Fill()
}

// paneView is one pane: its tabs, and the terminal of the tab in front.
func (st *State) paneView(c *myui.Context, i int) {
	p := st.PaneAt(i)
	if p == nil {
		return
	}
	t := c.Theme()
	myui.Column(c).Fill().Background(t.Background).Children(func() {
		st.tabStrip(c, i)
		s := p.At()
		if s == nil {
			st.emptyPane(c)
			return
		}
		st.Act.TrackSize(s)
		term, ok := s.Term.(*terminal.Terminal)
		if !ok {
			return
		}
		v := terminal.View(c, term).Fill()
		if i == st.Tabs.Focus {
			// The terminal takes the keyboard unless a dialog, a menu, the
			// palette or the panel's filter is asking for it.
			if st.takeKeys() {
				v.AutoFocus()
			}
			st.TermFocus, st.HasTermFocus = v, true
			return
		}
		if v.Focused() {
			// The pointer picked this pane's terminal, so the tabs and the
			// title bar follow it.
			st.Tabs.Focus = i
			st.Act.Invalidate()
		}
	})
}

// tabStrip is a pane's tabs, the button that adds one, and the list of the
// ones the strip is too narrow to show.
func (st *State) tabStrip(c *myui.Context, i int) {
	p := st.PaneAt(i)
	t := c.Theme()
	ts := st.tabScrollOf(p)
	myui.Row(c).Height(34).Shrink(0).FillWidth().Padding(0, 8, 0, 6).Gap(4).
		AlignItems(myui.Stretch).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		tabs := myui.ScrollHorizontal(c).Grow(1).Height(34).Gap(0).
			AlignItems(myui.Stretch).Scrollbars(false).TrackScroll(&ts.scroll)
		// A tab bar scrolls sideways with the wheel, without asking for
		// Shift as a scroll view would.
		tabs.HandleInput(func(ev myui.InputEvent) bool {
			if ev.Kind != myui.InputScroll || ev.DX == 0 && ev.DY == 0 {
				return false
			}
			if ev.DX != 0 {
				ts.scroll.X += ev.DX
			} else {
				ts.scroll.X += ev.DY
			}
			return true
		})
		tabs.Children(func() {
			for j, s := range p.Tabs {
				tab := st.tab(c, i, j, s)
				if j == p.Current && ts.current != p.Current {
					// The tab in front changed, by opening another, by a
					// click in the panel, or by a close: show it, rather
					// than leave it clipped past the strip's end.
					tab.ScrollIntoView()
				}
			}
			ts.current = p.Current
		})
		plus := myui.Box(c).Size(24, 34).Shrink(0).Cursor(myui.CursorPointer).
			AlignItems(myui.Center).Justify(myui.Center).Label(T("New connection…")).
			Tooltip(T("New connection…"))
		switch {
		case plus.Pressed():
			plus.Background(t.SurfacePressed)
		case plus.Hovered():
			plus.Background(t.SurfaceHover)
		}
		plus.Children(func() {
			myui.Icon(c, iconAdd.svg).Size(14, 14).TextColor(t.TextMuted)
		})
		if plus.Clicked() {
			st.Act.Do(st.Act.OpenForm)
		}
		// The strip scrolls, so a tab can be out of sight; the list names
		// them all and goes to the one picked, as the window this bar is
		// copied from does.
		list := myui.Box(c).Size(24, 34).Shrink(0).Cursor(myui.CursorPointer).
			AlignItems(myui.Center).Justify(myui.Center).Label(T("All tabs"))
		switch {
		case list.Hovered():
			list.Background(t.SurfaceHover)
		}
		list.Children(func() {
			myui.Icon(c, iconDown.svg).Size(16, 16).TextColor(t.TextMuted)
		})
		list.Menu(func(m *myui.Menu) {
			for j, s := range p.Tabs {
				j, s := j, s
				if m.Item(s.TabLabel()).Radio(j == p.Current).Chosen() {
					st.Act.Do(func() {
						st.Tabs.Focus = i
						p.Current = j
					})
				}
			}
		})
	})
}

// tabMenu is what a right click on a tab offers: its colour, the actions
// that act on the session in front, and the way the panes lie.
func (st *State) tabMenu(c *myui.Context, m *myui.Menu, pi, ti int, s *session.Session, focusTab func()) {
	m.Submenu(T("Tab colour"), func(sm *myui.Menu) {
		for _, name := range tabColors {
			name := name
			label := T("Theme colour")
			if name != "" {
				label = T(name)
			}
			if sm.Item(label).Radio(strings.EqualFold(s.Host.Color, name)).Chosen() {
				st.Act.Do(func() { st.Act.TabColor(s.Host.ID(), name) })
			}
		}
	})
	if m.Item(T("Copy address")).Chosen() {
		c.WriteClipboard(s.Addr())
	}
	m.Separator()
	if m.Item(T("Reconnect")).Chosen() {
		st.Act.Do(func() { focusTab(); st.Act.Reconnect() })
	}
	if m.Item(T("Clear screen")).Chosen() {
		st.Act.Do(func() { focusTab(); st.Act.ClearScreen() })
	}
	m.Separator()
	// One above the other first, side by side second, as the window this
	// menu is copied from has them.
	if m.Item(T("One above the other")).Chosen() {
		st.Act.Do(func() { focusTab(); st.Act.Split(false) })
	}
	if m.Item(T("Side by side")).Chosen() {
		st.Act.Do(func() { focusTab(); st.Act.Split(true) })
	}
	if m.Item(T("Unsplit")).Disabled(len(st.Tabs.Panes) < 2).Chosen() {
		st.Act.Do(st.Act.Unsplit)
	}
	m.Separator()
	// The broadcast is about the panes open, which is what this menu
	// knows about, so it lives here and not in the view menu.
	if m.Item(T("Broadcast input")).Checked(st.Broadcast).Chosen() {
		st.Broadcast = !st.Broadcast
	}
	m.Separator()
	if m.Item(T("Close tab")).Chosen() {
		st.Act.Do(func() { st.Act.CloseTab(pi, ti) })
	}
	if m.Item(T("Close all tabs")).Chosen() {
		st.Act.Do(st.Act.CloseAll)
	}
}

// tab is one tab of a pane, with the button that closes it: a segment of the
// strip, square, the one in front lifted onto the terminal's own colour with
// the accent drawn over its top edge.
func (st *State) tab(c *myui.Context, pi, ti int, s *session.Session) myui.Element {
	t := c.Theme()
	sel := pi == st.Tabs.Focus && ti == st.PaneAt(pi).Current
	tab := myui.Row(c).Key(s.Key()).Height(34).Shrink(0).Padding(0, 12).Gap(6).
		AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(s.Addr())
	switch {
	case sel:
		// The line over the top edge is the accent, the body is the colour
		// of what the tab shows, so the two look like one surface.
		tab.Background(t.Background).BorderWidth(2, 0, 0, 0).BorderColor(t.Accent)
	case tab.Hovered():
		tab.Background(t.SurfaceHover).BorderWidth(0, 1, 0, 0).BorderColor(t.Border)
	default:
		tab.BorderWidth(0, 1, 0, 0).BorderColor(t.Border)
	}
	tab.Children(func() {
		if st.Count(s.ID()) > 1 {
			myui.Text(c, strconv.Itoa(st.instanceNo(s))).FontSize(10).TextColor(t.TextMuted)
		}
		if ink := colorOf(s.Host.Color); ink.A > 0 {
			myui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(ink)
		}
		myui.Icon(c, pick(sel, iconTermOn, iconTerminal).svg).Size(12, 12).TextColor(t.TextMuted)
		ink := t.TextMuted
		if sel {
			ink = t.Text
		}
		myui.Text(c, s.TabLabel()).FontSize(12).SingleLine().TextColor(ink)
		// Only the tab in front carries the close button: the strip is a row
		// of what is open, not of buttons.
		if !sel && !tab.Hovered() {
			return
		}
		x := myui.Box(c).Size(16, 16).Shrink(0).Radius(4).Cursor(myui.CursorPointer).
			AlignItems(myui.Center).Justify(myui.Center).Label(T("Close")).Tooltip(T("Close"))
		if x.Hovered() {
			x.Background(t.SurfacePressed)
		}
		x.Children(func() {
			myui.Icon(c, iconClose.svg).Size(10, 10).TextColor(t.TextMuted)
		})
		if x.Clicked() {
			st.Act.Do(func() { st.Act.CloseTab(pi, ti) })
		}
	})
	// The menu acts on this tab, not on the one in front: pick it first, so
	// that the actions that only know a session know the right one.
	focusTab := func() {
		st.Tabs.Focus = pi
		if p := st.PaneAt(pi); p != nil {
			p.Current = ti
		}
	}
	tab.ContextMenu(func(m *myui.Menu) {
		st.tabMenu(c, m, pi, ti, s, focusTab)
	})
	if tab.Clicked() {
		st.Act.Do(focusTab)
	}
	return tab
}

// emptyPane is a pane with no tab, telling how to open one.
func (st *State) emptyPane(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().AlignItems(myui.Center).Justify(myui.Center).Gap(10).Children(func() {
		myui.Icon(c, iconTerminal.svg).Size(26, 26).TextColor(t.TextMuted)
		myui.Text(c, T("No session open")).FontSize(13).Bold().TextColor(t.Text)
		myui.Text(c, T("Pick a host in the panel, or add one with +.")).FontSize(12).TextColor(t.TextMuted)
		myui.Button(c, T("New connection…")).OnClick(st.Act.OpenForm)
	})
}
