// panes.go is the tabs of the window: one pane of them, or two when the
// window is split, and what the panel's rows do to them.
package main

import (
	"sort"
	"strings"
)

// pane is one tab group: the tabs it shows and the one in front. A window
// has one, or two when it is split.
type pane struct {
	sessions []*session
	current  int
}

// at is the session in front of the pane, or nil.
func (p *pane) at() *session {
	if p == nil || p.current < 0 || p.current >= len(p.sessions) {
		return nil
	}
	return p.sessions[p.current]
}

// paneAt is the pane at i, or nil.
func (a *app) paneAt(i int) *pane {
	if i < 0 || i >= len(a.panes) {
		return nil
	}
	return a.panes[i]
}

// active is the session in front of the focused pane, or nil.
func (a *app) active() *session {
	return a.paneAt(a.focus).at()
}

// all is every session open, pane by pane.
func (a *app) all() []*session {
	var out []*session
	for _, p := range a.panes {
		out = append(out, p.sessions...)
	}
	return out
}

// findSession is where the session with this id shows, or -1s.
func (a *app) findSession(id string) (pi, ti int) {
	for i, p := range a.panes {
		for j, s := range p.sessions {
			if s.id() == id {
				return i, j
			}
		}
	}
	return -1, -1
}

// hasSession reports whether the session with this id is open.
func (a *app) hasSession(id string) bool {
	pi, _ := a.findSession(id)
	return pi >= 0
}

// show puts the session with this id in front, when it is open.
func (a *app) show(id string) bool {
	pi, ti := a.findSession(id)
	if pi < 0 {
		return false
	}
	a.focus, a.panes[pi].current = pi, ti
	return true
}

// split adds a second pane, empty until a host is opened in it, and
// focuses it; split again it only turns the divider.
func (a *app) split(sideBySide bool) {
	a.sideBySide = sideBySide
	if len(a.panes) > 1 {
		a.focus = 1
		return
	}
	a.panes = append(a.panes, &pane{})
	a.focus = len(a.panes) - 1
}

// unsplit closes the focused pane and its tabs, back to one pane.
func (a *app) unsplit() {
	if len(a.panes) < 2 {
		return
	}
	keep := a.panes[1-a.focus]
	a.closeSessions(a.panes[a.focus].sessions)
	a.panes = []*pane{keep}
	a.focus = 0
}

// closeSessions closes each of these sessions and forgets them.
func (a *app) closeSessions(list []*session) {
	for _, s := range list {
		s.setClosed()
		if s.term != nil {
			s.term.Close()
		}
		if s.conn != nil {
			s.conn.Close()
		}
	}
}

// closeTab closes the tab at ti of the pane at pi, and the pane itself
// when it was the last one in a split window.
func (a *app) closeTab(pi, ti int) {
	p := a.paneAt(pi)
	if p == nil || ti < 0 || ti >= len(p.sessions) {
		return
	}
	a.closeSessions(p.sessions[ti : ti+1])
	p.sessions = append(p.sessions[:ti], p.sessions[ti+1:]...)
	if p.current >= len(p.sessions) {
		p.current = len(p.sessions) - 1
	}
	if p.current < 0 {
		p.current = 0
	}
	if len(p.sessions) > 0 || len(a.panes) < 2 {
		return
	}
	a.panes = append(a.panes[:pi], a.panes[pi+1:]...)
	if a.focus >= len(a.panes) {
		a.focus = len(a.panes) - 1
	}
	if a.focus < 0 {
		a.focus = 0
	}
}

// closeCurrent closes the tab in front.
func (a *app) closeCurrent() {
	p := a.paneAt(a.focus)
	if p == nil {
		return
	}
	a.closeTab(a.focus, p.current)
}

// closeID closes the tab of the session with this id, if it has one.
func (a *app) closeID(id string) {
	if pi, ti := a.findSession(id); pi >= 0 {
		a.closeTab(pi, ti)
	}
}

// closeAll closes every tab, on the way out of the window.
func (a *app) closeAll() {
	for _, p := range a.panes {
		a.closeSessions(p.sessions)
		p.sessions = nil
		p.current = 0
	}
}

// reconnect dials the focused session's host again, in a new tab.
func (a *app) reconnect() {
	s := a.active()
	if s == nil {
		return
	}
	h := s.host
	a.closeCurrent()
	a.connect(h, "")
}

// clearScreen wipes the focused terminal's screen.
func (a *app) clearScreen() {
	if s := a.active(); s != nil && s.term != nil {
		s.term.ClearScreen()
	}
}

// trackSize asks for a frame when the terminal's size changed, so the
// shell is told the new one: the plugin reports it once it has laid the
// view out.
func (a *app) trackSize(s *session) {
	if s.term == nil {
		return
	}
	cols, rows := s.term.Size()
	if cols == 0 || rows == 0 {
		return
	}
	if s.setSize(cols, rows) {
		a.invalidate()
	}
}

// hostsIn returns the saved hosts filtered by the panel's query, in the
// panel's order.
func (a *app) hostsIn() []host {
	q := strings.ToLower(strings.TrimSpace(a.query))
	out := make([]host, 0, len(a.hosts))
	for _, h := range a.hosts {
		if q == "" || strings.Contains(strings.ToLower(h.label()), q) ||
			strings.Contains(strings.ToLower(h.id()), q) ||
			strings.Contains(strings.ToLower(h.Group), q) {
			out = append(out, h)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if a.sortBy == "name" {
			return strings.ToLower(out[i].label()) < strings.ToLower(out[j].label())
		}
		return strings.ToLower(out[i].id()) < strings.ToLower(out[j].id())
	})
	return out
}

// groups is the names of the groups these hosts are in, ungrouped last.
func groups(list []host) []string {
	seen := map[string]bool{}
	var names []string
	for _, h := range list {
		if h.Group != "" && !seen[h.Group] {
			seen[h.Group] = true
			names = append(names, h.Group)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	return names
}
