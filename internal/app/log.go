package app

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// logConn keeps what the terminal reads in a file: the session's screen,
// as the server wrote it, for the next time something went wrong.
type logConn struct {
	io.ReadWriteCloser
	f    *os.File
	once sync.Once
}

func (c *logConn) Read(p []byte) (int, error) {
	n, err := c.ReadWriteCloser.Read(p)
	if n > 0 {
		if _, werr := c.f.Write(p[:n]); werr != nil {
			c.once.Do(func() { log.Printf("log: %v", werr) })
		}
	}
	return n, err
}

func (c *logConn) Close() error {
	err := c.ReadWriteCloser.Close()
	c.f.Close()
	return err
}

// logFileName turns a session's key into a file name: the characters a
// file system takes, and a stamp so a second session of the same host
// keeps its own log.
func logFileName(key string) string {
	var b strings.Builder
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	name := strings.Trim(b.String(), "-")
	if name == "" {
		name = "session"
	}
	return name + "-" + time.Now().Format("20060102-150405") + ".log"
}

// logFolder is where logs go: the settings' folder, or the app's own.
func logFolder(dir string) (string, error) {
	if dir = strings.TrimSpace(dir); dir != "" {
		return dir, nil
	}
	path, err := store.ConfigPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "logs"), nil
}

// sessionLog opens the file a session is kept in, or answers nil when the
// settings say not to keep any.
func (a *App) sessionLog(s *session.Session) *os.File {
	if !a.Settings.Log {
		return nil
	}
	dir, err := logFolder(a.Settings.LogDir)
	if err != nil {
		log.Printf("log: %v", err)
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Printf("log: %v", err)
		return nil
	}
	f, err := os.Create(filepath.Join(dir, logFileName(s.Key())))
	if err != nil {
		log.Printf("log: %v", err)
		return nil
	}
	return f
}
