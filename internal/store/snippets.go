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

// LoadSnippets reads the saved snippets, empty when the file is not there.
func LoadSnippets() (SnippetsFile, error) {
	return loadFile[SnippetsFile]("snippets.json")
}

// SaveSnippets writes the snippets back, readable by this account only.
func SaveSnippets(f SnippetsFile) error {
	return saveFile("snippets.json", f)
}
