package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Trigger is what the window does when a session prints something: a
// pattern, and the line it types back when the output holds it.
type Trigger struct {
	// Name is what the panel lists it as.
	Name string `json:"name"`
	// Pattern is what the output must contain, as a plain substring.
	Pattern string `json:"pattern"`
	// Send is what is typed into the session when it matches.
	Send string `json:"send"`
	// Once fires a trigger only the first time, which is what a greeting
	// or a one-off prompt wants.
	Once bool `json:"once,omitempty"`
}

// TriggersFile is the saved state: the triggers.
type TriggersFile struct {
	Triggers []Trigger `json:"triggers"`
}

// TriggersPath is where the triggers are saved.
func TriggersPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm", "triggers.json"), nil
}

// LoadTriggers reads the saved triggers, empty when the file is not there.
func LoadTriggers() (TriggersFile, error) {
	var f TriggersFile
	path, err := TriggersPath()
	if err != nil {
		return f, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return f, err
	}
	return f, nil
}

// SaveTriggers writes the triggers back, readable by this account only.
func SaveTriggers(f TriggersFile) error {
	path, err := TriggersPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
