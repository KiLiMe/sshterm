package ui

import (
	"sshterm/internal/session"
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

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

// tabWithClose is the tab of a card that is not a session — the settings and
// the session settings sit in the strip the sessions do — drawn like the
// others, its ✕ closing whatever opened it.
func (st *State) tabWithClose(c *myui.Context, key, label string, ic *icon, close func()) {
	t := c.Theme()
	tab := myui.Row(c).Key(key).Height(34).Shrink(0).Padding(0, 12).Gap(6).
		AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(T(label)).
		Background(t.Background).BorderWidth(2, 0, 0, 0).BorderColor(t.Accent)
	tab.Children(func() {
		myui.Icon(c, ic.svg).Size(12, 12).TextColor(t.TextMuted)
		myui.Text(c, T(label)).FontSize(12).SingleLine().TextColor(t.Text)
		closeBox(c, 16, 10, t.SurfacePressed, close)
	})
}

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
		x := closeBox(c, 16, 10, t.SurfacePressed, func() {
			st.Act.Do(func() { st.Act.CloseTab(pi, ti) })
		})
		if !sel && !tab.Hovered() {
			x.Opacity(0)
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
