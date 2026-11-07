package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Settings is what the app remembers about itself: the language, and
// whether to keep passwords.
type Settings struct {
	Lang          string   `json:"lang,omitempty"`
	SavePasswords bool     `json:"savePasswords,omitempty"`
	Startup       string   `json:"startup,omitempty"`
	Last          []string `json:"last,omitempty"`
	// Reconnect is whether a session dials again after its connection
	// drops; unset means yes, as a terminal usually does.
	Reconnect *bool `json:"reconnect,omitempty"`
	// Vault is whether passwords are sealed with a master password instead
	// of with this account: on, they are, and the password is asked for.
	Vault bool `json:"vault,omitempty"`
}

// ReconnectOn is the reconnect setting, with what an unset one means.
func (s Settings) ReconnectOn() bool {
	if s.Reconnect == nil {
		return true
	}
	return *s.Reconnect
}

// How the window starts: with nothing open, with the tabs it had when it was
// last closed, or with a local shell.
const (
	StartupNone  = "none"
	StartupLast  = "last"
	StartupShell = "shell"
)

// StartupMode is the startup setting, with what an unset one means: the
// tabs of the last time, as a terminal usually opens.
func (s Settings) StartupMode() string {
	switch s.Startup {
	case StartupNone, StartupLast, StartupShell:
		return s.Startup
	}
	return StartupLast
}

// SettingsPath is where the settings are saved.
func SettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm", "settings.json"), nil
}

// LoadSettings reads the settings back, the language of the system when the
// file is not there yet or says nothing about it.
func LoadSettings(fallback string) Settings {
	s := Settings{Lang: fallback}
	path, err := SettingsPath()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s
	}
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{Lang: fallback}
	}
	if s.Lang == "" {
		s.Lang = fallback
	}
	return s
}

// SaveSettings writes the settings back, readable by this account only.
func SaveSettings(s Settings) error {
	path, err := SettingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
