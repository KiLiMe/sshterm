package app

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// logConn keeps what the terminal reads: the file is the session's own, so
// that 日志 → 开始记录 can start one on a session that is running and
// 停止记录 can close it, and the bytes go the same way either (ADR-71).
type logConn struct {
	io.ReadWriteCloser
	log  *session.Log
	once sync.Once
}

func (c *logConn) Read(p []byte) (int, error) {
	n, err := c.ReadWriteCloser.Read(p)
	if n > 0 {
		if _, werr := c.log.Write(p[:n]); werr != nil {
			c.once.Do(func() { log.Printf("log: %v", werr) })
		}
	}
	return n, err
}

// Close lets go of the file along with the connection: the tab is going away,
// and a session that no longer reads keeps nothing.
func (c *logConn) Close() error {
	err := c.ReadWriteCloser.Close()
	c.log.Stop()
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

// openLog makes the file a session is kept in, in the folder the settings name
// and under a name of the session's own: it answers nil and nothing when there
// is no file to make, and says why in the log.
func (a *App) openLog(s *session.Session) (*os.File, string) {
	dir, err := logFolder(a.Settings.LogDir)
	if err != nil {
		log.Printf("log: %v", err)
		return nil, ""
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Printf("log: %v", err)
		return nil, ""
	}
	path := filepath.Join(dir, logFileName(s.Key()))
	f, err := os.Create(path)
	if err != nil {
		log.Printf("log: %v", err)
		return nil, ""
	}
	return f, path
}

// startLog opens the file s is kept in, unless it is already kept: it answers
// whether there is one now. Only a connection has bytes of its own -- a
// program's are the program's, and a logConn over no connection is a reader
// that panics the terminal -- so a session without one is kept in no file.
func (a *App) startLog(s *session.Session) bool {
	if s == nil || s.Conn == nil || s.Log.Writing() {
		return false
	}
	f, path := a.openLog(s)
	if f == nil {
		return false
	}
	s.Log.Keep(f, path)
	return true
}

// StartLog keeps what the session in front reads in a file from now on, and
// StopLog closes the one it was keeping: a session goes on reading either way,
// which is what 日志 → 开始记录/停止记录 are for (ADR-71).
func (a *App) StartLog() {
	if s := a.active(); a.startLog(s) {
		a.Invalidate()
	}
}

// StopLog closes the file the session in front is kept in, if it has one.
func (a *App) StopLog() {
	if s := a.active(); s != nil && s.Log.Writing() {
		s.Log.Stop()
		a.Invalidate()
	}
}

// OpenLogFolder shows the folder the logs go to, making it first: a person who
// asks where they are wants to see it, not to learn it does not exist yet.
func (a *App) OpenLogFolder() {
	dir, err := logFolder(a.Settings.LogDir)
	if err != nil {
		log.Printf("log folder: %v", err)
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Printf("log folder: %v", err)
		return
	}
	if err := mygo.Shell.OpenPath(dir); err != nil {
		log.Printf("open %s: %v", dir, err)
	}
}
