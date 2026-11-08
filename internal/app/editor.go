package app

import (
	"io"
	"os"

	"sshterm/internal/session"
)

// OpenEditor reads the file at path into the editor card. The file is the
// server's when the file view of the session in front is a server's, and
// this machine's otherwise, which is what the file view itself shows.
func (a *App) OpenEditor(path string) {
	s := a.Tabs.Active()
	if s == nil || path == "" {
		return
	}
	text, err := a.readFile(s, path)
	a.EditorOpen, a.EditorPath, a.EditorErr = true, path, ""
	if err != nil {
		a.EditorText, a.EditorSaved, a.EditorErr = "", "", err.Error()
		a.Invalidate()
		return
	}
	a.EditorText, a.EditorSaved = text, text
	a.Invalidate()
}

// SaveEditor writes what the editor holds back to the path it came from,
// and says why it could not when it could not.
func (a *App) SaveEditor() {
	s := a.Tabs.Active()
	if s == nil || !a.EditorOpen {
		return
	}
	if err := a.writeFile(s, a.EditorPath, a.EditorText); err != nil {
		a.EditorErr = err.Error()
	} else {
		a.EditorErr = ""
		a.EditorSaved = a.EditorText
	}
	a.Invalidate()
}

// CloseEditor puts the card away without writing anything: the text is
// kept nowhere once it is gone, which is why the card says Unsaved.
func (a *App) CloseEditor() {
	a.EditorOpen, a.EditorPath, a.EditorText, a.EditorSaved, a.EditorErr = false, "", "", "", ""
	a.Invalidate()
}

// readFile is the file at path as text: from the server when the file view
// is a server's one, from this machine otherwise.
func (a *App) readFile(s *session.Session, path string) (string, error) {
	if !a.Files.Remote || a.Files.Key != s.Key() {
		data, err := os.ReadFile(path)
		return string(data), err
	}
	cl, err := sftpOf(s)
	if err != nil {
		return "", err
	}
	f, err := cl.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	return string(data), err
}

// writeFile puts text back where readFile took it from.
func (a *App) writeFile(s *session.Session, path, text string) error {
	if !a.Files.Remote || a.Files.Key != s.Key() {
		return os.WriteFile(path, []byte(text), 0o600)
	}
	cl, err := sftpOf(s)
	if err != nil {
		return err
	}
	f, err := cl.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write([]byte(text))
	return err
}
