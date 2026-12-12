package ui

// view.go: the window's frame, and the only place a frame is assembled.
// view draws the sidebar, the tab bar, the dock column and the work area in order;
// paint puts the theme on the context first; docksAndBody, pageAndBottom and
// keyHint are the pieces of that order; shortcutDef and its sc* values are the
// shortcuts the start page names for itself, so a hint cannot outlive its binding.
// Each piece is drawn elsewhere (sidebar.go, tabbar.go, dockview.go, workarea.go,
// launchpad.go); this file decides where they go and nothing about how they look.

import (
	"github.com/egoist/mygo/plugins/terminal"
	myui "github.com/egoist/mygo/ui"
)

// shortcutDef is one of the window's keyboard shortcuts: the modifiers and
// key the window listens for, and the label the start page prints for it.
// Registering from the same value the hint reads keeps a hint from naming a
// key nothing is bound to.
type shortcutDef struct {
	mods  myui.Modifiers
	key   myui.Key
	label string
}

// The shortcuts the start page hints at, each bound in view below. The two
// the session menu shows beside its rows are here as well: a menu bar draws
// the key beside the item, and the key does what the item does.
var (
	scPalette  = shortcutDef{myui.Ctrl | myui.Shift, myui.KeyP, "Ctrl+Shift+P"}
	scFind     = shortcutDef{myui.Ctrl, myui.KeyF, "Ctrl+F"}
	scTunnels  = shortcutDef{myui.Ctrl, myui.KeyT, "Ctrl+T"}
	scFocus    = shortcutDef{0, myui.KeyF11, "F11"}
	scCloseTab = shortcutDef{myui.Ctrl | myui.Shift, myui.KeyW, "Ctrl+Shift+W"}
	scQuit     = shortcutDef{myui.Ctrl | myui.Shift, myui.KeyQ, "Ctrl+Shift+Q"}
)

// paint puts the window's theme on the context before anything is drawn in
// it. Every window has a context of its own — the main one and the connection
// dialog — and mygo hands a new one its light default, so a surface drawn
// without this line comes out light inside a dark window. Both views call it
// first, and anything that opens a third window has to as well.
func (st *State) paint(c *myui.Context) {
	// The palette rides on the theme the system hands out, so this has to
	// come first: the widgets below ask c.Theme() for their colors.
	c.SetTheme(st.WindowTheme())
}

