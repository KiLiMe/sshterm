package app

import (
	"log"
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
	a.FromManage = false
	a.NewTab = ui.TabSSH
	a.NewSection = "session"
	a.Adding = true
	a.openDialog()
}

// NewHostInGroup opens the connection form with the group already filled
// in, so the new host lands where the click was.
func (a *App) NewHostInGroup(group string) {
	a.OpenForm()
	a.Form.Group = group
}

// ImportSSH adds the hosts ~/.ssh/config names and hosts.json does not
// have yet: the panel shows them without a trip through the form.
func (a *App) ImportSSH() {
	if _, err := a.addSSHHosts(); err != nil {
		log.Printf("ssh import: %v", err)
	}
	a.Invalidate()
}

// addSSHHosts appends the hosts ~/.ssh/config has and hosts.json does not,
// and saves them. It answers what it added, and whether saving worked: the
// callers differ in what they do with a failure, so it is not logged here.
func (a *App) addSSHHosts() ([]host, error) {
	adds := sshImport(a.Hosts)
	if len(adds) == 0 {
		return nil, nil
	}
	a.Hosts = append(a.Hosts, adds...)
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		return adds, err
	}
	return adds, nil
}

// NewHostOfKind opens the connection form on the tab a group of that kind
// holds: the shells group makes local shells, so its tab is the shell one.
func (a *App) NewHostOfKind(tab int) {
	a.OpenForm()
	a.ChooseTab(tab)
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
	a.InvalidateHosts()
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	a.Invalidate()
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
	a.InvalidateHosts()
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	a.Invalidate()
}

// Ungroup lifts the hosts of a group, and of everything below it, one level
// up: "prod>web" and "prod>web>old" both become "prod".
func (a *App) Ungroup(key string) {
	hosts, moved := ui.UngroupHosts(a.Hosts, key)
	if !moved {
		return
	}
	a.Hosts = hosts
	a.InvalidateHosts()
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	a.Invalidate()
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
	h := a.Hosts[i]
	a.Form = ui.Form{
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
	a.clearFormErr()
	a.Edit = i
	a.FromManage = true
	a.NewTab = ui.TabSSH
	switch h.Protocol {
	case "telnet":
		a.NewTab = ui.TabTelnet
	case "tcp":
		a.NewTab = ui.TabTCP
	case "shell":
		a.NewTab = ui.TabShell
	case "serial":
		a.NewTab = ui.TabSerial
	}
	a.NewSection = "session"
	a.Managing = false
	a.Adding = true
	a.openDialog()
}

// deleteHost forgets the host at i and closes its tab, if open.
func (a *App) DeleteHost(i int) {
	if i < 0 || i >= len(a.Hosts) {
		return
	}
	id := a.Hosts[i].ID()
	a.Hosts = append(a.Hosts[:i], a.Hosts[i+1:]...)
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	a.CloseID(id)
}

// OpenSettings, OpenManage and OpenAbout raise their card. These three are
// cards of the main window, unlike the connection dialog, which has a window
// of its own: nothing here opens one.
//
// The settings are a page rather than a card: it takes the place of the
// terminals until it is closed, and it writes into Settings as it is used, so
// the copy is what Cancel needs.
func (a *App) OpenSettings() {
	a.SettingsOpen = true
	a.SettingsBefore = a.Settings
	// The setting is a pointer so that an unset one means yes; the checkbox
	// works on the value.
	// The field is reached through State: Reconnect is also the name of the
	// method that answers whether a session dials again.
	a.State.Reconnect = a.Settings.ReconnectOn()
	a.Vault = a.Settings.Vault
}

func (a *App) OpenManage() { a.Managing = true }

func (a *App) OpenAbout() { a.About = true }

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
		if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
			log.Printf("save hosts: %v", err)
		}
		return
	}
}
