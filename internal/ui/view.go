package ui

import (
	"sshterm/internal/layout"
	"strconv"

	"github.com/egoist/mygo/plugins/terminal"
	myui "github.com/egoist/mygo/ui"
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
	// The stacks are what the window draws; the summary a start reads back
	// from the settings is turned into stacks here, once per frame.
	st.SyncPanels()
	// The file view follows the session in front, listing its home the
	// first time the panel shows it.
	if st.Shown(ViewFiles) {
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

// railAndBody lays the window out: a rail and its dock on each side, and the
// page in what is left. A side without a view shows neither.
func (st *State) railAndBody(c *myui.Context) {
	myui.Row(c).Fill().AlignItems(myui.Stretch).Children(func() {
		st.rail(c, "left")
		st.dockColumn(c, "left")
		st.work(c)
		st.dockColumn(c, "right")
		st.rail(c, "right")
	})
}

// dockColumn is one side of the window: the views stacked in it, top first,
// each taking its share of the height, and the handle that drags its width.
func (st *State) dockColumn(c *myui.Context, side string) {
	views := st.dockList(side)
	if len(views) == 0 {
		return
	}
	if side == "right" {
		st.dockHandle(c, side)
		st.dockStack(c, side, views)
		return
	}
	st.dockStack(c, side, views)
	st.dockHandle(c, side)
}

// dockStack draws the views of one side: one above the other, parted by the
// 1px border each but the first one carries.
// dockStack is the dock of one side: its views in a column, one above the
// other, parted by the split handle the pointer drags to give one of them
// more room. The shares are kept beside the views, so dragging one does not
// move the others about on the next frame.
func (st *State) dockStack(c *myui.Context, side string, views []int) {
	if len(views) == 0 {
		return
	}
	t := c.Theme()
	// The line that parts the dock from the page is on its inner side.
	border := [4]float32{0, 1, 0, 0}
	if side == "right" {
		border = [4]float32{0, 0, 0, 1}
	}
	b := myui.Column(c).Key("dock-"+side).Width(st.dockWidth(side)).FillHeight().Shrink(0).
		Background(t.Surface).BorderWidth(border[0], border[1], border[2], border[3]).BorderColor(t.Border)
	b.Children(func() {
		if len(views) == 1 {
			st.panel(c, views[0], side, false)
			return
		}
		st.splitDock(c, side, views, 0)
	})
}

// splitDock draws views[at:] as a split: the view at the top, the rest under
// it, which is what a stack of three or more ends up as.
func (st *State) splitDock(c *myui.Context, side string, views []int, at int) {
	share := st.dockShare(side, at)
	myui.SplitVerticalPercent(c, share, func() {
		st.panel(c, views[at], side, at > 0)
	}, func() {
		if at+2 == len(views) {
			st.panel(c, views[at+1], side, true)
			return
		}
		st.splitDock(c, side, views, at+1)
	})
}

// dockShare is the share of the room the view at index at takes, out of the
// views from there down: half each until the pointer says otherwise.
func (st *State) dockShare(side string, at int) *float32 {
	shares := st.dockSplits(side)
	for len(*shares) <= at {
		*shares = append(*shares, dockEvenShare)
	}
	return &(*shares)[at]
}

// dockSplits is the shares of one side, which belong to the window and are
// not kept: a dock's shape is read from the settings, its shares are not.
func (st *State) dockSplits(side string) *[]float32 {
	if side == "right" {
		return &st.DockRSplit
	}
	return &st.DockLSplit
}

// dockEvenShare is where a stack starts: the views take the room in equal
// parts until one of them is dragged. SplitPercent takes a percentage.
const dockEvenShare float32 = 50

// dockHandle is the 5px strip the pointer drags to make a dock wider or
// narrower, and double clicks to put back the width it starts at.
func (st *State) dockHandle(c *myui.Context, side string) {
	h := myui.Box(c).Key("dock-handle-" + side).Width(dockHandle).FillHeight().Shrink(0).
		Cursor(myui.CursorResizeEW)
	if dx, _, held := h.Dragged(); held && dx != 0 {
		if side == "right" {
			dx = -dx
		}
		st.Act.ResizeDock(side, dx)
	}
	// The width is the settings' once the pointer lets go, not once per
	// frame of the drag.
	if _, _, done := h.DragEnded(); done {
		st.Act.RememberUI()
	}
	if h.DoubleClicked() {
		st.Act.ResetDock(side)
	}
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
