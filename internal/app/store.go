package app

import (
	"sshterm/internal/i18n"
	"sshterm/internal/store"
)

// The app reaches the packages it was split into through these names while
// the split is going on: they are aliases and one-line calls, not copies,
// so what is below already is the code that will call the packages directly
// once the app itself moves into internal/app.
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

func loadHosts() (hostsFile, error) { return store.LoadHosts() }

func saveHosts(f hostsFile) error { return store.SaveHosts(f) }

func loadSettings() settings { return store.LoadSettings(i18n.SystemLang()) }

func saveSettings(s settings) error { return store.SaveSettings(s) }

func protect(plain string) (string, error) { return store.Protect(plain) }

func unprotect(secret string) (string, error) { return store.Unprotect(secret) }

func sealVault(password, plain string) (string, error) { return store.SealVault(password, plain) }

func openVault(password, secret string) (string, error) { return store.OpenVault(password, secret) }

func isVaultSecret(secret string) bool { return store.IsVaultSecret(secret) }

// configPath is where the hosts are saved.
func configPath() (string, error) { return store.ConfigPath() }
