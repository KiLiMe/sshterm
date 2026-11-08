package app

import (
	"log"
	"path/filepath"
	"strconv"
	"strings"

	"sshterm/internal/i18n"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"sshterm/internal/store"
	"sshterm/internal/ui"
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
	adds := sshImport(a.Hosts)
	if len(adds) == 0 {
		return
	}
	a.Hosts = append(a.Hosts, adds...)
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("ssh import: %v", err)
	}
	a.Invalidate()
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
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	a.Invalidate()
	return true
}

// TabColor paints the tab of a host, and remembers the colour with it: the
// empty name takes the colour of the theme back.
// Palette paints the window with a named theme, or with mygo's own when the
// name is empty, and remembers it for the next start.
func (a *App) Palette(name string) {
	if a.Settings.Palette == name {
		return
	}
	a.Settings.Palette = name
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	a.applyLook()
	a.Invalidate()
}

// OpenSessionSettings opens 会话设置 on a copy of the session kept, so
// Cancel changes nothing.
func (a *App) OpenSessionSettings() {
	s := store.Session{}
	if a.Settings.Session != nil {
		s = *a.Settings.Session
		s.Tags = append([]string(nil), s.Tags...)
	}
	a.SessionForm, a.SessionTagDraft, a.SessionOpen = s, "", true
	a.Invalidate()
}

// SaveSession keeps the local shell the window opens. Everything empty is
// the same as nothing chosen.
func (a *App) SaveSession(s store.Session) {
	s.Program = strings.TrimSpace(s.Program)
	s.Args = strings.TrimSpace(s.Args)
	s.Dir = strings.TrimSpace(s.Dir)
	if s.Program == "" && s.Args == "" && s.Dir == "" && len(s.Tags) == 0 {
		a.Settings.Session = nil
	} else {
		a.Settings.Session = &s
	}
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	a.Invalidate()
}

// localShellName is the program the local shell runs, as the panel names
// it.
func (a *App) localShellName() string {
	if s := a.Settings.Session; s != nil && s.Program != "" {
		return filepath.Base(s.Program)
	}
	name, _ := defaultShell()
	return name
}

// TerminalPalette is the terminal's colors apart from the window's: the
// palette it names, empty to follow the window.
func (a *App) TerminalPalette(name string) {
	if a.Settings.TermPalette == name {
		return
	}
	a.Settings.TermPalette = name
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	a.applyLook()
	a.Invalidate()
}

// setRailDock is the UI's rule kept where the tools can use it too: the
// strip on a side takes the panel to that side.
func (a *App) setRailDock(edge string) {
	a.RailDock = edge
	if edge == "left" || edge == "right" {
		a.PanelDock = edge
	}
}

// RememberUI keeps the chrome the window shows now, so the next start opens
// the same way: the panel's side and view, whether it is up, and the rail
// buttons that are turned off.
func (a *App) RememberUI() {
	open, labels := a.PanelOpen, a.RailLabels
	u := store.UI{
		Dock:      a.PanelDock,
		PanelOpen: &open,
		PanelView: ui.ViewName(a.PanelView),
		Labels:    &labels,
	}
	if side := a.RailDockName(); side != "left" {
		u.RailDock = side
	}
	for slot, off := range a.RailOff {
		if name := ui.RailSlotName(slot); off && name != "" {
			u.Rail = append(u.Rail, name)
		}
	}
	if sameChrome(&u, a.Settings.UI) {
		return
	}
	a.Settings.UI = &u
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
}

// sameOpen compares two remembered panel states, where nil is yes.
func sameOpen(x, y *bool) bool {
	v := func(b *bool) bool { return b == nil || *b }
	return v(x) == v(y)
}

// sameChrome compares two remembered chromes, so that a frame that changes
// nothing does not write the settings again.
func sameChrome(x, y *store.UI) bool {
	if x == nil || y == nil {
		return x == y
	}
	if x.Dock != y.Dock || x.PanelView != y.PanelView || !sameOpen(x.PanelOpen, y.PanelOpen) {
		return false
	}
	if len(x.Rail) != len(y.Rail) {
		return false
	}
	for i := range x.Rail {
		if x.Rail[i] != y.Rail[i] {
			return false
		}
	}
	return true
}

