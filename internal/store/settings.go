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
	// Font is the family of the terminal's text, a list of families as a
	// CSS family is: the system's monospaced font when empty.
	Font string `json:"font,omitempty"`
	// FontSize is the size of that text in DIPs: 13 when it is not set.
	FontSize float64 `json:"fontSize,omitempty"`
	// LineHeight is the height of the terminal's rows, as a multiple of
	// the font's own line height: 1 when it is not set.
	LineHeight float64 `json:"lineHeight,omitempty"`
	// TermTheme is "light" or "dark" for the terminal's colors, whatever
	// the window's theme is; empty follows the window.
	TermTheme string `json:"termTheme,omitempty"`
}

// The size and the row height of the terminal's text when the settings name
// neither, and the ones the settings show and save.
const (
	DefaultFontSize   = 13.0
	DefaultLineHeight = 1.0
)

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
	return loadSettings(fallback).withDefaults()
}

// withDefaults fills in what the settings name neither of: the system's
// language, and the size and row height of the terminal's text.
func (s Settings) withDefaults() Settings {
	if s.FontSize <= 0 {
		s.FontSize = DefaultFontSize
	}
	if s.LineHeight <= 0 {
		s.LineHeight = DefaultLineHeight
	}
	return s
}

func loadSettings(fallback string) Settings {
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
