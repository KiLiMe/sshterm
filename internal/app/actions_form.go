package app

import (
	"log"
	"strconv"
	"strings"

	"sshterm/internal/i18n"
	"sshterm/internal/ui"
)

// closeForm drops the form.
func (a *App) CloseForm() {
	a.Adding = false
	a.closeFormWindow(formConnect)
}

// SaveSessionAs opens the connection form on the session in front, as a host of
// its own: 保存 puts it in the panel beside the others, which is how a
// connection dialed once becomes one the panel keeps.
func (a *App) SaveSessionAs() {
	s := a.Active()
	if s == nil {
		return
	}
	a.showHostForm(s.Host, -1)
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
	case "password", "kex", "mac", "cipher", "host_key":
		return "ssh"
	case "terminal":
		return "terminal"
	}
	return "session"
}

// submit saves the form's host and connects to it, keeping the dialog up
// while it is not valid.
func (a *App) Submit() {
	password := a.Form.Password
	h, ok := a.saveFormHost()
	if !ok {
		return
	}
	a.Connect(h, password)
}

// SaveForm keeps what the form says and closes the window without dialing it:
// a connection is saved whether or not it is reached now, and editing one is
// not a reason to open it (ADR-85).
func (a *App) SaveForm() {
	a.saveFormHost()
}

