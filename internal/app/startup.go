package app

import (
	"log"
	"strings"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// seedShellHosts adds the local terminals to the hosts the first time the
// window runs, so that they are hosts like a server's: rename them with the
// form, move them between groups, delete them. A hosts file that already
// names a local shell is left alone -- the user may have made their own, or
// deleted the seeded ones on purpose. Which shells are seeded is the
// machine's business: discoverShells asks it.
//
// Every row names a program the machine has (ADR-42): a tab that runs "the
// local shell" is the window's own, started from the session settings, not a
// row that has to be kept in step with the machine.
func seedShellHosts(hosts []store.Host) ([]store.Host, bool) {
	for _, h := range hosts {
		if h.Protocol == "shell" {
			return hosts, false
		}
	}
	shells := discoverShells()
	out := make([]store.Host, 0, len(hosts)+len(shells))
	out = append(out, hosts...)
	for _, sh := range shells {
		out = append(out, store.Host{
			Name: sh.Name, Protocol: "shell", Command: sh.Command,
			Group: "Shell", Discovered: true,
		})
	}
	return out, true
}

// loadHosts reads the saved hosts for the window: healed of the older shape of
// an address, and seeded with the local terminals on a first run.
//
// A file that is there and cannot be read is an error and nothing else. Seeding
// it would replace what it holds with the three rows the window makes, and a
// save of its own would write them over the file — which is how a hosts file
// that a half-finished write had left unreadable took the user's hosts with it
// the next time the window opened (ADR-78). The file stays where it is, for
// this build or the next to read; the panel shows the empty list it could not
// read, and the first change the user makes writes the list again.
func loadHosts() ([]store.Host, error) {
	saved, err := store.LoadHosts()
	if err != nil {
		return nil, err
	}
	// A file written before the address box read ssh addresses keeps the whole
	// of it in Host; heal it here, so the panel row, the tab and the workspace
	// all name the same address.
	for i := range saved.Hosts {
		saved.Hosts[i] = healed(saved.Hosts[i])
	}
	// The local terminals are written into the hosts the first time, so that
	// they are rows like any other: the form renames them, the menus move and
	// delete them, and no group of the window's own is left over.
	hosts, seeded := seedShellHosts(saved.Hosts)
	if !seeded {
		return hosts, nil
	}
	saved.Hosts = hosts
	if err := saveHosts(saved); err != nil {
		// The window works from the list it has either way; the file catches
		// up on the first change that saves.
		log.Printf("hosts: %v", err)
	}
	return hosts, nil
}

// onClosed remembers the tabs the window had, so that "last session" can
// open them again, and then lets every session go.
func (a *App) onClosed() {
	// A link and a forwarder outlive the tab they were made for — that is what
	// they are for — so a window that closed without letting them go would
	// leave the ports it took held by a program that is gone. They go first,
	// before anything is written.
	a.closeLinks()
	// A window that deleted its settings writes nothing back: the next run
	// has to read the defaults, not the file this one just removed.
	if !a.resetting {
		a.rememberTabs()
		a.SaveWorkspace()
		a.RememberUI()
	}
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
		// The workspace first: it knows the panes and which tab was where,
		// which the flat list of the last session cannot say.
		if !a.RestoreWorkspace() {
			a.Reopen(a.Settings.Last)
		}
	}
}

// SaveWorkspace writes the shape of the window and the entries its tabs
// were opened from, so the next run can put every tab back in its pane.
func (a *App) SaveWorkspace() error {
	snap := a.Tabs.Snapshot()
	open := a.PanelOpen
	ws := store.Workspace{Layout: snap.Layout, Tabs: snap.Tabs, Dock: a.PanelDock, Panel: &open}
	if p := a.Tabs.Focused(); p != nil {
		ws.Focus = p.ID
	}
	return store.SaveWorkspace(ws)
}

