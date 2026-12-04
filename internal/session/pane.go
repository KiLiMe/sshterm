package session

// MaxPanes is how many panes one window may show at once: enough for a row
// of servers, few enough that each still has room to be read.
const MaxPanes = 4

// Pane is one tab group: where it sits in the layout, the tabs it shows and
// the one in front.
type Pane struct {
	// ID is the pane's name in the layout tree, "p1", "p2", …, so a saved
	// arrangement finds it again.
	ID      string
	Tabs    []*Session
	Current int
	// fresh is set by Split and cleared by the first tab: a pane that was
	// split open on purpose is empty and expects to stay, while one whose
	// last tab was closed has nothing left to be.
	fresh bool
}

// At is the session in front of the pane, or nil.
func (p *Pane) At() *Session {
	if p == nil || p.Current < 0 || p.Current >= len(p.Tabs) {
		return nil
	}
	return p.Tabs[p.Current]
}

// Add puts a session at the end of the pane and in front.
func (p *Pane) Add(s *Session) {
	p.Tabs = append(p.Tabs, s)
	p.Current = len(p.Tabs) - 1
}

// Show brings the tab at i in front. It reports whether there was one.
func (p *Pane) Show(i int) bool {
	if i < 0 || i >= len(p.Tabs) {
		return false
	}
	p.Current = i
	return true
}
