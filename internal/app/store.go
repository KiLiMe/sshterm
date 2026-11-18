package app

import (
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

func saveSettings(s settings) error { return store.SaveSettings(s) }

func protect(plain string) (string, error) { return store.Protect(plain) }

func sealVault(password, plain string) (string, error) { return store.SealVault(password, plain) }

func openVault(password, secret string) (string, error) { return store.OpenVault(password, secret) }

func isVaultSecret(secret string) bool { return store.IsVaultSecret(secret) }