// view builds a frame of the window.
func (st *State) view(c *myui.Context) {
	st.paint(c)
	st.Dark = c.Theme().Dark
	st.WindowW, st.WindowH = c.Size()
	st.HasTermFocus = false
	st.Act.SyncTitle()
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
		if st.FocusMode {
			st.focusStrip(c)
			st.work(c)
			return
		}
		st.menuBar(c)
		st.docksAndBody(c)
		st.statusBar(c)
	})
	if st.MenuOpen >= 0 {
		st.menuPopup(c)
	}
	if st.Ask != nil {
		st.askDialog(c)
	}
	if st.VaultPrompt {
		st.vaultDialog(c)
	}
	if st.RenameOpen {
		st.renameDialog(c)
	}
	if st.PaletteOpen {
		st.palette(c)
	}
	if st.EndingsOpen {
		st.endingsDialog(c)
	}
	// Ctrl+Shift+P is the command palette, from anywhere, the terminal
	// included: it is the keyboard's way to the menus.
	c.OnShortcut(scPalette.mods, scPalette.key, func() {
		st.Act.Do(st.openPalette)
	})
	// Ctrl+Tab walks the tabs of the pane in front, the shift going back, as
	// a browser does: the strip can be long and the pointer elsewhere.
	c.OnShortcut(myui.Ctrl, myui.KeyTab, func() { st.Act.Do(func() { st.tabBy(1) }) })
	if st.EditorOpen {
		c.OnShortcut(myui.Ctrl, myui.KeyS, func() { st.Act.Do(st.Act.SaveEditor) })
	}
	c.OnShortcut(myui.Ctrl|myui.Shift, myui.KeyTab, func() { st.Act.Do(func() { st.tabBy(-1) }) })
	// F11 is focus mode: the page alone, with the strip that leads back.
	c.OnShortcut(scFocus.mods, scFocus.key, func() {
		st.Act.Do(func() {
			st.FocusMode = !st.FocusMode
			st.CloseMenu()
		})
	})
	// Ctrl+F finds in the terminal in front: the search is the terminal's,
	// so the bar only says what to look for.
	c.OnShortcut(scFind.mods, scFind.key, func() {
		st.Act.Do(func() {
			st.FindOpen = true
			st.FindQuery, st.FindText = "", ""
		})
	})
	// Ctrl+T raises the tunnels, which belong to the window and not to the
	// tab in front: the title bar's button is the pointer's way to them.
	c.OnShortcut(scTunnels.mods, scTunnels.key, func() {
		st.Act.Do(st.Act.OpenTunnelForm)
	})
	// Ctrl+Shift+W closes the tab in front, Ctrl+Shift+Q the window: the keys
	// the session menu shows beside those rows. The menu closes first, as it
	// does when its own item is chosen.
	c.OnShortcut(scCloseTab.mods, scCloseTab.key, func() {
		st.Act.Do(func() {
			st.CloseMenu()
			if st.Active() != nil {
				st.Act.CloseCurrent()
			}
		})
	})
	c.OnShortcut(scQuit.mods, scQuit.key, func() {
		st.Act.Do(func() {
			st.CloseMenu()
			st.Act.Quit()
		})
	})
	if st.SearchOpen && !st.EditorOpen && st.MenuOpen < 0 && !st.overlayDialog() && !st.PaletteOpen {
		c.OnShortcut(0, myui.KeyEscape, func() { st.Act.Do(st.Act.CloseSearch) })
	} else if st.FindOpen && !st.SearchOpen && !st.EditorOpen {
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

// docksAndBody lays the window out: a dock on each side, the page with the
// dock under it in what is left. A dock without a view takes no room at all.
func (st *State) docksAndBody(c *myui.Context) {
	myui.Row(c).FillWidth().Grow(1).Shrink(1).MinHeight(0).AlignItems(myui.Stretch).Children(func() {
		st.dockColumn(c, "left")
		st.pageAndBottom(c)
		st.dockColumn(c, "right")
	})
}

// pageAndBottom is the page, and the dock under it when it shows anything
// (ADR-35). The bottom dock takes the width the two sides leave, so that the
// sides keep the whole height of the window. The page gives the dock its
// height and clips itself to what is left: a tall start page that refused to
// shrink would push the dock's foot out of the window.
func (st *State) pageAndBottom(c *myui.Context) {
	if len(st.dockPanes("bottom")) == 0 {
		st.work(c)
		return
	}
	// The page gets the height the dock, the handle and the menu row leave,
	// and clips to it: the start page is taller than that in a short window,
	// and a page that kept its own height pushed the dock's foot — the line
	// of counts — out under the window's edge.
	room := max(st.WindowH-MenuRowHeight-StatusRowHeight-dockHandle-st.dockHeight(), 0)
	myui.Column(c).Grow(1).Shrink(1).AlignItems(myui.Stretch).Children(func() {
		myui.Column(c).Height(room).Shrink(0).Clip().Children(func() { st.work(c) })
		st.dockHandle(c, "bottom")
		st.dockStack(c, "bottom")
	})
}

func (st *State) keyHint(c *myui.Context, keys, label string) {
	t := c.Theme()
	myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
		myui.Box(c).Padding(2, 6).Radius(RadiusControl).Background(t.Surface).
			BorderWidth(1).BorderColor(t.Border).Children(func() {
			myui.Text(c, keys).FontSize(10).TextColor(t.TextMuted)
		})
		myui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
	})
}
