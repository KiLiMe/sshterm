package app

import (
	"io"
	"os"

	"sshterm/internal/session"
)

// OpenEditor reads the file at path into the editor card. The file is the
// server's for an SSH session or this machine's for a local shell.
func (a *App) OpenEditor(path string) {
	a.openEditor(a.Tabs.Active(), path, 0)
}

func (a *App) openEditor(s *session.Session, path string, line int) {
	if s == nil || path == "" {
		return
	}
	text, err := a.readFile(s, path)
	a.EditorOpen, a.EditorPath, a.EditorErr, a.EditorJumpLine = true, path, "", 0
	a.editorSession = s
	if err != nil {
		a.EditorText, a.EditorSaved, a.EditorErr = "", "", err.Error()
		a.Invalidate()
		return
	}
	a.EditorText, a.EditorSaved, a.EditorJumpLine = text, text, line
	a.Invalidate()
}

// SaveEditor writes what the editor holds back to the path it came from,
// and says why it could not when it could not.
func (a *App) SaveEditor() {
	if !a.EditorOpen || a.editorSession == nil {
		return
	}
	if err := a.writeFile(a.editorSession, a.EditorPath, a.EditorText); err != nil {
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
	a.editorSession, a.EditorJumpLine = nil, 0
	a.Invalidate()
}

// readFile reads from the filesystem belonging to s.
func (a *App) readFile(s *session.Session, path string) (string, error) {
	cl, err := fileClient(s)
	if err != nil {
		return "", err
	}
	if cl == nil {
		data, err := os.ReadFile(path)
		return string(data), err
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
	cl, err := fileClient(s)
	if err != nil {
		return err
	}
	if cl == nil {
		return os.WriteFile(path, []byte(text), 0o600)
	}
	f, err := cl.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write([]byte(text))
	return err
}
