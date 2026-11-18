// file.go is how this package keeps its JSON files: one place for the
// missing-file case, the indentation and the permissions.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// dataPath is where a file of the window's own state lives: under the
// user's config directory, in a folder of its own.
func dataPath(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm", name), nil
}

// loadFile reads the file called name into T, with the zero T for a file
// that is not there yet, which is how every caller takes a fresh start.
func loadFile[T any](name string) (T, error) {
	var v T
	path, err := dataPath(name)
	if err != nil {
		return v, err
	}
	err = readJSON(path, &v)
	return v, err
}

// saveFile writes v to the file called name, readable by this account only.
func saveFile[T any](name string, v T) error {
	path, err := dataPath(name)
	if err != nil {
		return err
	}
	return writeJSON(path, v)
}

// readJSON reads path into v. A file that is not there is not an error: it
// leaves v as it came, which is how every caller takes a fresh start.
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// writeJSON writes v to path with indentation a person can read, and the
// permissions of a file only this account opens.
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