// saveFormHost writes what the form says into the list and closes the window,
// and answers the host the caller may dial: both of the form's buttons keep
// the connection, and only one of them connects.
func (a *App) saveFormHost() (host, bool) {
	h, ok := a.hostFromForm()
	if !ok {
		return host{}, false
	}
	if err := a.keepSecret(&h); err != nil {
		a.failForm("password", i18n.T(err.Error()))
		return host{}, false
	}
	a.saveHost(h)
	a.clearFormErr()
	a.Adding = false
	a.Edit = -1
	a.closeFormWindow(formConnect)
	return h, true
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
	// Only SSH has an account, a character set, tunnels, an SFTP channel and
	// a handshake to choose the algorithms of: the form clears them for every
	// other kind of session, so what is saved is what takes the user back.
	if a.NewTab != ui.TabSSH {
		h.User, h.Key, h.Terminal, h.System, h.Charset = "", "", "", "", ""
		h.Forwards, h.SFTP, h.Secret = nil, false, ""
		h.Kex, h.Mac, h.Cipher, h.HostKey = "", "", "", ""
	}
	switch a.NewTab {
	case ui.TabShell:
		// A shell host is a program on this machine: no address, no device,
		// and the directory it starts in.
		h.Protocol = "shell"
		h.Command = strings.TrimSpace(a.Form.Command)
		h.Args = strings.TrimSpace(a.Form.Args)
		h.Dir = strings.TrimSpace(a.Form.Dir)
		h.Host, h.Port, h.Serial, h.Baud = "", 0, "", 0
	case ui.TabTelnet:
		// The dialog was on telnet: the session is reached without SSH's
		// handshake at all.
		h.Protocol = "telnet"
	case ui.TabTCP:
		h.Protocol = "tcp"
		h.Serial, h.Baud = "", 0
	case ui.TabSerial:
		// A serial host is the device itself: no address, no account, no
		// port, just the wire and its speed.
		h.Protocol = "serial"
		h.Host, h.Port = "", 0
		h.Serial = strings.TrimSpace(a.Form.Serial)
		h.SerialBits = unless(strings.TrimSpace(a.Form.DataBits), "8")
		h.SerialParity = unless(strings.TrimSpace(a.Form.Parity), "None")
		h.SerialStop = unless(strings.TrimSpace(a.Form.StopBits), "1")
		if baud, err := strconv.Atoi(strings.TrimSpace(a.Form.Baud)); err == nil && baud > 0 {
			h.Baud = baud
		}
		if h.Serial == "" {
			a.failForm("serial", T("A device name is required, as COM3."))
			return false
		}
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

// formAddress reads the address the host box names, in the forms ssh takes:
// host, user@host, host:port and user@host:port. What the address names has
// to agree with the box beside it for the same part — picking one of two
// answers would be picking a machine nobody asked to reach — and the port of
// the protocols that have one is kept. The device of a serial session and the
// program of a shell one are not reached by an address, so neither applies.
func (a *App) formAddress(h *host) bool {
	if a.NewTab == ui.TabShell || a.NewTab == ui.TabSerial {
		return true
	}
	addr, err := parseAddress(a.Form.Host)
	if err != nil {
		msg := err.Error()
		a.failForm("host", T(strings.ToUpper(msg[:1])+msg[1:]+"."))
		return false
	}
	port := 0
	if box := strings.TrimSpace(a.Form.Port); box != "" {
		n, err := strconv.Atoi(box)
		if err != nil || n < 1 || n > 65535 {
			a.failForm("port", T("Port must be a number from 1 to 65535."))
			return false
		}
		port = n
	}
	if addr.User != "" && a.NewTab != ui.TabSSH {
		a.failForm("host", T("Only an SSH session has a user: leave the @ out of the address."))
		return false
	}
	merged, err := mergeAddress(addr, h.User, port)
	if c, ok := err.(conflict); ok {
		a.failForm("host", c.says())
		return false
	}
	h.Host, h.User, h.Port = merged.Host, merged.User, merged.Port
	return true
}

// keepSecret fills in the host's sealed password: one typed in the dialog is
// sealed when the settings say to keep passwords, and a host edited without
// one keeps the secret it already had. It answers why a password that was
// typed could not be sealed, and a save that cannot seal one keeps the old
// secret rather than wiping it: a locked vault is a reason to ask, not a reason
// to forget (ADR-85).
func (a *App) keepSecret(h *host) error {
	// What the row has now, kept unless a new password replaces it.
	if a.Edit >= 0 && a.Edit < len(a.Hosts) {
		h.Secret = a.Hosts[a.Edit].Secret
	} else if i := a.HostIndex(h.ID()); i >= 0 {
		h.Secret = a.Hosts[i].Secret
	}
	password := a.Form.Password
	if password == "" || !a.Settings.SavePasswords {
		return nil
	}
	secret, err := a.sealSecret(password)
	if err != nil {
		log.Printf("save password: %v", err)
		return err
	}
	h.Secret = secret
	return nil
}

// saveHost writes the host into the list, replacing the one it shares an id
// with, and closes the tab of the address it just left.
func (a *App) saveHost(h host) {
	oldID := ""
	if a.Edit >= 0 && a.Edit < len(a.Hosts) {
		old := a.Hosts[a.Edit]
		oldID = old.ID()
		h = keepRow(h, old)
	}
	if i := a.HostIndex(h.ID()); i >= 0 {
		a.Hosts[i] = h
	} else if a.Edit >= 0 && a.Edit < len(a.Hosts) {
		a.Hosts[a.Edit] = h
	} else {
		a.Hosts = append(a.Hosts, h)
	}
	a.InvalidateHosts()
	a.saveHostsQuietly()
	if a.Edit >= 0 && a.Edit < len(a.Hosts) && oldID != "" && oldID != h.ID() {
		// The address changed: the tab for the old one is not this host.
		a.CloseID(oldID)
	}
}

// keepRow fills in what the form does not show, and so says nothing about: the
// window's own record of a row it made — a program this machine had and where,
// whether it is still there, whether the shell runs elevated — and the shell
// name a row written before the program box existed keeps. A save replaces the
// whole row, so anything left out of it is a field wiped: dropping Discovered
// alone turns a discovered shell into one the user made, which the probe then
// leaves alone for good.
func keepRow(h, old host) host {
	h.Admin, h.Discovered, h.Hidden, h.Shell = old.Admin, old.Discovered, old.Hidden, old.Shell
	return h
}
