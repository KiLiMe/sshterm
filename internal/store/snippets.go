package store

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
	return dataPath("snippets.json")
}

// LoadSnippets reads the saved snippets, empty when the file is not there.
func LoadSnippets() (SnippetsFile, error) {
	var f SnippetsFile
	path, err := SnippetsPath()
	if err != nil {
		return f, err
	}
	return f, readJSON(path, &f)
}

// SaveSnippets writes the snippets back, readable by this account only.
func SaveSnippets(f SnippetsFile) error {
	path, err := SnippetsPath()
	if err != nil {
		return err
	}
	return writeJSON(path, f)
}
