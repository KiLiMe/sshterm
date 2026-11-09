package ui

// DockName is the place a saved name means: the whole height on the left,
// beside the rail, for an empty or unknown one, since the rail is on the
// left and the panel it opens belongs beside it.
func DockName(name string) string {
	// The old halves and the whole sides fold onto a dock too: the window
	// keeps its panels in the top and the bottom half of each side.
	switch name {
	case "left", "left-top":
		return "left-top"
	case "left-bottom":
		return "left-bottom"
	case "right-top":
		return "right-top"
	case "right", "right-bottom":
		return "right-bottom"
	}
	return "left-top"
}

// viewNames are the names the settings keep of the panel's views, by the
// order of the View constants.
var viewNames = []string{"hosts", "sessions", "files", "snippets", "triggers", "history"}

// ViewName is the name a panel view is saved as; unknown ones are the hosts.
func ViewName(view int) string {
	if view < 0 || view >= len(viewNames) {
		return viewNames[0]
	}
	return viewNames[view]
}

// ParseView reads a saved view name: unknown ones are the hosts, which is
// what the panel shows when nothing was saved.
func ParseView(name string) int {
	for i, n := range viewNames {
		if n == name {
			return i
		}
	}
	return ViewHosts
}

// railNames are the names the settings keep of the rail buttons that open
// no view; the views are saved with the view itself.
var railNames = map[int]string{
	railNewConnection: "new-connection",
	railLocalShell:    "local-shell",
	railSettings:      "settings",
}

// RailSlotName is the name a rail slot is saved as: empty for a view's slot.
func RailSlotName(slot int) string {
	return railNames[slot]
}

// RailSlotFromName reads a saved rail slot name: -1 when it names nothing.
func RailSlotFromName(name string) int {
	for slot, n := range railNames {
		if n == name {
			return slot
		}
	}
	return -1
}

// GroupChoices is every group these hosts are in, by full path and in tree
// order, which is what a "move to" submenu lists.
