// Package session is the sessions of one window: which session sits in which
// slot of which tab, the tree of slots a split makes, and what is kept of them
// when the window closes.
//
// Go links a package whole, so there is no "load this file only when it is
// needed" to be had: the file is a boundary for reading, not for loading. The
// boundaries are set.go (the set and the questions asked of it), split.go (the
// slots), close.go (closing) and snapshot.go (what is written down).
package session

import (
	"strconv"

	"sshterm/internal/layout"
)

// Set is the window: its panes, arranged by Layout, and the one the
// keyboard goes to. There is always at least one pane, empty or not.
type Set struct {
	Panes []*Pane
	Focus int
	// Layout is how the panes lie in the window. Its leaves name them, so
	// it can be saved and read back without them.
	Layout *layout.Node
}

// New is a window with one empty pane.
func New() *Set {
	s := &Set{}
	p := &Pane{ID: "p1"}
	s.Panes = []*Pane{p}
	s.Layout = layout.Of(p.ID)
	return s
}

// At is the pane at i, or nil.
func (s *Set) At(i int) *Pane {
	if i < 0 || i >= len(s.Panes) {
		return nil
	}
	return s.Panes[i]
}

// PaneByID is the pane with this id, or nil.
func (s *Set) PaneByID(id string) *Pane {
	for _, p := range s.Panes {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// PaneIndex is where pane i of the layout sits among the set's panes, or -1.
func (s *Set) PaneIndex(id string) int {
	for i, p := range s.Panes {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// Focused is the pane the keyboard goes to, or nil.
func (s *Set) Focused() *Pane { return s.At(s.Focus) }

// Active is the session in front of the focused pane, or nil.
func (s *Set) Active() *Session {
	return s.Focused().At()
}

// All is every open tab, pane by pane in layout order.
func (s *Set) All() []*Session {
	var out []*Session
	for _, id := range s.order() {
		p := s.PaneByID(id)
		if p == nil {
			continue
		}
		out = append(out, p.Tabs...)
	}
	return out
}

// order is the panes left to right and top to bottom as the layout has
// them, so a strip, a menu and a saved workspace all agree on the order.
func (s *Set) order() []string {
	if s.Layout == nil {
		return nil
	}
	return s.Layout.Leaves()
}

// nextID is the first pane id not in use.
func (s *Set) nextID() string {
	for i := 1; ; i++ {
		id := "p" + strconv.Itoa(i)
		if s.PaneByID(id) == nil {
			return id
		}
	}
}

// FindProfile is where the first tab opened from this panel entry sits: its
// pane and its tab, or -1, -1 when the entry is not open.
func (s *Set) FindProfile(profile string) (pi, ti int) {
	sess, p := s.Locate(profile)
	if sess == nil {
		return -1, -1
	}
	return s.PaneIndex(p.ID), indexOf(p, sess)
}

// CloseFirst closes the first tab opened from this panel entry, keeping the
// rest of the entry's tabs open.
func (s *Set) CloseFirst(profile string) bool {
	sess, p := s.Locate(profile)
	if sess == nil {
		return false
	}
	return s.closeIn(p, sess)
}

// Has reports whether the tab from this panel entry is open anywhere.
func (s *Set) Has(profile string) bool {
	return s.Opened(profile) != nil
}

// Opened is the first tab opened from this panel entry, or nil.
func (s *Set) Opened(profile string) *Session {
	sess, _ := s.Locate(profile)
	return sess
}

// Count is how many tabs opened from this panel entry are open.
func (s *Set) Count(profile string) int {
	n := 0
	for _, sess := range s.All() {
		if sess.ID() == profile {
			n++
		}
	}
	return n
}

// Find is where the tab with this key sits: its pane and its tab, or -1,
// -1 when it is not open.
func (s *Set) Find(key string) (pi, ti int) {
	sess, p := s.locateKey(key)
	if sess == nil {
		return -1, -1
	}
	return s.PaneIndex(p.ID), indexOf(p, sess)
}

// Locate is the first tab opened from this panel entry, with the pane it is
// in, so the caller can bring both forward.
func (s *Set) Locate(profile string) (*Session, *Pane) {
	return s.locate(func(sess *Session) bool { return sess.ID() == profile })
}

// Show brings the tab from this panel entry in front, whichever pane it is
// in. It reports whether it was open.
func (s *Set) Show(profile string) bool { return s.show(s.Locate(profile)) }

// ShowKey is Show for the tab with this key.
func (s *Set) ShowKey(key string) bool { return s.show(s.locateKey(key)) }

// locate is the first tab the match picks, pane by pane in layout order,
// with the pane it is in.
func (s *Set) locate(match func(*Session) bool) (*Session, *Pane) {
	for _, id := range s.order() {
		p := s.PaneByID(id)
		if p == nil {
			continue
		}
		for _, sess := range p.Tabs {
			if match(sess) {
				return sess, p
			}
		}
	}
	return nil, nil
}

// locateKey is locate for the tab with this key.
func (s *Set) locateKey(key string) (*Session, *Pane) {
	return s.locate(func(sess *Session) bool { return sess.Key() == key })
}

// show brings a located tab in front, in its pane, and reports whether it
// was open.
func (s *Set) show(sess *Session, p *Pane) bool {
	if sess == nil {
		return false
	}
	s.Focus = s.PaneIndex(p.ID)
	return p.Show(indexOf(p, sess))
}

// indexOf is where sess sits among the pane's tabs, or -1.
func indexOf(p *Pane, sess *Session) int {
	for i, v := range p.Tabs {
		if v == sess {
			return i
		}
	}
	return -1
}

// Add opens a session in the focused pane.
func (s *Set) Add(sess *Session) { s.AddTo("", sess) }

// AddTo opens a session in the pane with this id, or in the focused one when
// the id is unknown or empty, which is how a restored workspace puts tabs
// back where they were.
func (s *Set) AddTo(id string, sess *Session) {
	p := s.PaneByID(id)
	if p == nil {
		p = s.Focused()
	}
	if p == nil {
		p = s.newPane()
	}
	if sess.key == "" {
		sess.key = s.freeKey(sess.ID())
	}
	p.Add(sess)
	p.fresh = false
	s.Focus = s.PaneIndex(p.ID)
}

// newPane appends an empty pane, outside the layout: the caller names it
// there, so the tree and the set never disagree.
func (s *Set) newPane() *Pane {
	p := &Pane{ID: s.nextID()}
	s.Panes = append(s.Panes, p)
	return p
}

// freeKey is the key a new tab gets: its entry's id, or that id with "#2",
// "#3" … when the entry is already open.
func (s *Set) freeKey(base string) string {
	taken := map[string]bool{}
	for _, sess := range s.All() {
		taken[sess.Key()] = true
	}
	if !taken[base] {
		return base
	}
	for i := 2; ; i++ {
		key := base + "#" + strconv.Itoa(i)
		if !taken[key] {
			return key
		}
	}
}
