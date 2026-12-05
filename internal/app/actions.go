package app

import (
	"fmt"
	"log"
	"sshterm/internal/i18n"
	"sshterm/internal/store"
	"sshterm/internal/ui"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
)

// openForm starts a new host in the form.
func (a *App) OpenForm() {
	a.Form = ui.Form{Port: "22", Baud: "115200", DataBits: "8", Parity: "None", StopBits: "1"}
	a.clearFormErr()
	a.Edit = -1
	a.NewTab = ui.TabSSH
	a.NewSection = "session"
	a.Adding = true
	a.openForm(formConnect)
}

// NewHostInGroup opens the connection form with the group already filled
// in, so the new host lands where the click was.
func (a *App) NewHostInGroup(group string) {
	a.OpenForm()
	a.Form.Group = group
}

// ImportSSH reads ~/.ssh/config and raises the window that says what came of
// it (ADR-74): the hosts it added, or why it added none. The tool
// hosts.import does the same work and says nothing on screen, since a script
// reads the answer rather than a window.
func (a *App) ImportSSH() {
	run := a.importSSH()
	r := ui.ImportReport{File: sshConfigPath(), Note: run.note()}
	for _, h := range run.Adds {
		r.Hosts = append(r.Hosts, h)
	}
	a.Import = &r
	a.openForm(formImport)
	a.Invalidate()
}

// sshImportRun is what one import did: the hosts it added, why the file named
// none, and why saving them failed. The three are told apart because the
// window that reports an import says different things about them, and "no
// host was added" is the one answer that needs no excuse.
type sshImportRun struct {
	Adds []host
	Read error
	Save error
}

// note is the sentence the window says under its heading, "" when the import
// went through.
func (r sshImportRun) note() string {
	switch {
	case r.Read != nil:
		return fmt.Sprintf(i18n.T("~/.ssh/config was not read: %v"), r.Read)
	case r.Save != nil:
		return fmt.Sprintf(i18n.T("The hosts were read but not saved: %v"), r.Save)
	}
	return ""
}

// importSSH appends the hosts ~/.ssh/config has and hosts.json does not, and
// saves them. It answers what it added, why the file named nothing, and why
// saving failed: the window says which, the tool only passes the failure on.
func (a *App) importSSH() sshImportRun {
	adds, err := sshImport(a.Hosts)
	if err != nil {
		return sshImportRun{Read: err}
	}
	if len(adds) == 0 {
		return sshImportRun{}
	}
	a.Hosts = append(a.Hosts, adds...)
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		return sshImportRun{Adds: adds, Save: err}
	}
	return sshImportRun{Adds: adds}
}

// RediscoverShells brings the panel's shells in step with this machine
// (ADR-39, ADR-40): the ones it has now are added, the rows of them carry the
// program the machine puts them at, and the rows whose shell is gone are
// hidden. hosts.json is written once, on the first run, and never asked of the
// machine again, so a shell installed since then shows up only through this:
// the advanced section's button. It answers how many shells the machine has
// and how many were added, which is what the card says after it.
func (a *App) RediscoverShells() (found, added int) {
	shells := discoverShells()
	var c shellAdopt
	a.Hosts, c = adoptShells(a.Hosts, shells)
	if c.changed() {
		a.saveHostsQuietly()
		a.InvalidateHosts()
	}
	a.Invalidate()
	return len(shells), c.Added
}

// ForgetGoneShells deletes the rows a probe hid and answers how many, which is
// the shells card's other button: a shell that is gone stays out of the panel,
// and this is how its row goes too.
func (a *App) ForgetGoneShells() (dropped int) {
	kept := make([]host, 0, len(a.Hosts))
	for _, h := range a.Hosts {
		if h.Gone() {
			dropped++
			continue
		}
		kept = append(kept, h)
	}
	if dropped == 0 {
		return 0
	}
	a.Hosts = kept
	a.saveHostsQuietly()
	a.InvalidateHosts()
	a.Invalidate()
	return dropped
}

// NewHostOfKind opens the connection form on the tab a group of that kind
// holds: the shells group makes local shells, so its tab is the shell one.
func (a *App) NewHostOfKind(tab int) {
	a.OpenForm()
	a.ChooseTab(tab)
	a.Invalidate()
}

// hostsChanged is the tail of a change to the list the panel draws: the rows
// are stale, the file is stale, and the window is stale. Everything that edits
// a host, a group or a colour ends here rather than repeating the three.
func (a *App) hostsChanged() {
	a.InvalidateHosts()
	a.saveHostsQuietly()
	a.Invalidate()
}

// MoveHost puts a saved host in a group, empty for none.
func (a *App) MoveHost(id, group string) bool {
	i := a.HostIndex(id)
	if i < 0 {
		return false
	}
	group = strings.TrimSpace(group)
	if a.Hosts[i].Group == group {
		return true
	}
	a.Hosts[i].Group = group
	a.hostsChanged()
	return true
}

// TabColor paints the tab of a host, and remembers the colour with it: the
// empty name takes the colour of the theme back.
func (a *App) TabColor(id, color string) {
	i := a.HostIndex(id)
	if i < 0 {
		return
	}
	if a.Hosts[i].Color == color {
		return
	}
	a.Hosts[i].Color = color
	a.hostsChanged()
}

