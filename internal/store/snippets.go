package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Snippet is a line or a script kept to be typed into a terminal, which is
// what a batch of hosts or a long command wants.
type Snippet struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// SnippetsFile is the saved state: the snippets.
type SnippetsFile struct {
	Snippets []Snippet `json:"snippets"`
}

// SnippetsPath is where the snippets are saved.
func SnippetsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm", "snippets.json"), nil
}

// LoadSnippets reads the saved snippets, empty when the file is not there.
func LoadSnippets() (SnippetsFile, error) {
	var f SnippetsFile
	path, err := SnippetsPath()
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

// SaveSnippets writes the snippets back, readable by this account only.
func SaveSnippets(f SnippetsFile) error {
	path, err := SnippetsPath()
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
