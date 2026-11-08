// panes.go is what the window's tabs are to the app: the model itself is
// in internal/session, and these are the names a click goes through.
package app

import (
	"sort"
	"strings"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

func (a *App) active() *session.Session { return a.Tabs.Active() }

func (a *App) paneAt(i int) *session.Pane { return a.Tabs.At(i) }

func (a *App) all() []*session.Session { return a.Tabs.All() }

func (a *App) findSession(key string) (pi, ti int) { return a.Tabs.Find(key) }

func (a *App) findProfile(id string) (pi, ti int) { return a.Tabs.FindProfile(id) }

func (a *App) hasSession(id string) bool { return a.Tabs.Has(id) }

func (a *App) Show(id string) bool { return a.Tabs.Show(id) }

func (a *App) ShowKey(key string) bool { return a.Tabs.ShowKey(key) }

// Split breaks the pane in front in two and opens a copy of the session that
// was in front in the new pane: a split is another terminal on the same
// host, not a pane to fill in later, so a split is never empty.
func (a *App) Split(sideBySide bool) {
	s := a.Tabs.Active()
	if !a.Tabs.Split(sideBySide) {
		return
	}
	a.cloneInto(s, a.Tabs.Focused().ID)
}

// SplitOf splits the pane with this id, the way Split splits the one in
// front, and reports whether it could.
func (a *App) SplitOf(id string, sideBySide bool) bool {
	s := a.Tabs.Opened("")
	if p := a.Tabs.PaneByID(id); p != nil {
		s = p.At()
	}
	if !a.Tabs.SplitOf(id, sideBySide) {
		return false
	}
	a.cloneInto(s, a.Tabs.Focused().ID)
	return true
}

// cloneInto opens another tab of a session's own host in a pane: the same
// login dialed again, another local shell, or a saved shell host.
func (a *App) cloneInto(s *session.Session, pane string) {
	if s == nil {
		return
	}
	switch {
	case s.Host.Host != "" || s.Host.Protocol == "shell":
		a.ConnectInto(s.Host, "", pane)
	case s.ID() == store.LocalID:
		a.startLocal(pane)
	default:
		a.startShell(pane, s.Host.Shell)
	}
}

func (a *App) Unsplit() { a.Tabs.Unsplit() }

func (a *App) CloseTab(pi, ti int) {
	a.Tabs.CloseTab(pi, ti)
	a.afterClose()
}

func (a *App) CloseCurrent() { a.Tabs.CloseCurrent(); a.afterClose() }

func (a *App) CloseID(id string) { a.Tabs.CloseID(id); a.afterClose() }

// afterClose is what every way of closing a tab does once the tab is gone:
// the tunnels of a session that is no longer open are closed with it, and a
// pane left with no tab gives its room back.
func (a *App) afterClose() {
	a.pruneForwards()
	if a.Tabs.PrunePanes() > 0 {
		a.Invalidate()
	}
}

// closeKeyOrID closes the tab with this key, or the first tab of the panel
// entry when the id names an entry, and reports whether one was closed.
func (a *App) closeKeyOrID(id string) bool {
	if a.Tabs.CloseKey(id) {
		a.afterClose()
		return true
	}
	if a.Tabs.CloseFirst(id) {
		a.afterClose()
		return true
	}
	return false
}

func (a *App) CloseAll() { a.Tabs.CloseAll(); a.afterClose() }

// TogglePin pins a tab to the front of its pane, or lets it go. The tab in
// front stays in front: pinning is not switching.
func (a *App) TogglePin(pi, ti int) {
	p := a.PaneAt(pi)
	if p == nil || ti < 0 || ti >= len(p.Tabs) {
		return
	}
	s := p.Tabs[ti]
	front := p.At()
	s.SetPinned(!s.Pinned())
	// The pinned ones go first, in their own order; the rest keep theirs.
	rest := make([]*session.Session, 0, len(p.Tabs))
	for _, t := range p.Tabs {
		if t != s {
			rest = append(rest, t)
		}
	}
	at := 0
	if s.Pinned() {
		for at < len(rest) && rest[at].Pinned() {
			at++
		}
	} else {
		for at < len(rest) && !rest[at].Pinned() {
			at++
		}
	}
	p.Tabs = append(rest[:at], append([]*session.Session{s}, rest[at:]...)...)
	for i, t := range p.Tabs {
		if t == front {
			p.Current = i
			break
		}
	}
	a.Invalidate()
}

// OpenRename asks what the tab with this key should be called, with the
// name it has now in the box: renaming is editing, not typing from nothing.
func (a *App) OpenRename(key string) {
	pi, ti := a.Tabs.Find(key)
	if pi < 0 {
		return
	}
	s := a.PaneAt(pi).Tabs[ti]
	a.RenameOpen, a.RenameKey, a.RenameText = true, key, s.TabLabel()
	a.Invalidate()
}

// SaveRename keeps what the box holds as the tab's name. An empty box goes
// back to what the program and the host say, which is what clearing the
// name means.
func (a *App) SaveRename() {
	if pi, ti := a.Tabs.Find(a.RenameKey); pi >= 0 {
		a.PaneAt(pi).Tabs[ti].SetName(a.RenameText)
		a.SyncTitle(a.Tabs.Active())
	}
	a.RenameOpen, a.RenameKey, a.RenameText = false, "", ""
	a.Invalidate()
}

// CloseRename puts the box away without keeping anything.
func (a *App) CloseRename() {
	a.RenameOpen, a.RenameKey, a.RenameText = false, "", ""
	a.Invalidate()
}

// CloseOthers closes every tab of a pane but one: the menu offers it on the
// tab the pointer is on, which is the one that stays.
// MoveTab puts the tab at from where to is, in the same pane. The tab in
// front stays in front: moving a tab is not switching to it.
func (a *App) MoveTab(pi, from, to int) {
	p := a.PaneAt(pi)
	if p == nil || from == to || from < 0 || to < 0 || from >= len(p.Tabs) || to >= len(p.Tabs) {
		return
	}
	front := p.At()
	s := p.Tabs[from]
	p.Tabs = append(p.Tabs[:from], p.Tabs[from+1:]...)
	p.Tabs = append(p.Tabs[:to], append([]*session.Session{s}, p.Tabs[to:]...)...)
	for i, t := range p.Tabs {
		if t == front {
			p.Current = i
			break
		}
	}
	a.Invalidate()
}

func (a *App) CloseOthers(pi, keep int) {
	p := a.PaneAt(pi)
	if p == nil || keep < 0 || keep >= len(p.Tabs) {
		return
	}
	for i := len(p.Tabs) - 1; i >= 0; i-- {
		if i != keep && !p.Tabs[i].Pinned() {
			a.Tabs.CloseTab(pi, i)
		}
	}
	if p = a.PaneAt(pi); p != nil {
		p.Current = 0
	}
	a.afterClose()
}

// CloseRight closes the tabs after one in its pane, the one it was offered
// on staying in front.
func (a *App) CloseRight(pi, from int) {
	p := a.PaneAt(pi)
	if p == nil || from < 0 || from >= len(p.Tabs) {
		return
	}
	for i := len(p.Tabs) - 1; i > from; i-- {
		if !p.Tabs[i].Pinned() {
			a.Tabs.CloseTab(pi, i)
		}
	}
	if p = a.PaneAt(pi); p != nil && p.Current >= len(p.Tabs) {
		p.Current = len(p.Tabs) - 1
	}
	a.afterClose()
}

// reconnect dials the focused session's host again, in a new tab.
func (a *App) Reconnect() {
	s := a.active()
	if s == nil {
		return
	}
	if s.Host.Host == "" {
		// A local shell is started again as one: dialing its host would
		// ask SSH for an address that does not exist. A saved shell host
		// is dialed again like the host it is, program and all.
		a.CloseCurrent()
		switch {
		case s.Host.Protocol == "shell":
			a.ConnectNew(s.Host, "")
		case s.ID() == store.LocalID:
			a.OpenLocalNew()
		default:
			a.OpenShellNew(s.Host.Shell)
		}
		return
	}
	h := s.Host
	a.CloseCurrent()
	a.ConnectNew(h, "")
}

// clearScreen wipes the focused terminal's screen.
func (a *App) ClearScreen() {
	if s := a.active(); s != nil && s.Term != nil {
		s.Term.ClearScreen()
	}
}

// trackSize asks for a frame when the terminal's size changed, so the
// shell is told the new one: the plugin reports it once it has laid the
// view out.
func (a *App) TrackSize(s *session.Session) {
	if s.Term == nil {
		return
	}
	cols, rows := s.Term.Size()
	if cols == 0 || rows == 0 {
		return
	}
	if s.SetSize(cols, rows) {
		a.Invalidate()
	}
}

// hostsIn returns the saved hosts filtered by the panel's query, in the
// panel's order.
func (a *App) HostsIn() []host {
	q := strings.ToLower(strings.TrimSpace(a.Query))
	out := make([]host, 0, len(a.Hosts))
	for _, h := range a.Hosts {
		if q == "" || strings.Contains(strings.ToLower(h.Label()), q) ||
			strings.Contains(strings.ToLower(h.ID()), q) ||
			strings.Contains(strings.ToLower(h.Group), q) {
			out = append(out, h)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if a.SortBy == "name" {
			return strings.ToLower(out[i].Label()) < strings.ToLower(out[j].Label())
		}
		return strings.ToLower(out[i].ID()) < strings.ToLower(out[j].ID())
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
