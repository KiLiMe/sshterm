package ui

// panes are the views each in a pane of its own, which is how the docks of
// these tests start: one panel per box, no tabs.
func panes(views ...int) []pane {
	out := make([]pane, len(views))
	for i, v := range views {
		out[i] = pane{Views: []int{v}}
	}
	return out
}

// dockKeys are the keys those panes take their share of the room under.
func dockKeys(views ...int) []string {
	out := make([]string, len(views))
	for i, v := range views {
		out[i] = ViewName(v)
	}
	return out
}
