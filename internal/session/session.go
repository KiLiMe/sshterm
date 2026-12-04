package session

import (
	"io"
	"strings"
	"sync"
	"time"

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
	// Log is where what the session reads goes, when it goes anywhere: the
	// terminal reads through it, so the window can start and stop the file
	// on a session that is already running (ADR-71).
	Log Log
	// Pane is where the window opens the tab: the id of a pane of the
	// workspace, empty for the focused one. A restored workspace names it.
	Pane string
	// LocalProgram is the default local session's program name for display.
	LocalProgram string

	// key is what tells this tab from another of the same entry; Set
	// assigns it when the tab is added.
	key string

	mu    sync.Mutex
	title string
	// name is what the user called the tab, which outranks both the
	// program's title and the host's name: a person renaming a tab means
	// it.
	name string
	// pinned keeps the tab at the front of its pane, out of the way of
	// Close others and Close to the right: a tab a person pinned is one
	// they did not mean to lose.
	pinned bool
	dead   bool
	// redials counts the times the session was opened again after a drop.
	redials int
	// retrying is the attempt being waited for, 0 when none is.
	retrying int
	// size is the terminal size last reported, so the app asks for a frame
	// only when a new one arrives.
	size [2]int
	// closed is set when the tab goes away, so the wait that follows a
	// deliberate Close does not report its error as a connection failure.
	closed bool
	// detached is set while the connection was closed by the window rather
	// than by the far end: 断开会话 keeps the tab, and the drop it causes is
	// not one to dial again (ADR-71).
	detached bool
	// endings are the times the session ended, newest last, and shown says
	// whether the banner over the terminal is still asking to be read.
	endings []Ending
	shown   bool
}

// Ending is one time a session ended: when, and what ended it, in the words
// the user reads. A host that drops twice has two of them, which is what the
// banner's count and its list are made of.
type Ending struct {
	At  time.Time
	Why string
}

// endingsKept is how many endings a session remembers: enough to see a link
// flap, few enough that the list stays readable.
const endingsKept = 8

// IsLocal reports whether the session is the local shell rather than a
// host: it is started again as one, not dialed.
func (s *Session) IsLocal() bool {
	// A serial device has no address either, but it is not a shell on
	// this machine: the device is what names it. A saved shell host has
	// no address either, and its program is what names it.
	return s.Host.Host == "" && s.Host.Protocol != "serial" && s.Host.Protocol != "shell"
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

// shellName is what a local shell session is called: the name of the
// shell, "zsh" say, or "admin:zsh" for the elevated one.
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
	if s.Host.Protocol == "shell" {
		// A shell has no address; the directory it runs in says more than
		// the id the tab is keyed by.
		if s.Host.Dir != "" {
			return s.Host.Dir
		}
		if s.Host.Command != "" {
			return s.Host.Command
		}
		return s.Host.Label()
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

// Closed and Dead are what State says, asked as questions: the status bar
// colours its dot by them rather than reading the text, which is written for
// a person.
func (s *Session) Closed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *Session) Dead() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dead
}

// Label is what the session calls itself in a title: the remote title once
// it tells one, else the host's name, marked when the session ended.
func (s *Session) Label() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := usefulTitle(s.title)
	if name == "" {
		name = s.Host.Label()
	}
	if s.dead && !s.shown {
		name += " ✕"
	}
	return name
}

// SetRetrying says which attempt is waiting to happen, 0 when none is: a tab
// that is coming back says so instead of looking like it gave up.
func (s *Session) SetRetrying(n int) {
	s.mu.Lock()
	s.retrying = n
	s.mu.Unlock()
}

// Retrying is the attempt being waited for, 0 when the session is not
// waiting for one.
func (s *Session) Retrying() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.retrying
}

// LocalTitle is the local session's full title for the window caption.
func (s *Session) LocalTitle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.localTitle(false)
}

// localTitle is called with mu held.
func (s *Session) localTitle(compact bool) string {
	if s.name != "" {
		return s.name
	}
	if title := usefulTitle(s.title); title != "" && !strings.HasPrefix(title, "/") {
		if compact {
			return shortTitle(title)
		}
		return title
	}
	if s.Host.Shell != "" {
		return shellName(s.Host)
	}
	if s.LocalProgram != "" {
		return s.LocalProgram
	}
	return i18n.T("Local shell")
}

