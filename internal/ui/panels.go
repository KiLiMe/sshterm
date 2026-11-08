// panels.go holds where the panel is: one per edge of the window, so the
// left and the right can both show something at the same time.
package ui

// edgeNames are the four places a panel can sit, in menu order: each side of
// the window, in its top half or its bottom one.
var edgeNames = []string{"left-top", "left-bottom", "right-top", "right-bottom"}

// sideOfDock is the side of the window a dock is on.
func sideOfDock(dock string) string {
	if len(dock) >= 4 && dock[:4] == "left" {
		return "left"
	}
	return "right"
}

// panelMap is what each edge shows. A State built the old way — PanelOpen
// with a PanelView and a PanelDock — is read as one panel on that dock, so
// older callers keep working.
func (st *State) panelMap() map[string]int {
	if st.Panels == nil {
		st.Panels = map[string]int{}
		if st.PanelOpen {
			edge := st.PanelDock
			if edge == "" {
				edge = "left-top"
			}
			st.Panels[edge] = st.PanelView
		}
	}
	return st.Panels
}

// EdgeName is whether a name is one of the four docks.
func EdgeName(name string) bool {
	for _, e := range edgeNames {
		if e == name {
			return true
		}
	}
	return false
}

// panelOn is what an edge shows, and whether it shows anything.
func (st *State) panelOn(edge string) (int, bool) {
	v, ok := st.panelMap()[edge]
	return v, ok
}

// putPanel shows a view on an edge. A view shows once: it leaves whatever
// edge it was on.
func (st *State) putPanel(edge string, view int) {
	m := st.panelMap()
	for e, v := range m {
		if v == view && e != edge {
			delete(m, e)
		}
	}
	m[edge] = view
	st.syncPanel(edge, view)
}

// dropPanel closes whatever an edge shows.
func (st *State) dropPanel(edge string) {
	delete(st.panelMap(), edge)
	st.syncPanel("", -1)
}

// togglePanel is what a rail button does: show on its own edge, or hide what
// is already showing there.
func (st *State) togglePanel(view int) {
	edge := st.railSideOf(view)
	if v, ok := st.panelOn(edge); ok && v == view {
		st.dropPanel(edge)
		return
	}
	st.putPanel(edge, view)
}

// Shown is whether a view is on show on any edge.
func (st *State) Shown(view int) bool {
	for _, v := range st.panelMap() {
		if v == view {
			return true
		}
	}
	return false
}

// SyncPanels reads the summary back from the edges, after a start put them
// in place.
func (st *State) SyncPanels() { st.syncPanel("", -1) }

// ShowPanel is putPanel for the rest of the window.
func (st *State) ShowPanel(edge string, view int) { st.putPanel(edge, view) }

// CloseView hides a view from whichever edge shows it.
func (st *State) CloseView(view int) {
	for _, edge := range edgeNames {
		if v, ok := st.panelOn(edge); ok && v == view {
			st.dropPanel(edge)
		}
	}
}

// Edges is what each edge shows, by name, for the tools.
func (st *State) Edges() map[string]string {
	out := map[string]string{}
	for _, edge := range edgeNames {
		if v, ok := st.panelOn(edge); ok {
			out[edge] = ViewName(v)
		}
	}
	return out
}

// syncPanel keeps the summary fields in step with the edges.
func (st *State) syncPanel(edge string, view int) {
	m := st.panelMap()
	if view < 0 || m[edge] != view {
		edge, view = "", -1
		for _, e := range edgeNames {
			if v, ok := m[e]; ok {
				edge, view = e, v
				break
			}
		}
	}
	st.PanelOpen = len(m) > 0
	if view >= 0 {
		st.PanelView, st.PanelDock = view, edge
	}
}
