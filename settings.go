package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// settings is what the app remembers about itself: the language, and
// whether to keep passwords.
type settings struct {
	Lang          string `json:"lang,omitempty"`
	SavePasswords bool   `json:"savePasswords,omitempty"`
}

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm", "settings.json"), nil
}

func loadSettings() settings {
	s := settings{Lang: systemLang()}
	path, err := settingsPath()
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
		return settings{Lang: systemLang()}
	}
	if s.Lang == "" {
		s.Lang = systemLang()
	}
	return s
}

func saveSettings(s settings) error {
	path, err := settingsPath()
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