// TabLabel is the tab's title with its session status marks.
func (s *Session) TabLabel() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.Host.Label()
	switch {
	case s.IsLocal():
		name = s.localTitle(true)
	case s.name != "":
		name = s.name
	default:
		if title := usefulTitle(s.title); title != "" {
			name = shortTitle(title)
		}
	}
	if s.dead && !s.shown {
		// The banner over the terminal already says the session is over, and
		// the tab has a cross of its own beside it: this mark is for the tab
		// whose banner was put away, so a dropped session still reads as one.
		name += " ✕"
	}
	if s.retrying > 0 {
		name += " ↻"
	}
	return name
}

// shortTitle keeps a program's title from dragging the tab across the strip:
// a tab is at most 260 DIP wide, and its label is not the place to fight
// for the rest.
func shortTitle(title string) string {
	const most = 40
	runes := []rune(title)
	if len(runes) <= most {
		return title
	}
	return string(runes[:most-1]) + "…"
}

// SetName is what the user called the tab; an empty name goes back to the
// program's title and then to the host's.
func (s *Session) SetName(name string) {
	s.mu.Lock()
	s.name = strings.TrimSpace(name)
	s.mu.Unlock()
}

// SetPinned pins the tab to the front of its pane, or lets it go.
func (s *Session) SetPinned(pinned bool) {
	s.mu.Lock()
	s.pinned = pinned
	s.mu.Unlock()
}

// Pinned reports whether the tab is one the user keeps.
func (s *Session) Pinned() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pinned
}

// Name is what the user called the tab, empty when nobody did.
func (s *Session) Name() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.name
}

// RemoteTitle is the title the shell on the other end set, if any.
func (s *Session) RemoteTitle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return usefulTitle(s.title)
}

// usefulTitle is the title a tab and a band can show: a program that names
// itself after its own path (pwsh and cmd do) is naming nothing a person
// needs to read twice, so that goes back to the host's name.
func usefulTitle(title string) string {
	t := strings.TrimSpace(title)
	if t == "" || strings.Contains(t, `\`) || strings.HasSuffix(strings.ToLower(t), ".exe") {
		return ""
	}
	return t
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

// Revive clears what a dropped connection left, so that a new one can take
// its place, and counts the time it took. The endings stay in the list — the
// next drop is worth comparing with them — but the banner steps aside.
func (s *Session) Revive() {
	s.mu.Lock()
	s.dead = false
	s.shown = false
	s.detached = false
	s.redials++
	s.mu.Unlock()
}

// SetDetached says the window closed the connection and means it to stay
// closed: the drop that follows keeps the tab and does not dial again.
func (s *Session) SetDetached(detached bool) {
	s.mu.Lock()
	s.detached = detached
	s.mu.Unlock()
}

// Detached reports whether the connection was closed by the window: a drop
// after it is the one the user asked for, not a link to try again.
func (s *Session) Detached() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.detached
}

// EndWith records why the session ended and puts the banner back up: the tab
// keeps its place and says on top why it stopped, which is what the user
// needs to fix it.
func (s *Session) EndWith(why string) {
	s.mu.Lock()
	s.dead = true
	s.endings = append(s.endings, Ending{At: time.Now(), Why: why})
	if len(s.endings) > endingsKept {
		s.endings = append([]Ending(nil), s.endings[len(s.endings)-endingsKept:]...)
	}
	s.shown = true
	s.mu.Unlock()
}

// Endings are the times the session ended, oldest first.
func (s *Session) Endings() []Ending {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Ending(nil), s.endings...)
}

// EndingShown reports whether the banner over the terminal is up: a drop the
// user has read and closed is not shown again until the next one.
func (s *Session) EndingShown() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shown && len(s.endings) > 0
}

// DismissEnding puts the banner away without forgetting why the session
// ended: the list is still there for the details.
func (s *Session) DismissEnding() {
	s.mu.Lock()
	s.shown = false
	s.mu.Unlock()
}

// Forgive lets the automatic tries start over after the user asked for a
// reconnect by hand: the count is about a link that keeps dropping on its own,
// not about a person's patience.
func (s *Session) Forgive() {
	s.mu.Lock()
	s.redials = 0
	s.mu.Unlock()
}

// Redials is how many times the session was opened again after a drop: the
// app stops trying after a few.
func (s *Session) Redials() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.redials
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
	s.Log.Stop()
	if s.Term != nil {
		s.Term.Close()
	}
	if s.Conn != nil {
		s.Conn.Close()
	}
}
