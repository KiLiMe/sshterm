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
	if th := st.windowTheme(SystemDark()); th != nil {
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
		st.railAndBody(c)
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
	if st.RenameOpen {
		st.renameDialog(c)
	}
	if st.PaletteOpen {
		st.palette(c)
	}
	// Ctrl+Shift+P is the command palette, from anywhere, the terminal
	// included: it is the keyboard's way to the menus.
	c.OnShortcut(myui.Ctrl|myui.Shift, myui.KeyP, func() {
		st.Act.Do(st.openPalette)
	})
	// Ctrl+Tab walks the tabs of the pane in front, the shift going back, as
	// a browser does: the strip can be long and the pointer elsewhere.
	c.OnShortcut(myui.Ctrl, myui.KeyTab, func() { st.Act.Do(func() { st.tabBy(1) }) })
	if st.EditorOpen {
		c.OnShortcut(myui.Ctrl, myui.KeyS, func() { st.Act.Do(st.Act.SaveEditor) })
	}
	if st.EditorOpen {
		c.OnShortcut(myui.Ctrl, myui.KeyS, func() { st.Act.Do(st.Act.SaveEditor) })
	}
	c.OnShortcut(myui.Ctrl|myui.Shift, myui.KeyTab, func() { st.Act.Do(func() { st.tabBy(-1) }) })
	// Ctrl+F finds in the terminal in front: the search is the terminal's,
	// so the bar only says what to look for.
	c.OnShortcut(myui.Ctrl, myui.KeyF, func() {
		st.Act.Do(func() {
			st.FindOpen = true
			st.FindQuery, st.FindText = "", ""
		})
	})
	if st.FindOpen {
		c.OnShortcut(0, myui.KeyEscape, func() {
			st.Act.Do(func() {
				if s := st.Active(); s != nil {
					if term, ok := s.Term.(*terminal.Terminal); ok {
						st.closeFind(term)
						return
					}
				}
				st.FindOpen = false
			})
		})
	}
	// The filter has had its say by now: the terminal takes the keys back
	// unless a dialog, a menu or the filter has them.
	st.SearchFocused = st.HasSearchField && st.SearchField.FocusWithin(c)
	if st.HasTermFocus && st.takeKeys() && !st.TermFocus.Focused() {
		st.TermFocus.Focus()
	}
}

// railAndBody puts the strip of buttons and the page together: the strip on
// whichever edge it was told to sit on — the right one being where the panel
// is by default — and the page in what is left.
func (st *State) railAndBody(c *myui.Context) {
	switch st.RailDockName() {
	case "top":
		myui.Column(c).Fill().Children(func() {
			st.rail(c)
			st.body(c)
		})
	case "bottom":
		myui.Column(c).Fill().Children(func() {
			st.body(c)
			st.rail(c)
		})
	case "right":
		myui.Row(c).Fill().AlignItems(myui.Stretch).Children(func() {
			st.body(c)
			st.rail(c)
		})
	default:
		myui.Row(c).Fill().AlignItems(myui.Stretch).Children(func() {
			st.rail(c)
			st.body(c)
		})
	}
}

// railRight says whether the strip belongs on the window's right edge.
func (st *State) railRight() bool {
	return st.RailDockName() == "right"
}

// body is what sits between the rails: the panes, and the panel beside them
// or in a corner of the window, as the dock says.
func (st *State) body(c *myui.Context) {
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
			st.work(c)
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
		st.work(c)
		if !left {
			st.panel(c)
		}
	})
}

