package main

import (
	"sync"

	"github.com/egoist/mygo/plugins/terminal"
)

// session is one tab: a terminal bound to the local shell or to an SSH
// connection, whose Conn the terminal plugin drives. Its title and dead
// flag come from the terminal's goroutines, hence the lock.
type session struct {
	host host
	term *terminal.Terminal
	conn *sshConn

	mu    sync.Mutex
	title string
	dead  bool
	// size is the terminal size last reported, so the app asks for a frame
	// only when a new one arrives.
	size [2]int
	// closed is set when the tab goes away, so the wait that follows a
	// deliberate Close does not report its error as a connection failure.
	closed bool
}

func (s *session) setClosed() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
}

func (s *session) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *session) isDead() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dead
}

// addr is where the session goes, for the status bar: the local shell, or
// the address of the host.
func (s *session) addr() string {
	if s.host.Host == "" {
		return T("Local shell")
	}
	return s.host.id()
}

// state is what the status bar says the session is doing.
func (s *session) state() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return T("Closed")
	}
	if s.dead {
		return T("Disconnected")
	}
	return T("Connected")
}

// id is the sidebar entry that opens this session: the local shell, or the
// host's address.
func (s *session) id() string {
	if s.host.Host == "" {
		return localID
	}
	return s.host.id()
}

// label is what the tab shows: the remote title once it tells one, else
// the host's name, marked when the session ended.
func (s *session) label() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.title
	if name == "" {
		name = s.host.label()
	}
	if s.dead {
		name += " ✕"
	}
	return name
}

func (s *session) setTitle(title string) {
	s.mu.Lock()
	s.title = title
	s.mu.Unlock()
}

// tabLabel is what the tab shows: the host's name, marked when the
// session ended. The remote title goes to the window's title bar, since
// window titles are whole command lines and two of them look alike.
func (s *session) tabLabel() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.host.label()
	if s.host.Host == "" {
		// The local shell has a name of its own, translated like the rest
		// of the interface; a saved host keeps the name it was given.
		name = T("Local shell")
	}
	if s.dead {
		name += " ✕"
	}
	return name
}

// remoteTitle is the title the shell on the other end set, if any.
func (s *session) remoteTitle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.title
}

func (s *session) setDead() {
	s.mu.Lock()
	s.dead = true
	s.mu.Unlock()
}

// setSize records the terminal's size, reporting whether it changed.
func (s *session) setSize(cols, rows int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.size == [2]int{cols, rows} {
		return false
	}
	s.size = [2]int{cols, rows}
	return true
}
