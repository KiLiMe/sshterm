package ui

import "strings"

// DockSide is the dock ("left", "right" or "bottom") a side name sits on.
func DockSide(name string) string {
	if strings.HasPrefix(name, "right") {
		return "right"
	}
	if strings.HasPrefix(name, "bottom") {
		return "bottom"
	}
	return "left"
}

// viewNames are the names the settings keep of the panel's views, by the
// order of the View constants.
var viewNames = []string{"hosts", "sessions", "files", "snippets", "triggers", "history", "transfers"}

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

// GroupChoices is every group these hosts are in, by full path and in tree
// order, which is what a "move to" submenu lists.
