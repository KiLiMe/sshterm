package ui

// dockcmds.go: the commands that move views around the docks.
// putPanel, addTab, switchPanel, moveTab, splitPane, closePane, dropPanel and the
// rest change where a view lives — which pane of which dock, and in front of which
// tab. ShowPanel, CloseView and toggleDock are what the View menu, the palette and
// a view's own gear call.
// It changes panels.go's model, so it is read beside that file; nothing here
// measures a dock (dockwidth.go) or draws one (dockview.go).

import (
	"slices"
)

// putPanel shows a view on a side: as one more tab of the side's last pane,
// or as a pane of its own when the side holds none. A view shows once, so it
// leaves wherever it showed before.
func (st *State) putPanel(side string, view int) {
	col := DockSide(side)
	st.takePanel(view)
	panes := slices.Clone(st.dockPanes(col))
	if len(panes) == 0 {
		panes = []pane{{Views: []int{view}}}
	} else {
		last := &panes[len(panes)-1]
		last.Views = append(slices.Clone(last.Views), view)
		last.Active = len(last.Views) - 1
	}
	st.setDockPanes(col, panes)
	st.syncPanel(view, col)
}

// putInPanel shows a view in the pane at at, taking it from wherever it
// showed before: what the menu of an empty pane does.
func (st *State) putInPanel(side string, at, view int) {
	st.takePanel(view)
	st.addTab(side, at, view)
	st.openedExtra(view)
	st.rememberChrome()
}

// addTab puts a view in a pane, as its last tab and the one in front.
func (st *State) addTab(side string, at, view int) {
	panes := slices.Clone(st.dockPanes(side))
	if at < 0 || at >= len(panes) {
		return
	}
	p := &panes[at]
	p.Views = append(slices.Clone(p.Views), view)
	p.Active = len(p.Views) - 1
	st.setDockPanes(side, panes)
	st.syncPanel(view, side)
}

// takePanel lifts a view out of its pane, the pane going with it when that
// was its last tab. The room the pane had follows the pane's new first tab.
func (st *State) takePanel(view int) bool {
	side, at, tab := st.findView(view)
	if side == "" {
		return false
	}
	panes := slices.Clone(st.dockPanes(side))
	p := &panes[at]
	p.Views = slices.Delete(slices.Clone(p.Views), tab, tab+1)
	switch {
	case p.Active > tab:
		p.Active--
	case p.Active >= len(p.Views):
		p.Active = len(p.Views) - 1
	}
	if len(p.Views) == 0 {
		panes = slices.Delete(panes, at, at+1)
	}
	st.setDockPanes(side, panes)
	return true
}

// switchPanel turns the tab in front of a pane into another view: the pane
// keeps its place and its room. A view shows once, so one that shows
// elsewhere takes this tab's place in exchange.
func (st *State) switchPanel(from, to int) {
	if from == to || !st.Shown(from) {
		return
	}
	side, at, _ := st.findView(from)
	panes := slices.Clone(st.dockPanes(side))
	p := &panes[at]
	if len(p.Views) == 0 {
		return
	}
	if otherSide, otherAt, otherTab := st.findView(to); otherSide != "" {
		if otherSide == side && otherAt == at {
			// The view is another tab of this same pane: the two trade
			// places rather than one of them showing twice.
			p.Views = slices.Clone(p.Views)
			p.Views[p.Active], p.Views[otherTab] = to, from
			st.setDockPanes(side, panes)
			st.syncPanel(to, side)
			st.openedExtra(to)
			st.rememberChrome()
			return
		}
		others := slices.Clone(st.dockPanes(otherSide))
		op := &others[otherAt]
		op.Views = slices.Clone(op.Views)
		op.Views[otherTab] = from
		st.setDockPanes(otherSide, others)
	}
	p.Views = slices.Clone(p.Views)
	p.Views[p.Active] = to
	st.setDockPanes(side, panes)
	st.syncPanel(to, side)
	st.openedExtra(to)
	st.rememberChrome()
}

