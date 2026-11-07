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

func (a *App) Split(sideBySide bool) { a.Tabs.Split(sideBySide) }

func (a *App) Unsplit() { a.Tabs.Unsplit() }

func (a *App) CloseTab(pi, ti int) { a.Tabs.CloseTab(pi, ti); a.pruneForwards() }

func (a *App) CloseCurrent() { a.Tabs.CloseCurrent(); a.pruneForwards() }

func (a *App) CloseID(id string) { a.Tabs.CloseID(id); a.pruneForwards() }

// closeKeyOrID closes the tab with this key, or the first tab of the panel
// entry when the id names an entry, and reports whether one was closed.
func (a *App) closeKeyOrID(id string) bool {
	if a.Tabs.CloseKey(id) {
		a.pruneForwards()
		return true
	}
	if a.Tabs.CloseFirst(id) {
		a.pruneForwards()
		return true
	}
	return false
}

func (a *App) CloseAll() { a.Tabs.CloseAll(); a.pruneForwards() }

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
