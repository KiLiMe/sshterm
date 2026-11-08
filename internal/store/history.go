package store

// HistoryPath is where the typed lines are saved.
func HistoryPath() (string, error) {
	return dataPath("history.json")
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
	var f historyFile
	if err := readJSON(path, &f); err != nil {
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
	return writeJSON(path, historyFile{Lines: lines})
}
