package session

import (
	"strconv"

	"sshterm/internal/layout"
)

// Snapshot is a window's shape as a saved workspace holds it: the tree of
// panes, and which panel entries each pane's tabs were opened from. The
// terminal and the connection are made again on restore.
type Snapshot struct {
	Layout *layout.Node        `json:"layout,omitempty"`
	Tabs   map[string][]string `json:"tabs,omitempty"`
}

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

// ClosePane closes the pane at i: its tabs move to the pane that takes its
// place in the layout, and that pane takes the keyboard. The last pane is
// never closed, so a window always has one.
func (s *Set) ClosePane(i int) {
	p := s.At(i)
	if p == nil || len(s.Panes) < 2 {
		return
	}
	s.ensureLayout()
	to := s.At(0)
	if to == p {
		to = s.At(1)
	}
	s.Layout.Remove(p.ID)
	for _, sess := range p.Tabs {
		to.Add(sess)
	}
	// The tab in front of the closed pane is the one the keyboard lands on,
	// which is what a window closed from it expects to see.
	if n := len(to.Tabs); n > 0 {
		to.Current = n - 1
	}
	s.Panes = append(s.Panes[:i], s.Panes[i+1:]...)
	at := s.PaneIndex(to.ID)
	// The pane that took the closed one's place takes the keyboard, except
	// when the keyboard was in a pane right of it, which keeps it while its
	// index moves down.
	if s.Focus > i {
		s.Focus--
	} else {
		s.Focus = at
	}
	if s.Focus < 0 || s.Focus >= len(s.Panes) {
		s.Focus = 0
	}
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

// CloseTab closes the tab at i of the pane at pane. The pane stays, empty,
// when its last tab goes.
func (s *Set) CloseTab(pane, i int) {
	p := s.At(pane)
	if p == nil || i < 0 || i >= len(p.Tabs) {
		return
	}
	sess := p.Tabs[i]
	p.Tabs = append(p.Tabs[:i], p.Tabs[i+1:]...)
	switch {
	case len(p.Tabs) == 0:
		p.Current = 0
	case p.Current > i:
		p.Current--
	case p.Current == i && p.Current >= len(p.Tabs):
		p.Current = len(p.Tabs) - 1
	}
	sess.Close()
}

// CloseKey closes the tab with this key, wherever it is, and reports whether
// it was open.
func (s *Set) CloseKey(key string) bool {
	sess, p := s.locateKey(key)
	if sess == nil {
		return false
	}
	return s.closeIn(p, sess)
}

// CloseID closes every tab opened from this panel entry, and reports whether
// any was open.
func (s *Set) CloseID(profile string) bool {
	closed := false
	for {
		sess, p := s.Locate(profile)
		if sess == nil {
			return closed
		}
		s.closeIn(p, sess)
		closed = true
	}
}

func (s *Set) closeIn(p *Pane, sess *Session) bool {
	i := indexOf(p, sess)
	if i < 0 {
		return false
	}
	s.CloseTab(s.PaneIndex(p.ID), i)
	return true
}

// CloseCurrent closes the tab in front of the focused pane.
func (s *Set) CloseCurrent() { s.CloseTab(s.Focus, s.Focused().Current) }

// CloseAll closes every tab of every pane, keeping the window's shape.
func (s *Set) CloseAll() {
	for _, p := range s.Panes {
		for _, sess := range p.Tabs {
			sess.Close()
		}
		p.Tabs, p.Current = nil, 0
	}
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
