// panels.go holds where the views live: the left and the right column of the
// window, each a stack of panes, each pane the tabs of views it shows.
// The commands that move a view around are dockcmds.go, the widths and limits
// dockwidth.go, and the drawing of the column dockview.go.
package ui

import (
	"strconv"
)

// dockSides are the three docks of the window a column can take: the two
// sides and the one under the page.
var dockSides = []string{"left", "right", "bottom"}

// ParseSide reads a dock of the window, "" when unknown. The quadrants the
// window used to keep — a side and its two halves — read as their side, so
// the settings of an older start still name a dock.
func ParseSide(name string) string {
	switch name {
	case "left", "left-top", "left-bottom":
		return "left"
	case "right", "right-top", "right-bottom":
		return "right"
	case "bottom", "bottom-left", "bottom-right":
		return "bottom"
	}
	return ""
}

// pane is one box of a dock: the views it holds as tabs, and the one in
// front. A pane with no view is still a box — the gear's split makes one, and
// the menu in it fills it (ADR-28).
type pane struct {
	Views  []int
	Active int
}

// view is the view a pane shows, -1 when it holds none.
func (p pane) view() int {
	if p.Active >= 0 && p.Active < len(p.Views) {
		return p.Views[p.Active]
	}
	return -1
}

// dockKey is what a pane's share of the room is kept under: its place in its
// dock, not the view it shows. A room belongs to the slot, so a tab that comes
// in front, a tab dragged along the strip, or a switch to another view leaves
// the pane as tall as it was (ADR-28).
func dockKey(side string, at int) string {
	return side + ":" + strconv.Itoa(at)
}

// dock is where one dock ("left", "right" or "bottom") keeps its panes: top
// first on a side, left first under the page. It is the only place the three
// are told apart.
func (st *State) dock(side string) *[]pane {
	switch DockSide(side) {
	case "right":
		return &st.DockRight
	case "bottom":
		return &st.DockBottom
	}
	return &st.DockLeft
}

// dockPanes is what one dock shows.
func (st *State) dockPanes(side string) []pane { return *st.dock(side) }

// setDockPanes replaces what one dock shows.
func (st *State) setDockPanes(side string, panes []pane) { *st.dock(side) = panes }

// anyDock is whether a dock holds a pane at all.
func (st *State) anyDock() bool {
	for _, side := range dockSides {
		if len(st.dockPanes(side)) > 0 {
			return true
		}
	}
	return false
}

// paneKeys are the keys the panes of a column take their room under, top
// first: what the layout of a dock reads.
func (st *State) paneKeys(side string) []string {
	panes := st.dockPanes(side)
	keys := make([]string, len(panes))
	for i := range panes {
		keys[i] = dockKey(side, i)
	}
	return keys
}

// findView is where a view shows: its side, its pane and its tab in that
// pane, or an empty side when it shows nowhere.
func (st *State) findView(view int) (string, int, int) {
	for _, side := range dockSides {
		for i, p := range st.dockPanes(side) {
			for j, v := range p.Views {
				if v == view {
					return side, i, j
				}
			}
		}
	}
	return "", -1, -1
}

// dockOfView is the side a view shows on, "" when it shows nowhere.
func (st *State) dockOfView(view int) string {
	side, _, _ := st.findView(view)
	return side
}

// Shown is whether a view shows in a dock.
func (st *State) Shown(view int) bool { return st.dockOfView(view) != "" }

// normalizeDocks reads a State built the old way — PanelOpen with a
// PanelView and a PanelDock — as that one view in the dock of its side, so
// older callers and older settings keep working.
func (st *State) normalizeDocks() {
	if st.anyDock() || !st.PanelOpen {
		return
	}
	st.putPanel(st.PanelDock, st.PanelView)
}

// SyncPanels reads the summary back from the docks, after a start put them in
// place, and reads the weights an older settings file kept by view name.
func (st *State) SyncPanels() {
	st.normalizeDocks()
	st.syncPanel(-1, "")
	st.adoptWeights()
}