func (a *App) TabColor(id, color string) {
	i := a.HostIndex(id)
	if i < 0 {
		return
	}
	if a.Hosts[i].Color == color {
		return
	}
	a.Hosts[i].Color = color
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
	if h.Protocol == "telnet" {
		a.NewTab = ui.TabTelnet
	}
	if h.Protocol == "tcp" {
		a.NewTab = ui.TabTCP
	}
	if h.Protocol == "shell" {
		a.NewTab = ui.TabShell
	}
	if h.Protocol == "serial" {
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

// askClose drops the current tab.
func (a *App) askClose() {
	a.Do(a.CloseCurrent)
}

// closeForm drops the form, back to the host list when it came from there.
func (a *App) CloseForm() {
	a.Adding = false
	a.closeDialog()
	if a.FromManage {
		a.FromManage = false
		a.Managing = true
	}
}

// clearFormErr takes the form's complaint away.
func (a *App) clearFormErr() {
	a.FormErr = ""
	a.FormErrOn = ""
}

// failForm names the field the form complains about, and turns the dialog
// to the page that field lives on: an error under a box nobody is looking
// at is no error at all.
func (a *App) failForm(field, msg string) {
	a.FormErr = msg
	a.FormErrOn = field
	a.NewSection = sectionOf(field)
}

// sectionOf is the dialog page a field is on.
func sectionOf(field string) string {
	switch field {
	case "kex", "mac", "cipher", "host_key":
		return "ssh"
	case "terminal":
		return "terminal"
	}
	return "session"
}

// submit saves the form's host and connects to it, keeping the dialog up
// while it is not valid.
func (a *App) Submit() {
	h, ok := a.hostFromForm()
	if !ok {
		return
	}
	a.keepSecret(&h)
	a.saveHost(h)
	a.clearFormErr()
	a.Adding = false
	a.Edit = -1
	a.closeDialog()
	a.Connect(h, a.Form.Password)
}

// hostFromForm reads the dialog's fields as the host they describe. The
// fields the kind of session does not use stay empty, so what is saved is
// what is needed to reach it again.
func (a *App) hostFromForm() (host, bool) {
	h := a.formBasics()
	if !a.formKind(&h) || !a.formAddress(&h) {
		return host{}, false
	}
	return h, true
}

// formBasics is the host every protocol shares, as the form has it.
func (a *App) formBasics() host {
	return host{
		Name:        strings.TrimSpace(a.Form.Name),
		Host:        strings.TrimSpace(a.Form.Host),
		User:        strings.TrimSpace(a.Form.User),
		Key:         strings.TrimSpace(a.Form.Key),
		Group:       strings.TrimSpace(a.Form.Group),
		Color:       a.Form.Color,
		Terminal:    strings.TrimSpace(a.Form.Terminal),
		System:      strings.TrimSpace(a.Form.System),
		Charset:     strings.TrimSpace(a.Form.Charset),
		Description: strings.TrimSpace(a.Form.Description),
		SFTP:        a.Form.SFTP,
		Kex:         strings.TrimSpace(a.Form.Kex),
		Mac:         strings.TrimSpace(a.Form.Mac),
		Cipher:      strings.TrimSpace(a.Form.Cipher),
		HostKey:     strings.TrimSpace(a.Form.HostKey),
		Forwards:    a.hostForwards(),
		Tags:        append([]string(nil), a.Form.Tags...),
	}
}

// formKind trims the host to the kind of session the dialog was on: the
// protocol it is reached with, and nothing of the fields it has no use for.
// It answers whether the host will do as it is.
func (a *App) formKind(h *host) bool {
	// A shell host is a program on this machine: no address, no account,
	// and the directory it starts in.
	if a.NewTab == ui.TabShell {
		h.Protocol = "shell"
		h.Command = strings.TrimSpace(a.Form.Command)
		h.Args = strings.TrimSpace(a.Form.Args)
		h.Dir = strings.TrimSpace(a.Form.Dir)
		h.Host, h.Port, h.User, h.Key = "", 0, "", ""
		h.Terminal, h.System, h.Charset = "", "", ""
		h.Serial, h.Baud = "", 0
		h.Forwards, h.SFTP, h.Secret = nil, false, ""
	}
	// The kind of session the dialog was on is the protocol the host is
	// reached with; a telnet host keeps nothing of SSH's fields.
	if a.NewTab == ui.TabTelnet {
		h.Protocol = "telnet"
		h.User, h.Key, h.Terminal, h.System, h.Charset = "", "", "", "", ""
		h.Forwards, h.SFTP, h.Secret = nil, false, ""
	}
	if a.NewTab == ui.TabTCP {
		h.Protocol = "tcp"
		h.User, h.Key = "", ""
		h.Serial, h.Baud = "", 0
		h.Terminal, h.System, h.Charset = "", "", ""
		h.Forwards, h.SFTP, h.Secret = nil, false, ""
	}
	// A serial host is the device itself: no address, no account, no
	// port, just the wire and its speed.
	if a.NewTab == ui.TabSerial {
		h.Protocol = "serial"
		h.Serial = strings.TrimSpace(a.Form.Serial)
		h.SerialBits = unless(strings.TrimSpace(a.Form.DataBits), "8")
		h.SerialParity = unless(strings.TrimSpace(a.Form.Parity), "None")
		h.SerialStop = unless(strings.TrimSpace(a.Form.StopBits), "1")
		h.Host, h.Port, h.User, h.Key = "", 0, "", ""
		h.Terminal, h.System, h.Charset = "", "", ""
		h.Forwards, h.SFTP, h.Secret = nil, false, ""
		if baud, err := strconv.Atoi(strings.TrimSpace(a.Form.Baud)); err == nil && baud > 0 {
			h.Baud = baud
		}
		if h.Serial == "" {
			a.failForm("serial", T("A device name is required, as COM3."))
			return false
		}
	}
	// The algorithms are the SSH ones; telnet, a socket, a device and a
	// program here have no handshake to choose them for.
	if a.NewTab != ui.TabSSH {
		h.Kex, h.Mac, h.Cipher, h.HostKey = "", "", "", ""
	}
	h.Kex, h.Mac, h.Cipher, h.HostKey = algorithmListLine(h.Kex), algorithmListLine(h.Mac),
		algorithmListLine(h.Cipher), algorithmListLine(h.HostKey)
	kex, mac, cipher, hostKey := algorithmList(h.Kex), algorithmList(h.Mac),
		algorithmList(h.Cipher), algorithmList(h.HostKey)
	if err := checkAlgorithms(kex, cipher, mac, hostKey); err != nil {
		a.failForm("kex", err.Error())
		return false
	}
	return true
}

// algorithmListLine says a list the way a field keeps it: comma separated,
// no room around the names.
func algorithmListLine(field string) string {
	return strings.Join(algorithmList(field), ",")
}

// formAddress keeps the port of the protocols that have one and checks the
// address they need. The device of a serial session and the program of a shell
// one are not reached by a port, so the form's default 22 stays out of the
// file.
func (a *App) formAddress(h *host) bool {
	if h.Protocol == "serial" || h.Protocol == "shell" {
		return true
	}
	if port := strings.TrimSpace(a.Form.Port); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			a.failForm("port", T("Port must be a number from 1 to 65535."))
			return false
		}
		h.Port = n
	}
	if h.Host == "" {
		a.failForm("host", T("Host is required."))
		return false
	}
	return true
}

