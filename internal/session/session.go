// Package session is the tabs of the window as a model: which sessions are
// open, in which pane, and which one is in front. It knows nothing of the
// window beyond the terminal it drives, so what a split, an unsplit or a
// closed tab does to the others can be tried without one.
package session

import (
	"fmt"
	"io"
	"sync"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
)

// Terminal is the emulator a session runs on, as much of it as the model
// needs: the window shows it, the model sends to it and reads it.
type Terminal interface {
	Send(data []byte)
	Text() string
	ClearScreen() bool
	Size() (cols, rows int)
	Title() string
	Close() error
}

// Session is one tab: a terminal bound to the local shell or to an SSH
// connection, whose Conn the terminal drives. Its title and dead flag come
// from the terminal's goroutines, hence the lock.
type Session struct {
	Host store.Host
	Term Terminal
	Conn io.Closer

	// key is what tells this tab from another of the same entry; Set
	// assigns it when the tab is added.
	key string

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

// IsLocal reports whether the session is the local shell rather than a
// host: it is started again as one, not dialed.
func (s *Session) IsLocal() bool {
	return s.Host.Host == ""
}

// ID is the panel entry that opens this session: the local shell, or the
// host's address.
func (s *Session) ID() string {
	if s.IsLocal() {
		if s.Host.Shell == "" {
			return store.LocalID
		}
		return store.ShellID(s.Host.Shell, s.Host.Admin)
	}
	return s.Host.ID()
}

// Key is what tells this tab from another session of the same entry: ID
// names the panel row, Key the tab. The first tab of an entry carries the
// id itself; the next ones add #2, #3.
func (s *Session) Key() string {
	if s.key == "" {
		return s.ID()
	}
	return s.key
}

// shellName is what a local shell session is called: "cmd", or
// "admin:cmd" for the elevated one.
func shellName(h store.Host) string {
	if h.Admin {
		return "admin:" + h.Shell
	}
	return h.Shell
}

// Addr is where the session goes: the local shell, or the address of the
// host.
func (s *Session) Addr() string {
	if s.IsLocal() {
		if s.Host.Shell != "" {
			return shellName(s.Host)
		}
		return i18n.T("Local shell")
	}
	return s.Host.ID()
}

// State is what the session is doing, for the panel and the title.
func (s *Session) State() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return i18n.T("Closed")
	}
	if s.dead {
		return i18n.T("Disconnected")
	}
	return i18n.T("Connected")
}

// Label is what the session calls itself in a title: the remote title once
// it tells one, else the host's name, marked when the session ended.
func (s *Session) Label() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.title
	if name == "" {
		name = s.Host.Label()
	}
	if s.dead {
		name += " ✕"
	}
	return name
}

// TabLabel is what the tab shows: the host's name, marked when the session
// ended. The remote title goes to the window's title bar, since window
// titles are whole command lines and two of them look alike.
func (s *Session) TabLabel() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.Host.Label()
	if s.Host.Host == "" {
		// The local shell has a name of its own, translated like the rest
		// of the interface; a saved host keeps the name it was given.
		if s.Host.Shell != "" {
			name = shellName(s.Host)
		} else {
			name = i18n.T("Local shell")
		}
	}
	if s.dead {
		name += " ✕"
	}
	return name
}

// RemoteTitle is the title the shell on the other end set, if any.
func (s *Session) RemoteTitle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.title
}

func (s *Session) SetTitle(title string) {
	s.mu.Lock()
	s.title = title
	s.mu.Unlock()
}

func (s *Session) SetDead() {
	s.mu.Lock()
	s.dead = true
	s.mu.Unlock()
}

func (s *Session) IsDead() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dead
}

func (s *Session) SetClosed() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
}

func (s *Session) IsClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// SetSize records the terminal's size, reporting whether it changed.
func (s *Session) SetSize(cols, rows int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.size == [2]int{cols, rows} {
		return false
	}
	s.size = [2]int{cols, rows}
	return true
}

// Close ends the session: the terminal first, so its goroutines stop, then
// the connection it was reading.
func (s *Session) Close() {
	s.SetClosed()
	if s.Term != nil {
		s.Term.Close()
	}
	if s.Conn != nil {
		s.Conn.Close()
	}
}

// Pane is one tab group: the tabs it shows and the one in front. A window
// has one, or two when it is split.
type Pane struct {
	Tabs    []*Session
	Current int
}

// At is the session in front of the pane, or nil.
func (p *Pane) At() *Session {
	if p == nil || p.Current < 0 || p.Current >= len(p.Tabs) {
		return nil
	}
	return p.Tabs[p.Current]
}

// Set is the panes of the window and the one that has the keyboard.
type Set struct {
	Panes      []*Pane
	Focus      int
	SideBySide bool
}

// New is a window with one empty pane.
func New() *Set {
	return &Set{Panes: []*Pane{{}}}
}

// At is the pane at i, or nil.
func (s *Set) At(i int) *Pane {
	if i < 0 || i >= len(s.Panes) {
		return nil
	}
	return s.Panes[i]
}

// Active is the session in front of the focused pane, or nil.
func (s *Set) Active() *Session {
	return s.At(s.Focus).At()
}

// All is every session open, pane by pane.
func (s *Set) All() []*Session {
	var out []*Session
	for _, p := range s.Panes {
		out = append(out, p.Tabs...)
	}
	return out
}

// Find is where the session with this key shows, or -1s.
func (s *Set) Find(key string) (pi, ti int) {
	for i, p := range s.Panes {
		for j, sess := range p.Tabs {
			if sess.Key() == key {
				return i, j
			}
		}
	}
	return -1, -1
}