// work is what the panes' room holds: the terminals, or the card that a
// tab of the strip put in front of them. The settings and the session's
// settings are tabs of that strip, so the panel stays beside them and the
// sessions are one click away.
func (st *State) work(c *myui.Context) {
	if st.EditorOpen {
		st.editorCard(c)
		return
	}
	if st.SearchOpen {
		st.searchPanelView(c)
		return
	}
	if !st.SettingsOpen && !st.SessionOpen {
		st.panesView(c)
		return
	}
	t := c.Theme()
	// One card at a time, and only its own tab: a strip that named both
	// would say both are open, which they are not.
	myui.Column(c).Fill().Background(t.Background).Children(func() {
		if st.SettingsOpen {
			st.tabStrip(c, st.Tabs.Focus, func() { st.settingsTab(c) })
			st.settingsPage(c)
			return
		}
		st.tabStrip(c, st.Tabs.Focus, func() { st.sessionTab(c) })
		st.sessionPage(c)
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

// paneView is one pane: its tabs, and the terminal of the tab in front. The
// frame is drawn around it, so that two panes side by side read as two and
// not as one wide one, and the pane the keys go to is framed in the accent.
func (st *State) paneView(c *myui.Context, i int) {
	p := st.PaneAt(i)
	if p == nil {
		return
	}
	t := c.Theme()
	frame := t.Border
	if i == st.Tabs.Focus && len(st.Tabs.Panes) > 1 {
		frame = t.Accent
	}
	myui.Column(c).Fill().Background(t.Background).BorderWidth(1).BorderColor(frame).Children(func() {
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
		if i == st.Tabs.Focus && st.FindOpen {
			st.findBar(c, term)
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

// findBar is the terminal's search, over it: the text, how many matches it
// has, the arrows that walk them and the cross that ends it. The terminal
// itself highlights the matches and scrolls the selected one into view, so
// this bar only says what to look for.
func (st *State) findBar(c *myui.Context, term *terminal.Terminal) {
	t := c.Theme()
	if st.FindQuery != st.FindText {
		st.FindText = st.FindQuery
		term.Search(st.FindQuery)
	}
	status := term.SearchStatus()
	myui.Row(c).Height(30).Shrink(0).FillWidth().Padding(0, 8).Gap(6).
		AlignItems(myui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		box := myui.SearchField(c, &st.FindQuery).
			Placeholder(T("Search this terminal…")).Width(240)
		box.Bind(&st.SearchField)
		st.HasSearchField = true
		count := ""
		switch {
		case status.Searching:
			count = strconv.Itoa(status.Total) + "…"
		case status.Total > 0 && status.Selected == 0:
			count = strconv.Itoa(status.Total)
		case status.Total > 0:
			count = strconv.Itoa(status.Selected) + " / " + strconv.Itoa(status.Total)
		case status.Text != "":
			count = T("No match")
		}
		myui.Text(c, count).FontSize(11).TextColor(t.TextMuted).Shrink(0)
		step := func(icon *icon, label string, fn func()) {
			b := myui.Box(c).Size(22, 22).Shrink(0).Radius(4).Cursor(myui.CursorPointer).
				AlignItems(myui.Center).Justify(myui.Center).Label(T(label)).Tooltip(T(label))
			if b.Hovered() {
				b.Background(t.SurfaceHover)
			}
			b.Children(func() { myui.Icon(c, icon.svg).Size(14, 14).TextColor(t.TextMuted) })
			if b.Clicked() {
				fn()
				st.Act.Invalidate()
			}
		}
		step(iconUp, "Previous match", term.SearchPrevious)
		step(iconDown, "Next match", term.SearchNext)
		myui.Box(c).Grow(1)
		step(iconClose, "Close the search", func() { st.closeFind(term) })
	})
}

// closeFind ends the search, its highlights with it, and puts the bar away.
func (st *State) closeFind(term *terminal.Terminal) {
	st.FindOpen, st.FindQuery, st.FindText = false, "", ""
	term.EndSearch()
}

// tabBy brings the tab at the pointer's step in front, the tabs of the pane
// in front going round: the last one's next is the first.
func (st *State) tabBy(step int) {
	p := st.PaneAt(st.Tabs.Focus)
	if p == nil || len(p.Tabs) < 2 {
		return
	}
	n := len(p.Tabs)
	p.Current = ((p.Current+step)%n + n) % n
	st.Act.Invalidate()
}

// tabDrag is what a tab carries while it is dragged: which tab, in which
// pane, so a drop anywhere else can put it there.
type tabDrag struct{ pi, ti int }

// tabStrip is a pane's tabs, the button that adds one, and the list of the
// ones the strip is too narrow to show.
func (st *State) tabStrip(c *myui.Context, i int, extra ...func()) {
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
			// The settings are one more tab of the strip, at its end.
			for _, tab := range extra {
				tab()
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
	{
		pin := T("Pin tab")
		if s.Pinned() {
			pin = T("Unpin tab")
		}
		if m.Item(pin).Chosen() {
			st.Act.Do(func() { st.Act.TogglePin(pi, ti) })
		}
	}
	if m.Item(T("Rename…")).Chosen() {
		st.Act.Do(func() { st.Act.OpenRename(s.Key()) })
	}
	m.Separator()
	if m.Item(T("Close tab")).Chosen() {
		st.Act.Do(func() { st.Act.CloseTab(pi, ti) })
	}
	if m.Item(T("Close other tabs")).Disabled(len(st.PaneAt(pi).Tabs) < 2).Chosen() {
		st.Act.Do(func() { st.Act.CloseOthers(pi, ti) })
	}
	if m.Item(T("Close tabs to the right")).Disabled(ti >= len(st.PaneAt(pi).Tabs)-1).Chosen() {
		st.Act.Do(func() { st.Act.CloseRight(pi, ti) })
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
	// The settings are a tab of the same strip; while they are in front,
	// no session tab is, and a click on one brings it back.
	sel := !st.SettingsOpen && pi == st.Tabs.Focus && ti == st.PaneAt(pi).Current
	tab := myui.Row(c).Key(s.Key()).Height(34).Shrink(0).Padding(0, 12).Gap(6).
		AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(s.Addr()).MaxWidth(260)
	// The middle button closes the tab it points at, as it does in the window
	// this bar is copied from: a press, not a click, so a tab that shifts
	// under the pointer does not take the wrong one.
	tab.HandleInput(func(ev myui.InputEvent) bool {
		if ev.Kind != myui.InputPointerDown || ev.Button != 2 {
			return false
		}
		st.Act.Do(func() { st.Act.CloseTab(pi, ti) })
		return true
	})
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
	// A tab can be dragged along its strip: the tab it is let go on takes
	// its place, and a line marks where it would land.
	tab.Drag(tabDrag{pi: pi, ti: ti})
	if d, ok := myui.DragOver[tabDrag](tab); ok && d.pi == pi && d.ti != ti {
		tab.DrawOver(func(p *myui.Painter, r myui.Rect) {
			p.Fill(myui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, t.Accent, 0)
		})
	}
	if d, ok := myui.Drop[tabDrag](tab); ok && d.pi == pi && d.ti != ti {
		st.Act.Do(func() { st.Act.MoveTab(pi, d.ti, ti) })
	}
	tab.Children(func() {
		if st.Count(s.ID()) > 1 {
			myui.Text(c, strconv.Itoa(st.instanceNo(s))).FontSize(10).TextColor(t.TextMuted)
		}
		if ink := colorOf(s.Host.Color); ink.A > 0 {
			myui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(ink)
		}
		// A pinned tab sits at the front of the strip; a small accent
		// square is what says it will survive Close others.
		if s.Pinned() {
			myui.Box(c).Size(6, 6).Shrink(0).Radius(1).Background(t.Accent)
		}
		myui.Icon(c, pick(sel, iconTermOn, iconTerminal).svg).Size(12, 12).TextColor(t.TextMuted)
		ink := t.TextMuted
		if sel {
			ink = t.Text
		}
		myui.Text(c, s.TabLabel()).FontSize(12).SingleLine().TextColor(ink)
		// The close button keeps its room on every tab and fades out on the
		// ones behind: a button that came and went would widen the tab under
		// the pointer as it slid along the strip.
		x := myui.Box(c).Size(16, 16).Shrink(0).Radius(4).Cursor(myui.CursorPointer).
			AlignItems(myui.Center).Justify(myui.Center).Label(T("Close")).Tooltip(T("Close"))
		if !sel && !tab.Hovered() {
			x.Opacity(0)
		}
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
		st.Act.Do(func() {
			st.SettingsOpen = false
			focusTab()
		})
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
