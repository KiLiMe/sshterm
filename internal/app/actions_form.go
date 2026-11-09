package app

import (
	"log"
	"sshterm/internal/ui"
	"strconv"
	"strings"
)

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
	a.InvalidateHosts()
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	if a.Edit >= 0 && a.Edit < len(a.Hosts) && oldID != "" && oldID != h.ID() {
		// The address changed: the tab for the old one is not this host.
		a.CloseID(oldID)
	}
}
