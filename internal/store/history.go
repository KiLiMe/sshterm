package store

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// HistoryPath is where the typed lines are saved.
func HistoryPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sshterm", "history.json"), nil
}

// historyFile is what history.json holds: the lines of each session, under
// the id the session is known by.
type historyFile struct {
	Lines map[string][]string `json:"lines"`
}

// LoadHistory reads the typed lines, empty when the file is not there yet.
func LoadHistory() (map[string][]string, error) {
	path, err := HistoryPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string][]string{}, nil
		}
		return nil, err
	}
	var f historyFile
	if err := json.Unmarshal(data, &f); err != nil {
		return map[string][]string{}, nil
	}
	if f.Lines == nil {
		f.Lines = map[string][]string{}
	}
	return f.Lines, nil
}

// SaveHistory writes the typed lines, for the next run to search.
func SaveHistory(lines map[string][]string) error {
	path, err := HistoryPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(historyFile{Lines: lines}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}
