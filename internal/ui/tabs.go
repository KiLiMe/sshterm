package ui

import (
	"fmt"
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

// tabStrip is a pane's tabs, the button that adds one, and the list of the
// ones the strip is too narrow to show.
func (st *State) tabStrip(c *myui.Context, i int, extra ...func()) {
	p := st.PaneAt(i)
	t := c.Theme()
	ts := st.tabScrollOf(p)
	myui.Row(c).Height(32).Shrink(0).FillWidth().Padding(2, 8, 0, 6).Gap(2).
		AlignItems(myui.End).Background(t.Surface).Children(func() {
		tabs := myui.ScrollHorizontal(c).Grow(1).Height(RowList).Gap(0).
			AlignItems(myui.End).Scrollbars(false).TrackScroll(&ts.scroll)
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
				if j > 0 {
					activeLeft := piFocus(st, i, j-1)
					activeCur := piFocus(st, i, j)
					tabDivider(c, !activeLeft && !activeCur)
				}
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
				if len(p.Tabs) > 0 {
					tabDivider(c, false)
				}
				tab()
			}
			ts.current = p.Current
		})
		plus := myui.Box(c).Size(26, 26).Shrink(0).Radius(RadiusControl).Cursor(myui.CursorPointer).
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
		list := myui.Box(c).Size(26, 26).Shrink(0).Radius(RadiusControl).Cursor(myui.CursorPointer).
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

func piFocus(st *State, pi, ti int) bool {
	p := st.PaneAt(pi)
	return p != nil && pi == st.Tabs.Focus && ti == p.Current
}

func tabDivider(c *myui.Context, visible bool) {
	t := c.Theme()
	col := t.Border
	if !visible {
		col = myui.Color{}
	}
	myui.Box(c).Width(1).Height(16).Shrink(0).Margin(0, 2, 7, 2).Background(col)
}

// tabMenu is what a right click on a tab offers: its colour, the actions
// that act on the session in front, and the way the panes lie.
func (st *State) tabMenu(c *myui.Context, m *myui.Menu, pi, ti int, s *session.Session, focusTab func()) {
	m.Submenu(T("Tab colour"), func(sm *myui.Menu) {
		for _, name := range tabColors {
			name := name
			label := T("Theme colour")
			if name != "" {
				label = T(colorLabel(name))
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
		st.Act.Do(func() { focusTab(); st.Act.Unsplit() })
		return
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
	if m.Item(st.closeAllLabel()).Chosen() {
		st.Act.Do(st.Act.CloseAll)
	}
}

// closeAllLabel names closing every session of the window, with how many
// there are: the menus and the palette say what the click would close.
func (st *State) closeAllLabel() string {
	return fmt.Sprintf(T("Close all %d sessions in this window"), len(st.Tabs.All()))
}

// tab is one tab of a pane, with the button that closes it: a segment of the
// strip, square, the one in front lifted onto the terminal's own colour with
// the accent drawn over its top edge.
func (st *State) tab(c *myui.Context, pi, ti int, s *session.Session) myui.Element {
	t := c.Theme()
	sel := pi == st.Tabs.Focus && ti == st.PaneAt(pi).Current
	tab := myui.Row(c).Key(s.Key()).Height(RowList).Shrink(0).Padding(0, 10, 0, 12).Gap(6).
		Radius(6, 6, 0, 0).AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(s.Addr()).MaxWidth(240)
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
		// Windows Terminal-style active tab: lifts onto the pane background
		// with rounded top corners and no separating borders.
		tab.Background(t.Background)
	case tab.Hovered():
		tab.Background(t.SurfaceHover)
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
		iconInk := t.TextMuted
		if sel {
			iconInk = t.Accent
		}
		myui.Icon(c, pick(sel, iconTermOn, iconTerminal).svg).Size(12, 12).TextColor(iconInk)
		ink := t.TextMuted
		if sel {
			ink = t.Text
		}
		label := myui.Text(c, s.TabLabel()).FontSize(12).SingleLine().TextColor(ink)
		if sel {
			label.Bold()
		}
		// The close button keeps its room on every tab and fades out on the
		// ones behind: a button that came and went would widen the tab under
		// the pointer as it slid along the strip.
		x := myui.Box(c).Size(16, 16).Shrink(0).Radius(RadiusControl).Cursor(myui.CursorPointer).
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
		// Bringing a session to the front is all a tab press does: the app's
		// own pages are windows of their own, which a tab press does not close
		// (ADR-67, ADR-68).
		st.Act.Do(focusTab)
	}
	return tab
}

// emptyPane is a pane with no tab, telling how to open one.
