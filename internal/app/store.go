package app

import (
	"log"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
)

// The app reaches the store through these names: they are aliases and
// one-line calls, not copies. A name with a single caller is left out, so that
// the one caller says store.<Call> itself.
type (
	host      = store.Host
	hostsFile = store.HostsFile
	settings  = store.Settings
)

// localID is the sidebar item of the local shell, which no file stores.
const localID = store.LocalID

// T is the text of the interface in the language it speaks.
func T(s string) string { return i18n.T(s) }

// lang is the language the interface speaks.
func lang() string { return i18n.Lang() }

func saveHosts(f hostsFile) error { return store.SaveHosts(f) }

// saveHostsQuietly writes the list and logs a failure: every change the user
// makes to it ends with this, and a save that failed is not worth a dialog in
// the middle of one — the change is in memory either way.
func (a *App) saveHostsQuietly() {
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
}

func saveSettings(s settings) error { return store.SaveSettings(s) }

func protect(plain string) (string, error) { return store.Protect(plain) }

func sealVault(password, plain string) (string, error) { return store.SealVault(password, plain) }

func openVault(password, secret string) (string, error) { return store.OpenVault(password, secret) }

func isVaultSecret(secret string) bool { return store.IsVaultSecret(secret) }
