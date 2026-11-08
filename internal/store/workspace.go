package store

import (
	"sshterm/internal/layout"
)

// Workspace is the shape of the window as the next run opens it: which
// panes lie how, which panel entries each of them showed, and which pane
// had the keyboard. The terminal and the connection are made again on
// restore, so nothing of a session is saved here.
type Workspace struct {
	Layout *layout.Node        `json:"layout,omitempty"`
	Tabs   map[string][]string `json:"tabs,omitempty"`
	Focus  string              `json:"focus,omitempty"`
	// Dock is where the panel sat: one of the places the move-to menu
	// offers, empty for the whole right side.
	Dock string `json:"dock,omitempty"`
	// Panel is whether the panel showed at all. It is a pointer so that a
	// file from before the panel could be hidden reads as a panel that
	// shows, which is what those windows did.
	Panel *bool `json:"panel,omitempty"`
}

// WorkspacePath is where the workspace is saved.
func WorkspacePath() (string, error) {
	return dataPath("workspace.json")
}

// LoadWorkspace reads the saved workspace. A window that never saved one,
// or a file that does not read back as one, gives the zero Workspace, which
// the caller takes for "nothing to restore".
func LoadWorkspace() (Workspace, error) {
	var w Workspace
	path, err := WorkspacePath()
	if err != nil {
		return w, err
	}
	if err := readJSON(path, &w); err != nil {
		return Workspace{}, nil
	}
	w.Layout = w.Layout.Normalize()
	if w.Layout == nil {
		return Workspace{}, nil
	}
	return w, nil
}

// SaveWorkspace writes the workspace back, readable by this account only.
func SaveWorkspace(w Workspace) error {
	path, err := WorkspacePath()
	if err != nil {
		return err
	}
	return writeJSON(path, w)
}