// RestoreWorkspace gives the window the panes and tabs of the saved
// workspace, and reports whether there was one to restore. A saved tab of
// a host that is no longer in the list is skipped, as are the ones of a
// shell that cannot be started.
func (a *App) RestoreWorkspace() bool {
	ws, err := store.LoadWorkspace()
	if err != nil || len(ws.Tabs) == 0 {
		return false
	}
	if side := ui.ParseSide(ws.Dock); side != "" {
		a.PanelDock = side
	}
	if ws.Panel != nil {
		a.PanelOpen = *ws.Panel
	}
	restored := a.takeWorkspace(ws)
	for _, id := range restored {
		for _, entry := range ws.Tabs[id] {
			a.openInto(id, entry)
		}
	}
	// A pane whose entries are all gone (a host deleted since) would sit
	// there empty: the split it was is not worth restoring.
	a.Tabs.PrunePanes()
	if i := a.Tabs.PaneIndex(ws.Focus); i >= 0 {
		a.Tabs.Focus = i
	}
	return true
}

// takeWorkspace replaces the panes of the window with the saved ones and
// closes what was open, since a restored workspace starts empty. It
// reports the pane ids in layout order.
func (a *App) takeWorkspace(ws store.Workspace) []string {
	set := session.Restore(session.Snapshot{Layout: ws.Layout, Tabs: ws.Tabs})
	if set == nil {
		return nil
	}
	a.CloseAll()
	a.Tabs = set
	ids := make([]string, 0, len(set.Panes))
	for _, p := range set.Panes {
		ids = append(ids, p.ID)
	}
	return ids
}

// idKind is what an id names.
type idKind int

const (
	idNone  idKind = iota // nothing this build knows
	idHost                // a saved host
	idLocal               // the local shell the window opens with
	idShell               // a shell on a program, maybe elevated
)

// idTarget is an id taken apart: what it names, and the program and elevation
// a shell id spells out.
type idTarget struct {
	kind  idKind
	host  host
	shell string
	admin bool
}

// targetOf takes an id apart the one way, for every caller that opens one: a
// saved host wins over the "shell:" prefix, since a shell host's id starts
// with it too but remembers a program of its own.
func (a *App) targetOf(id string) idTarget {
	switch {
	case id == store.LocalID:
		return idTarget{kind: idLocal}
	case a.HostIndex(id) >= 0:
		return idTarget{kind: idHost, host: a.Hosts[a.HostIndex(id)]}
	case strings.HasPrefix(id, "shell:"):
		rest, _ := strings.CutPrefix(id, "shell:")
		admin := strings.HasPrefix(rest, "admin:")
		return idTarget{kind: idShell, shell: strings.TrimPrefix(rest, "admin:"), admin: admin}
	}
	return idTarget{}
}

// openInto opens a tab of an id in a pane, the way a remembered tab is put
// back where the workspace had it. An elevated shell is not built yet, so one
// of those does nothing.
func (a *App) openInto(pane, id string) {
	e := a.targetOf(id)
	switch e.kind {
	case idLocal:
		a.startLocal(pane)
	case idHost:
		a.ConnectInto(e.host, "", pane)
	case idShell:
		if !e.admin {
			a.startShell(pane, e.shell)
		}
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
	e := a.targetOf(id)
	switch e.kind {
	case idLocal:
		a.OpenLocal()
	case idHost:
		a.Connect(e.host, "")
	case idShell:
		a.OpenShell(e.shell, e.admin)
	}
}

// OpenNew opens another tab of an id, even when one is open: the panel's
// double click and the remembered tabs use it. The elevated shells are
// not built yet, so one of those does nothing.
func (a *App) OpenNew(id string) {
	e := a.targetOf(id)
	switch e.kind {
	case idLocal:
		a.OpenLocalNew()
	case idHost:
		a.ConnectNew(e.host, "")
	case idShell:
		if !e.admin {
			a.OpenShellNew(e.shell)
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
