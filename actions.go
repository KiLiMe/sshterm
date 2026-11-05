package main

import (
	"log"
	"strconv"
	"strings"
)

// openForm starts a new host in the form.
func (a *app) openForm() {
	a.form = form{port: "22"}
	a.clearFormErr()
	a.edit = -1
	a.fromManage = false
	a.adding = true
}

// editHost opens the form on the host at i.
func (a *app) editHost(i int) {
	h := a.hosts[i]
	a.form = form{
		name: h.Name,
		host: h.Host,
		port: strconv.Itoa(h.port()),
		user: h.User,
		key:  h.Key,
	}
	a.clearFormErr()
	a.edit = i
	a.fromManage = true
	a.managing = false
	a.adding = true
}

// deleteHost forgets the host at i and closes its tab, if open.
func (a *app) deleteHost(i int) {
	if i < 0 || i >= len(a.hosts) {
		return
	}
	id := a.hosts[i].id()
	a.hosts = append(a.hosts[:i], a.hosts[i+1:]...)
	if err := saveHosts(hostsFile{Hosts: a.hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	a.closeID(id)
}

// closeID closes the tab of the session with this sidebar id, if it has one.
func (a *app) closeID(id string) {
	for i, s := range a.sessions {
		if s.id() == id {
			a.current = i
			a.closeCurrent()
			return
		}
	}
}

// askClose drops the current tab.
func (a *app) askClose() {
	a.do(a.closeCurrent)
}

// closeForm drops the form, back to the host list when it came from there.
func (a *app) closeForm() {
	a.adding = false
	if a.fromManage {
		a.fromManage = false
		a.managing = true
	}
}

// clearFormErr takes the form's complaint away.
func (a *app) clearFormErr() {
	a.formErr = ""
	a.formErrOn = ""
}

// failForm names the field the form complains about.
func (a *app) failForm(field, msg string) {
	a.formErr = msg
	a.formErrOn = field
}

// submit saves the form's host and connects to it, keeping the dialog up
// while it is not valid.
func (a *app) submit() {
	h := host{
		Name: strings.TrimSpace(a.form.name),
		Host: strings.TrimSpace(a.form.host),
		User: strings.TrimSpace(a.form.user),
		Key:  strings.TrimSpace(a.form.key),
	}
	if port := strings.TrimSpace(a.form.port); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			a.failForm("port", T("Port must be a number from 1 to 65535."))
			return
		}
		h.Port = n
	}
	if h.Host == "" {
		a.failForm("host", T("Host is required."))
		return
	}
	// The password of the form is used once and kept only when the
	// settings say to keep it; editing a host keeps what it had.
	password := a.form.password
	switch {
	case password != "":
		if a.settings.SavePasswords {
			secret, err := protect(password)
			if err != nil {
				log.Printf("save password: %v", err)
			}
			h.Secret = secret
		}
	case a.edit >= 0 && a.edit < len(a.hosts):
		h.Secret = a.hosts[a.edit].Secret
	default:
		if i := a.hostIndex(h.id()); i >= 0 {
			h.Secret = a.hosts[i].Secret
		}
	}
	oldID := ""
	if a.edit >= 0 && a.edit < len(a.hosts) {
		oldID = a.hosts[a.edit].id()
	}
	if i := a.hostIndex(h.id()); i >= 0 {
		a.hosts[i] = h
	} else if a.edit >= 0 && a.edit < len(a.hosts) {
		a.hosts[a.edit] = h
	} else {
		a.hosts = append(a.hosts, h)
	}
	if err := saveHosts(hostsFile{Hosts: a.hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	if a.edit >= 0 && a.edit < len(a.hosts) && oldID != "" && oldID != h.id() {
		// The address changed: the tab for the old one is not this host.
		a.closeID(oldID)
	}
	a.clearFormErr()
	a.adding = false
	a.edit = -1
	a.connect(h, password)
}

// hostIndex is where the host with this sidebar id is saved, or -1.
func (a *app) hostIndex(id string) int {
	for i, h := range a.hosts {
		if h.id() == id {
			return i
		}
	}
	return -1
}

// active is the session in front, or nil.
func (a *app) active() *session {
	if a.current < 0 || a.current >= len(a.sessions) {
		return nil
	}
	return a.sessions[a.current]
}

// keepSecret stores the encrypted password of the host with this id, when
// that host is saved.
func (a *app) keepSecret(id, secret string) {
	for i := range a.hosts {
		if a.hosts[i].id() != id {
			continue
		}
		a.hosts[i].Secret = secret
		if err := saveHosts(hostsFile{Hosts: a.hosts}); err != nil {
			log.Printf("save hosts: %v", err)
		}
		return
	}
}

// saveSettingsNow writes the settings back, complaining to the log only:
// nothing the user can do about a file they cannot write.
func (a *app) saveSettingsNow() {
	if err := saveSettings(a.settings); err != nil {
		log.Printf("save settings: %v", err)
	}
}

// setLang switches the language of the interface and remembers it.
func (a *app) setLang(l string) {
	if l == lang {
		return
	}
	a.settings.Lang = l
	lang = l
	a.applyMenu()
	a.saveSettingsNow()
}

// wantsPassword reports whether the server turned the attempt down for
// want of credentials, which a password prompt can fix.
func wantsPassword(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "unable to authenticate") ||
		strings.Contains(msg, "no credentials")
}
