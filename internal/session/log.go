package session

// log.go: the file a session is kept in while it is, which the terminal reads
// through: 日志 → 开始记录 opens one on a session that is already running and
// 停止记录 closes it, without the terminal noticing either (ADR-71).
//
// It is the session's own so that the window can ask whether one is being kept,
// and so that the file goes when the tab does.

import (
	"io"
	"sync"
)

// Log is where the bytes a session reads end up, when they end up anywhere.
// It is an io.WriteCloser, which is as much of the file as the session needs:
// this package opens none (a pure package keeps its hands off the disk).
type Log struct {
	mu   sync.Mutex
	w    io.WriteCloser
	path string
}

// Keep writes the bytes to w from now on, and lets go of the one that was kept
// before: the caller opened w and hands it over with this call.
func (l *Log) Keep(w io.WriteCloser, path string) {
	l.mu.Lock()
	old := l.w
	l.w, l.path = w, path
	l.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
}

// Stop closes the file and keeps none: a session that goes on after its log
// stopped reads out loud and writes nothing.
func (l *Log) Stop() {
	l.mu.Lock()
	w := l.w
	l.w, l.path = nil, ""
	l.mu.Unlock()
	if w != nil {
		_ = w.Close()
	}
}

// Writing reports whether a file is being kept for this session.
func (l *Log) Writing() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w != nil
}

// Path is the file being kept, "" when none is.
func (l *Log) Path() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.path
}

// Write hands the bytes to the file, if there is one; a session with none
// takes them and drops them, so that the reader never has to know.
func (l *Log) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.w == nil {
		return len(p), nil
	}
	return l.w.Write(p)
}
