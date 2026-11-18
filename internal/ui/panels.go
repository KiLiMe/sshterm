// panels.go holds where the views live: the left and the right column of the
// window, each a stack of views, top first.
package ui

import "strings"

// dockSide is one side of the window a column can take: key is the name the
// settings write and the tools report, label what the pickers show. A view's
// button on the rail and its dock go together, so this one record is both.
type dockSide struct{ key, label string }

// dockSides are the two sides of the window, in the order the pickers list
// them.
var dockSides = []dockSide{{key: "left", label: "Left"}, {key: "right", label: "Right"}}

// SideName is whether a name is a side of the window.
func SideName(name string) bool { return name == "left" || name == "right" }

// ParseSide reads a side of the window, "" when the name is none: the four
// corners of older settings land on the side they hang from.
func ParseSide(name string) string {
	if strings.HasPrefix(name, "left") {
		return "left"
	}
	if strings.HasPrefix(name, "right") {
		return "right"
	}
	return ""
}

// The width of a dock, and what the pointer may drag it to: the numbers
// NyaTerm uses, so that a window of the same size holds about as much.
const (
	dockHandle = 5

	dockLeftWidth  = 240
	dockRightWidth = 320
	dockLeftMin    = 160
	dockLeftMax    = 720
	dockRightMin   = 200
	dockRightMax   = 720
)

// dockDefault is the width a side starts at, and goes back to when the
// handle is double clicked.
func dockDefault(side string) float32 {
	if side == "right" {
		return dockRightWidth
	}
	return dockLeftWidth
}

// dockLimits are the narrowest and the widest a side may be.
func dockLimits(side string) (float32, float32) {
	if side == "right" {
		return dockRightMin, dockRightMax
	}
	return dockLeftMin, dockLeftMax
}

// dockWidth is how wide a side is now.
func (st *State) dockWidth(side string) float32 {
	w := st.DockLWidth
	if side == "right" {
		w = st.DockRWidth
	}
	return ClampDockWidth(side, w)
}

// ClampDockWidth keeps a width within what a side may take.
func ClampDockWidth(side string, w float32) float32 {
	lo, hi := dockLimits(side)
	if w <= 0 {
		return dockDefault(side)
	}
	return min(max(w, lo), hi)
}

// DefaultDockWidth is the width a side starts at, for the tools that put one
// back.
func DefaultDockWidth(side string) float32 { return dockDefault(side) }

// dockOf is the side a view's button and its panel sit on.
func (st *State) dockOf(view int) string { return DockName(st.railSideOf(view)) }

// dockList is what one side shows, top first.
func (st *State) dockList(side string) []int {
	if side == "right" {
		return st.DockRight
	}
	return st.DockLeft
}

// setDock replaces what one side shows.
func (st *State) setDock(side string, views []int) {
	if side == "right" {
		st.DockRight = views
		return
	}
	st.DockLeft = views
}

// indexIn is where a view sits in a stack, -1 when it is not in it.
func indexIn(views []int, view int) int {
	for i, v := range views {
		if v == view {
			return i
		}
	}
	return -1
}

// dockOfView is the side a view is stacked on, "" when it shows nowhere.
func (st *State) dockOfView(view int) string {
	for _, side := range dockSides {
		if indexIn(st.dockList(side.key), view) >= 0 {
			return side.key
		}
	}
	return ""
}

// normalizeDocks reads a State built the old way — PanelOpen with a
// PanelView and a PanelDock — as that one view in the dock of its side, so
// older callers and older settings keep working.
func (st *State) normalizeDocks() {
	if len(st.DockLeft) > 0 || len(st.DockRight) > 0 || !st.PanelOpen {
		return
	}
	st.putPanel(DockName(st.PanelDock), st.PanelView)
}

// putPanel stacks a view at the bottom of a side. A view shows once: it
// leaves the other side first.
func (st *State) putPanel(side string, view int) {
	st.takePanel(view)
	st.setDock(side, append(st.dockList(side), view))
	st.syncPanel(view, side)
}

// takePanel lifts a view out of whichever stack holds it.
func (st *State) takePanel(view int) bool {
	found := false
	for _, side := range dockSides {
		views := st.dockList(side.key)
		if i := indexIn(views, view); i >= 0 {
			st.setDock(side.key, deleteAt(views, i))
			found = true
		}
	}
	return found
}

// dropPanel lifts one view out of its stack, and reads the summary back:
// a stack that just ran empty leaves no panel open.
func (st *State) dropPanel(view int) {
	st.takePanel(view)
	st.syncPanel(-1, "")
}

// Shown is whether a view is stacked on a side.
func (st *State) Shown(view int) bool { return st.dockOfView(view) != "" }

// SyncPanels reads the summary back from the stacks, after a start put them
// in place.
func (st *State) SyncPanels() { st.normalizeDocks(); st.syncPanel(-1, "") }

// ShowPanel stacks a view on a side.
func (st *State) ShowPanel(side string, view int) { st.putPanel(DockName(side), view) }

// CloseView takes a view out of its stack, whichever side holds it.
func (st *State) CloseView(view int) { st.dropPanel(view) }

// Docks is what each side shows, by view name, for the tools.
func (st *State) Docks() map[string][]string {
	out := map[string][]string{}
	for _, side := range dockSides {
		names := []string{}
		for _, v := range st.dockList(side.key) {
			names = append(names, ViewName(v))
		}
		out[side.key] = names
	}
	return out
}

// syncPanel keeps the summary fields in step with the stacks: whether
// anything shows, which view the panel is about, and the side it is on.
func (st *State) syncPanel(view int, side string) {
	st.PanelOpen = len(st.DockLeft) > 0 || len(st.DockRight) > 0
	if view < 0 || side == "" {
		// The view the window talks about is the last one stacked, or the
		// last one left in a stack after a close.
		side, view = "", -1
		for _, d := range dockSides {
			views := st.dockList(d.key)
			if len(views) > 0 {
				side, view = d.key, views[len(views)-1]
			}
		}
	}
	if view >= 0 {
		st.PanelView, st.PanelDock = view, side
	}
}