// keepSecret fills in the host's sealed password: one typed in the dialog is
// sealed when the settings say to keep passwords, and a host edited without
// one keeps the secret it already had.
func (a *App) keepSecret(h *host) {
	password := a.Form.Password
	switch {
	case password != "":
		if a.Settings.SavePasswords {
			secret, err := a.sealSecret(password)
			if err != nil {
				log.Printf("save password: %v", err)
			}
			h.Secret = secret
		}
	case a.Edit >= 0 && a.Edit < len(a.Hosts):
		h.Secret = a.Hosts[a.Edit].Secret
	default:
		if i := a.HostIndex(h.ID()); i >= 0 {
			h.Secret = a.Hosts[i].Secret
		}
	}
}

// saveHost writes the host into the list, replacing the one it shares an id
// with, and closes the tab of the address it just left.
func (a *App) saveHost(h host) {
	oldID := ""
	if a.Edit >= 0 && a.Edit < len(a.Hosts) {
		oldID = a.Hosts[a.Edit].ID()
	}
	if i := a.HostIndex(h.ID()); i >= 0 {
		a.Hosts[i] = h
	} else if a.Edit >= 0 && a.Edit < len(a.Hosts) {
		a.Hosts[a.Edit] = h
	} else {
		a.Hosts = append(a.Hosts, h)
	}
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	if a.Edit >= 0 && a.Edit < len(a.Hosts) && oldID != "" && oldID != h.ID() {
		// The address changed: the tab for the old one is not this host.
		a.CloseID(oldID)
	}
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

// keepSecret stores the encrypted password of the host with this id, when
// that host is saved.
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

// saveSettingsNow writes the settings back, complaining to the log only:
// nothing the user can do about a file they cannot write.
func (a *App) SaveSettings() {
	// The setting is a pointer whose nil means yes; the checkbox keeps the
	// value, under a name the Reconnect method does not take.
	r := a.State.Reconnect
	a.Settings.Reconnect = &r
	// The master password is the settings dialog's to change: turning the
	// vault on or off re-seals every password, and typing it while it is
	// still locked opens it for this run.
	switch {
	case a.State.Vault != a.Settings.Vault:
		if err := a.SetVault(a.State.VaultPassword, a.State.Vault); err != nil {
			log.Printf("vault: %v", err)
			a.State.Vault = a.Settings.Vault
		}
		a.State.VaultPassword = ""
	case a.State.Vault && a.State.VaultPassword != "":
		var err error
		if a.VaultLocked() {
			err = a.UnlockVault(a.State.VaultPassword)
		} else {
			// The vault is open, so a password typed here is a new one:
			// every saved password is sealed with it.
			err = a.SetVault(a.State.VaultPassword, true)
		}
		if err != nil {
			log.Printf("vault: %v", err)
		} else {
			a.State.VaultPassword = ""
		}
	}
	if err := saveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	// The terminals that are open take the new font and colors at once,
	// so that the page shows what it does while it is open.
	a.applyLook()
}

// applyLook gives every open terminal the font and colors the settings name
// now. The terminal guards its own state, so this is safe from the UI
// thread while one is drawing. The session's Terminal interface is what the
// model needs, not what a terminal can be told, so the two setters are
// asked for by type.
type lookSetter interface {
	SetFont(terminal.Font)
	SetTheme(theme, dark *terminal.Theme)
}

func (a *App) applyLook() {
	font, theme := a.termLook()
	for _, p := range a.Tabs.Panes {
		for _, s := range p.Tabs {
			if s.Term == nil {
				continue
			}
			if t, ok := s.Term.(lookSetter); ok {
				t.SetFont(font)
				t.SetTheme(theme, nil)
			}
		}
	}
}

// setLang switches the language of the interface and remembers it.
func (a *App) SetLang(l string) {
	if l == lang() {
		return
	}
	a.Settings.Lang = l
	i18n.Set(l)
	a.SaveSettings()
}

// wantsPassword reports whether the server turned the attempt down for
// want of credentials, which a password prompt can fix.
func wantsPassword(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "unable to authenticate") ||
		strings.Contains(msg, "no credentials")
}
