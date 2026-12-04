package session

// split.go: splitting the tab's slots.
// Split and SplitOf make a new slot beside or below one, Unsplit gives it back,
// PrunePanes drops the slots that hold nothing and ensureLayout keeps the tree in
// step with the sessions.
// It edits the layout tree of internal/layout, which is what the window draws;
// close.go closes sessions, this file only decides where the rest go.

import (
	"sshterm/internal/layout"
)

// Split shares the focused pane in two, the new one empty and in front, and
// reports whether it could: a window with no tab in front has nothing to
// split, and MaxPanes is the limit.
func (s *Set) Split(sideBySide bool) bool {
	cur := s.Focused()
	if cur == nil || cur.At() == nil || len(s.Panes) >= MaxPanes {
		return false
	}
	dir := layout.Col
	if sideBySide {
		dir = layout.Row
	}
	s.ensureLayout()
	// The pane is named in the tree before it joins the set, so a tree that
	// refuses the split leaves no stray pane behind.
	id := s.nextID()
	if !s.Layout.SplitLeaf(cur.ID, id, dir, false) {
		return false
	}
	s.Panes = append(s.Panes, &Pane{ID: id, fresh: true})
	s.Focus = len(s.Panes) - 1
	return true
}

// SplitOf splits the pane with this id, so a click in a pane that is not
// the one the keyboard is in splits what was clicked.
func (s *Set) SplitOf(id string, sideBySide bool) bool {
	at := s.PaneIndex(id)
	if at < 0 {
		return false
	}
	s.Focus = at
	return s.Split(sideBySide)
}

// Unsplit closes the focused pane, giving its tabs to the pane that takes
// its place.
func (s *Set) Unsplit() { s.ClosePane(s.Focus) }

// PrunePanes closes the panes that have no tab, while one pane is left: a
// split whose last session was closed has nothing to show, and the window
// gives the room back to the panes that have something. A pane that was
// split open a moment ago stays, since nothing closes a tab to get there.
// It reports how many panes went.
func (s *Set) PrunePanes() int {
	n := 0
	for i := len(s.Panes) - 1; i >= 0 && len(s.Panes) > 1; i-- {
		p := s.Panes[i]
		if len(p.Tabs) > 0 || p.fresh {
			continue
		}
		s.ensureLayout()
		s.Layout.Remove(p.ID)
		s.Panes = append(s.Panes[:i], s.Panes[i+1:]...)
		if s.Focus > i {
			s.Focus--
		}
		n++
	}
	if s.Focus >= len(s.Panes) {
		s.Focus = len(s.Panes) - 1
	}
	if s.Focus < 0 {
		s.Focus = 0
	}
	return n
}

// ensureLayout keeps the tree in step with the panes: a window that has
// never split gets a leaf, and a pane the tree does not name is added beside
// the first one that it does. Saved trees are read through it too, so a
// stale one cannot hide a pane.
func (s *Set) ensureLayout() {
	if len(s.Panes) == 0 {
		s.Panes = append(s.Panes, &Pane{ID: "p1"})
	}
	if s.Layout == nil {
		s.Layout = layout.Of(s.Panes[0].ID)
	}
	for _, p := range s.Panes {
		if s.Layout.Find(p.ID) != nil {
			continue
		}
		if first := s.Layout.Leaves(); len(first) > 0 {
			s.Layout.SplitLeaf(first[0], p.ID, layout.Row, false)
		}
	}
	s.Layout.Normalize()
}