// adoptWeights reads a weight saved by view name as the share of the pane the
// view shows in: settings written before panes kept their rooms by place
// (ADR-28) still lay the docks out the way they were dragged.
func (st *State) adoptWeights() {
	for _, side := range dockSides {
		for at, p := range st.dockPanes(side) {
			if len(p.Views) == 0 {
				continue
			}
			key := dockKey(side, at)
			if _, ok := st.DockWeights[key]; ok {
				continue
			}
			old := ViewName(p.Views[0])
			w, ok := st.DockWeights[old]
			if !ok {
				continue
			}
			delete(st.DockWeights, old)
			st.DockWeights[key] = w
		}
	}
}

// DockOf is the side a view sits on, and the left one while it shows
// nowhere: what a view opened from a menu takes.
func (st *State) DockOf(view int) string {
	if side := st.dockOfView(view); side != "" {
		return side
	}
	return "left"
}

// opensView shows a view in the dock it belongs to, at the bottom.
func (st *State) opensView(view int) {
	st.putPanel(st.DockOf(view), view)
	st.rememberChrome()
}

// closesView hides the view, whichever pane it is a tab of.
func (st *State) closesView(view int) {
	st.dropPanel(view)
	st.rememberChrome()
}

// rememberChrome tells the window to keep the docks as they are now, so the
// next start opens the same way.
func (st *State) rememberChrome() {
	st.Act.RememberUI()
}

// Docks is what each side shows, by view name: the panes top first, each as
// the tabs it holds.
func (st *State) Docks() map[string][][]string {
	out := map[string][][]string{}
	for _, side := range dockSides {
		panes := [][]string{}
		for _, p := range st.dockPanes(side) {
			names := []string{}
			for _, v := range p.Views {
				names = append(names, ViewName(v))
			}
			panes = append(panes, names)
		}
		out[side] = panes
	}
	return out
}

// RestoreDocks puts the docks back as the settings spelled them: the panes
// top first on the sides, left first under the page, each as the tabs it
// held.
func (st *State) RestoreDocks(left, right, bottom [][]string) {
	st.DockLeft, st.DockRight, st.DockBottom = dockPanesOf(left), dockPanesOf(right), dockPanesOf(bottom)
}

// dockPanesOf is the panes a saved dock names. A name this build does not
// know reads as the hosts, and a view saved twice keeps its first place: a
// view shows once.
func dockPanesOf(names [][]string) []pane {
	panes := make([]pane, 0, len(names))
	seen := map[int]bool{}
	for _, group := range names {
		p := pane{}
		for _, name := range group {
			v := ParseView(name)
			if seen[v] {
				continue
			}
			seen[v] = true
			p.Views = append(p.Views, v)
		}
		panes = append(panes, p)
	}
	return panes
}

// syncPanel keeps the summary fields in step with the docks: whether anything
// shows, which view the window is about, and the side it is on.
func (st *State) syncPanel(view int, side string) {
	st.PanelOpen = st.anyDock()
	if view < 0 || side == "" {
		// The view the window talks about is the one in front of the last
		// pane, or of the last one left after a close.
		side, view = "", -1
		for _, s := range dockSides {
			panes := st.dockPanes(s)
			for i := len(panes) - 1; i >= 0 && view < 0; i-- {
				if v := panes[i].view(); v >= 0 {
					view, side = v, s
				}
			}
		}
	}
	if view >= 0 {
		st.PanelView, st.PanelDock = view, side
	}
}

// dockShown is whether a dock shows anything: what the title bar's menu ticks.
func (st *State) dockShown(side string) bool { return len(st.dockPanes(side)) > 0 }

// docksPutAway is whether the title bar's button has anything to bring back,
// which it says by looking pressed.
func (st *State) docksPutAway() bool {
	for _, kept := range st.panesPutAway {
		if len(kept) > 0 {
			return true
		}
	}
	return false
}

// dockViewOf is the view a dock holds when the title bar opens it with
// nothing to put back: what that dock is usually for.
func dockViewOf(side string) int {
	switch side {
	case "right":
		return ViewSessions
	case "bottom":
		return ViewTransfers
	}
	return ViewHosts
}
