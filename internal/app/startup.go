package app

import (
	"strings"

	"sshterm/internal/store"
)

// onClosed remembers the tabs the window had, so that "last session" can
// open them again, and then lets every session go.
func (a *App) onClosed() {
	a.rememberTabs()
	a.CloseAll()
}

// rememberTabs saves the ids of the open tabs, in order. The ids are what
// Open takes back: a host's, a shell's, or "local". A window closed with
// nothing open keeps the list it had: starting with no session is not the
// same as forgetting the last one.
func (a *App) rememberTabs() {
	ids := make([]string, 0, len(a.All()))
	for _, s := range a.All() {
		ids = append(ids, s.ID())
	}
	if len(ids) > 0 {
		a.Settings.Last = ids
	}
	a.SaveSettings()
}

// startup opens what the settings say the window opens with.
func (a *App) startup() {
	switch a.Settings.StartupMode() {
	case store.StartupNone:
		// Nothing: the empty pane says how to open a session.
	case store.StartupShell:
		a.OpenLocal()
	default:
		a.Reopen(a.Settings.Last)
	}
}

// Reopen opens the tabs of a remembered session, one tab per remembered
// entry, so a window closed with two shells opens with two. A host that
// is no longer saved is skipped too.
func (a *App) Reopen(ids []string) {
	for _, id := range ids {
		a.OpenNew(id)
	}
}

// Open opens the tab of an id, as the panel and the remembered tabs name
// them: "local", "shell:cmd", "shell:admin:powershell", or a host's id.
func (a *App) Open(id string) {
	switch {
	case id == store.LocalID:
		a.OpenLocal()
	case strings.HasPrefix(id, "shell:"):
		rest, _ := strings.CutPrefix(id, "shell:")
		admin := strings.HasPrefix(rest, "admin:")
		a.OpenShell(strings.TrimPrefix(rest, "admin:"), admin)
	default:
		if i := a.HostIndex(id); i >= 0 {
			a.Connect(a.Hosts[i], "")
		}
	}
}

// OpenNew opens another tab of an id, even when one is open: the panel's
// double click and the remembered tabs use it. The elevated shells are
// not built yet, so one of those does nothing.
func (a *App) OpenNew(id string) {
	switch {
	case id == store.LocalID:
		a.OpenLocalNew()
	case strings.HasPrefix(id, "shell:"):
		rest, _ := strings.CutPrefix(id, "shell:")
		if strings.HasPrefix(rest, "admin:") {
			return
		}
		a.OpenShellNew(rest)
	default:
		if i := a.HostIndex(id); i >= 0 {
			a.ConnectNew(a.Hosts[i], "")
		}
	}
}

// lastSessions is what the control interface answers about the remembered
// tabs.
func (a *App) lastSessions() []string {
	if a.Settings.Last == nil {
		return []string{}
	}
	return a.Settings.Last
}
