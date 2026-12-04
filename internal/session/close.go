package session

// close.go: closing a session, and closing the tab it was in.
// ClosePane, CloseTab, CloseKey, CloseID and CloseCurrent each name one of the
// things a user can close, and closeIn is the one place the tab itself goes when
// the last session in it is gone.
// The split prunes the slots (split.go) and the snapshot is written again
// (snapshot.go), but this file decides what "closed" means.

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