// FindProfile is where the first session opened from this panel entry
// shows, or -1s.
func (s *Set) FindProfile(id string) (pi, ti int) {
	for i, p := range s.Panes {
		for j, sess := range p.Tabs {
			if sess.ID() == id {
				return i, j
			}
		}
	}
	return -1, -1
}

// Has reports whether any session of this panel entry is open.
func (s *Set) Has(id string) bool {
	pi, _ := s.FindProfile(id)
	return pi >= 0
}

// Count is how many sessions of this panel entry are open.
func (s *Set) Count(id string) int {
	n := 0
	for _, p := range s.Panes {
		for _, sess := range p.Tabs {
			if sess.ID() == id {
				n++
			}
		}
	}
	return n
}

// Show puts the first session of this panel entry in front, when one is
// open.
func (s *Set) Show(id string) bool {
	pi, ti := s.FindProfile(id)
	if pi < 0 {
		return false
	}
	s.Focus, s.Panes[pi].Current = pi, ti
	return true
}

// ShowKey puts the session with this key in front, when it is open.
func (s *Set) ShowKey(key string) bool {
	pi, ti := s.Find(key)
	if pi < 0 {
		return false
	}
	s.Focus, s.Panes[pi].Current = pi, ti
	return true
}

// Add puts a session in front of the focused pane, which is where a new
// tab belongs.
func (s *Set) Add(sess *Session) {
	p := s.At(s.Focus)
	if p == nil {
		s.Panes = []*Pane{{}}
		s.Focus = 0
		p = s.Panes[0]
	}
	if sess.key == "" {
		sess.key = s.freeKey(sess.ID())
	}
	p.Tabs = append(p.Tabs, sess)
	p.Current = len(p.Tabs) - 1
}

// freeKey is the first key of this panel entry not taken: the id itself,
// then id#2, id#3.
func (s *Set) freeKey(id string) string {
	key := id
	for n := 2; s.hasKey(key); n++ {
		key = fmt.Sprintf("%s#%d", id, n)
	}
	return key
}

func (s *Set) hasKey(key string) bool {
	pi, _ := s.Find(key)
	return pi >= 0
}

// Split adds a second pane, empty until a host is opened in it; split
// again it only turns the divider.
func (s *Set) Split(sideBySide bool) {
	if s.Active() == nil {
		// An empty pane beside an empty pane is no use: the split asks
		// for a session first, and the empty state says how to get one.
		return
	}
	s.SideBySide = sideBySide
	if len(s.Panes) > 1 {
		return
	}
	// The keyboard stays with the session the split came from, so typing
	// keeps going to it; a click on the new pane's tab strip moves it.
	s.Panes = append(s.Panes, &Pane{})
}

// Unsplit goes back to one pane, keeping every tab.
func (s *Set) Unsplit() {
	if len(s.Panes) < 2 {
		return
	}
	// The tabs of the pane that goes come along into the one that stays:
	// closing a split is not closing what was in it.
	keep := s.Panes[s.Focus]
	other := s.Panes[1-s.Focus]
	empty := len(keep.Tabs) == 0
	keep.Tabs = append(keep.Tabs, other.Tabs...)
	if empty {
		keep.Current = 0
	}
	s.Panes = []*Pane{keep}
	s.Focus = 0
}

// CloseTab closes the tab at ti of the pane at pi. The pane stays, empty,
// where it was: a split is undone by Unsplit, not by closing the tab that
// happened to be in it.
func (s *Set) CloseTab(pi, ti int) {
	p := s.At(pi)
	if p == nil || ti < 0 || ti >= len(p.Tabs) {
		return
	}
	p.Tabs[ti].Close()
	p.Tabs = append(p.Tabs[:ti], p.Tabs[ti+1:]...)
	if ti < p.Current {
		// The tab in front moved one place left with the one that went.
		p.Current--
	}
	if p.Current >= len(p.Tabs) {
		p.Current = len(p.Tabs) - 1
	}
	if p.Current < 0 {
		p.Current = 0
	}
}

// CloseCurrent closes the tab in front.
func (s *Set) CloseCurrent() {
	p := s.At(s.Focus)
	if p == nil {
		return
	}
	s.CloseTab(s.Focus, p.Current)
}

// CloseKey closes the tab of the session with this key, reporting whether
// it was open.
func (s *Set) CloseKey(key string) bool {
	pi, ti := s.Find(key)
	if pi < 0 {
		return false
	}
	s.CloseTab(pi, ti)
	return true
}

// CloseFirst closes the first tab opened from this panel entry, reporting
// whether one was open.
func (s *Set) CloseFirst(id string) bool {
	pi, ti := s.FindProfile(id)
	if pi < 0 {
		return false
	}
	s.CloseTab(pi, ti)
	return true
}

// CloseID closes every tab opened from this panel entry: deleting a host
// takes all its sessions with it.
func (s *Set) CloseID(id string) {
	for pi := len(s.Panes) - 1; pi >= 0; pi-- {
		for ti := len(s.Panes[pi].Tabs) - 1; ti >= 0; ti-- {
			if s.Panes[pi].Tabs[ti].ID() == id {
				s.CloseTab(pi, ti)
			}
		}
	}
}

// CloseAll closes every tab, on the way out of the window.
func (s *Set) CloseAll() {
	for _, p := range s.Panes {
		for _, sess := range p.Tabs {
			sess.Close()
		}
		p.Tabs = nil
		p.Current = 0
	}
}