// Ungroup lifts the hosts of a group, and of everything below it, one level
// up: "prod>web" and "prod>web>old" both become "prod".
func (a *App) Ungroup(key string) {
	hosts, moved := ui.UngroupHosts(a.Hosts, key)
	if !moved {
		return
	}
	a.Hosts = hosts
	a.hostsChanged()
}

// PickPath fills one field of the form with what the user picks: a program
// for "command", a directory for "dir". The dialog belongs to the window,
// so the form waits behind it, which is why it runs off the UI thread.
func (a *App) PickPath(field string) {
	go func() {
		opts := mygo.OpenDialogOptions{Parent: a.Win, Title: ui.T("Choose a program")}
		if field == "dir" {
			opts.Title = ui.T("Choose a directory")
			opts.Directory = true
		}
		picked, err := mygo.Dialog.Open(opts)
		if err != nil || len(picked) == 0 {
			return
		}
		a.Do(func() {
			if field == "dir" {
				a.Form.Dir = picked[0]
				return
			}
			a.Form.Command = picked[0]
		})
	}()
}

// unless answers empty when v is the default, so the file keeps only the
// framing that differs from 8N1.
func unless(v, def string) string {
	if v == def {
		return ""
	}
	return v
}

// editHost opens the form on the host at i.
func (a *App) EditHost(i int) {
	a.showHostForm(a.Hosts[i], i)
}

// showHostForm fills the form with h and opens it at the tab of its protocol,
// editing the host at i (-1 for one that is not in the panel yet).
func (a *App) showHostForm(h store.Host, i int) {
	a.Form = formOfHost(h)
	a.clearFormErr()
	a.Edit = i
	a.NewTab = tabOfProtocol(h.Protocol)
	a.NewSection = "session"
	a.Adding = true
	a.openForm(formConnect)
}

// formOfHost is the form that makes h: every field the host keeps, so that
// editing one starts from what it is, and saving a session starts from what
// the session was dialed with.
func formOfHost(h store.Host) ui.Form {
	return ui.Form{
		Name:        h.Name,
		Host:        h.Host,
		Serial:      h.Serial,
		Baud:        strconv.Itoa(h.BaudRate()),
		DataBits:    strconv.Itoa(h.SerialDataBits()),
		Parity:      h.SerialParityName(),
		StopBits:    h.SerialStopName(),
		Port:        strconv.Itoa(h.DialPort()),
		User:        h.User,
		Key:         h.Key,
		Group:       h.Group,
		Color:       h.Color,
		Terminal:    h.Terminal,
		System:      h.System,
		Charset:     h.Charset,
		Description: h.Description,
		SFTP:        h.SFTP,
		Kex:         h.Kex,
		Mac:         h.Mac,
		Cipher:      h.Cipher,
		HostKey:     h.HostKey,
		Forwards:    append([]store.Forward(nil), h.Forwards...),
		Command:     h.Command,
		Args:        h.Args,
		Dir:         h.Dir,
		Tags:        append([]string(nil), h.Tags...),
	}
}

// tabOfProtocol is the form tab a host of that protocol opens on: the shell,
// the serial line and the telnet each have their own, and an SSH host, the
// kind most connections are, has the first.
func tabOfProtocol(protocol string) int {
	switch protocol {
	case "telnet":
		return ui.TabTelnet
	case "tcp":
		return ui.TabTCP
	case "shell":
		return ui.TabShell
	case "serial":
		return ui.TabSerial
	}
	return ui.TabSSH
}

// deleteHost forgets the host at i and closes its tab, if open.
func (a *App) DeleteHost(i int) {
	if i < 0 || i >= len(a.Hosts) {
		return
	}
	id := a.Hosts[i].ID()
	a.Hosts = append(a.Hosts[:i], a.Hosts[i+1:]...)
	a.saveHostsQuietly()
	// The tunnels of the host go with it: they borrow a link of their own, and a
	// link to a host that is no longer saved is one nothing can start again.
	a.closeTunnels(id)
	if l := a.linkOf(id); l != nil {
		a.closeLink(l)
	}
	a.CloseID(id)
}

// OpenSettings raises its page. It is a card of the main window, unlike the
// connection dialog, which has a window of its own: nothing here opens one.
// The card about the program is raised by OpenAbout, in about.go.
//
// The settings are a page rather than a card: it takes the place of the
// terminals until it is closed, and it writes into Settings as it is used, so
// the copy is what Cancel needs.
func (a *App) OpenSettings() {
	a.SettingsOpen = true
	a.openForm(formSettings)
	a.SettingsBefore = a.Settings
	// The setting is a pointer so that an unset one means yes; the checkbox
	// works on the value.
	// The field is reached through State: Reconnect is also the name of the
	// method that answers whether a session dials again.
	a.State.Reconnect = a.Settings.ReconnectOn()
	a.Vault = a.Settings.Vault
}

// hostIndex is where the host with this sidebar id is saved, or -1.
func (a *App) HostIndex(id string) int {
	for i, h := range a.Hosts {
		if h.ID() == id {
			return i
		}
	}
	return -1
}

// KeepPassword seals a password the way the settings say and keeps it.
func (a *App) KeepPassword(id, password string) {
	secret, err := a.sealSecret(password)
	if err != nil {
		log.Printf("save password: %v", err)
		return
	}
	a.KeepSecret(id, secret)
}

func (a *App) KeepSecret(id, secret string) {
	for i := range a.Hosts {
		if a.Hosts[i].ID() != id {
			continue
		}
		a.Hosts[i].Secret = secret
		a.saveHostsQuietly()
		return
	}
}
