package session

// snapshot.go: the tabs and their slots as they are kept on disk.
// Snapshot is one tab as it is written, Snapshot() reads the set into those, and
// Restore puts a set back from a window that was saved.
// Called when the window quits and at every change it keeps; what is inside a
// session is the store's, so this file only records where each one sat.

import (
	"sshterm/internal/layout"
)

// Snapshot is a window's shape as a saved workspace holds it: the tree of
// panes, and which panel entries each pane's tabs were opened from. The
// terminal and the connection are made again on restore.
type Snapshot struct {
	Layout *layout.Node        `json:"layout,omitempty"`
	Tabs   map[string][]string `json:"tabs,omitempty"`
}

// Snapshot is the window's shape, for a workspace saved to disk.
func (s *Set) Snapshot() Snapshot {
	tabs := make(map[string][]string, len(s.Panes))
	for _, p := range s.Panes {
		ids := make([]string, 0, len(p.Tabs))
		for _, sess := range p.Tabs {
			ids = append(ids, sess.ID())
		}
		tabs[p.ID] = ids
	}
	return Snapshot{Layout: s.Layout.Clone(), Tabs: tabs}
}

// Restore is a window of empty panes in the shape of a saved snapshot. The
// caller opens the tabs each pane held; AddTo puts them back.
func Restore(snap Snapshot) *Set {
	s := &Set{}
	if root := snap.Layout.Normalize(); root != nil {
		s.Layout = root
		for _, id := range root.Leaves() {
			s.Panes = append(s.Panes, &Pane{ID: id})
		}
	}
	if len(s.Panes) == 0 {
		return New()
	}
	return s
}