// moveTab puts the tab at from where to is, in the same pane: what dragging a
// tab along its strip does. The tab in front follows it, and the room stays
// with the pane.
func (st *State) moveTab(side string, at, from, to int) {
	panes := slices.Clone(st.dockPanes(side))
	if at < 0 || at >= len(panes) {
		return
	}
	p := &panes[at]
	if from == to || from < 0 || to < 0 || from >= len(p.Views) || to >= len(p.Views) {
		return
	}
	views := slices.Clone(p.Views)
	moved := views[from]
	views = slices.Delete(views, from, from+1)
	views = slices.Insert(views, to, moved)
	p.Views = views
	switch {
	case p.Active == from:
		p.Active = to
	case from < p.Active && to >= p.Active:
		p.Active--
	case from > p.Active && to <= p.Active:
		p.Active++
	}
	st.setDockPanes(side, panes)
	st.rememberChrome()
}

// showFront brings the tab at tab of a pane in front.
func (st *State) showFront(side string, at, tab int) {
	panes := slices.Clone(st.dockPanes(side))
	if at < 0 || at >= len(panes) || tab < 0 || tab >= len(panes[at].Views) {
		return
	}
	panes[at].Active = tab
	st.setDockPanes(side, panes)
	st.syncPanel(panes[at].Views[tab], side)
	st.rememberChrome()
}

// splitPane makes an empty pane under the one at at, in the same column: what
// the gear's split leaves for the menu to fill.
func (st *State) splitPane(side string, at int) {
	panes := slices.Clone(st.dockPanes(side))
	if at < 0 || at >= len(panes) {
		return
	}
	panes = slices.Insert(panes, at+1, pane{})
	st.setDockPanes(side, panes)
	st.syncPanel(-1, "")
	st.rememberChrome()
}

// movePane moves a whole pane — its tabs, the one in front and its room — to
// the bottom of the other column.
func (st *State) movePane(side string, at int, to string) {
	if DockSide(to) == DockSide(side) {
		return
	}
	panes := slices.Clone(st.dockPanes(side))
	if at < 0 || at >= len(panes) {
		return
	}
	moving := panes[at]
	st.setDockPanes(side, slices.Delete(panes, at, at+1))
	st.setDockPanes(DockSide(to), append(slices.Clone(st.dockPanes(DockSide(to))), moving))
	st.syncPanel(moving.view(), DockSide(to))
	st.rememberChrome()
}

// closePane takes a pane out of its dock, its tabs with it: the views it
// showed show nowhere after.
func (st *State) closePane(side string, at int) {
	panes := slices.Clone(st.dockPanes(side))
	if at < 0 || at >= len(panes) {
		return
	}
	st.setDockPanes(side, slices.Delete(panes, at, at+1))
	st.syncPanel(-1, "")
	st.rememberChrome()
}

// dropPanel lifts one view out of its pane, and reads the summary back: a
// dock that just ran empty leaves no panel open.
func (st *State) dropPanel(view int) {
	st.takePanel(view)
	st.syncPanel(-1, "")
}

// ShowPanel shows a view on a side.
func (st *State) ShowPanel(side string, view int) { st.putPanel(side, view) }

// CloseView takes a view out of its pane, whichever side holds it.
func (st *State) CloseView(view int) { st.dropPanel(view) }

// toggleDock puts a dock away, and brings it back as it was. A dock that comes
// back holds the panes it held in this run of the program; one that was never
// up takes the view it usually holds, so that ticking it shows something
// (ADR-35).
func (st *State) toggleDock(side string) {
	side = DockSide(side)
	if panes := st.dockPanes(side); len(panes) > 0 {
		if st.panesPutAway == nil {
			st.panesPutAway = map[string][]pane{}
		}
		st.panesPutAway[side] = slices.Clone(panes)
		st.setDockPanes(side, nil)
		st.syncPanel(-1, "")
		st.rememberChrome()
		return
	}
	if kept := st.panesPutAway[side]; len(kept) > 0 {
		delete(st.panesPutAway, side)
		st.setDockPanes(side, kept)
		st.syncPanel(-1, "")
		st.rememberChrome()
		return
	}
	st.putPanel(side, dockViewOf(side))
	st.rememberChrome()
}
