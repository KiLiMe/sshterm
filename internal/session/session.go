// Package session is the tabs of the window as a model: which sessions are
// open, in which pane, and which one is in front. It knows nothing of the
// window beyond the terminal it drives, so what a split, an unsplit or a
// closed tab does to the others can be tried without one.
package session

import (
	"io"
	"strconv"
	"strings"
	"sync"

	"sshterm/internal/i18n"
	"sshterm/internal/layout"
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
	// Pane is where the window opens the tab: the id of a pane of the
	// workspace, empty for the focused one. A restored workspace names it.
	Pane string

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
}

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

// Label is what the session calls itself in a title: the remote title once
// it tells one, else the host's name, marked when the session ended.
func (s *Session) Label() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := usefulTitle(s.title)
	if name == "" {
		name = s.Host.Label()
	}
	if s.dead {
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

// TabLabel is what the tab shows: the host's name, marked when the session
// ended. The remote title goes to the window's title bar, since window
// titles are whole command lines and two of them look alike.
func (s *Session) TabLabel() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := s.Host.Label()
	if s.IsLocal() {
		// The local shell has a name of its own, translated like the rest
		// of the interface; a saved host keeps the name it was given.
		if s.Host.Shell != "" {
			name = shellName(s.Host)
		} else {
			name = i18n.T("Local shell")
		}
	}
	// A program that says its own name (OSC 0/2: vim, tmux, ssh, a shell
	// naming the directory) is what the tab should say too, the way the
	// window's title already follows it.
	if s.name != "" {
		name = s.name
	}
	if t := usefulTitle(s.title); t != "" && s.name == "" {
		name = shortTitle(t)
	}
	if s.dead {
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
// its place, and counts the time it took.
func (s *Session) Revive() {
	s.mu.Lock()
	s.dead = false
	s.redials++
	s.mu.Unlock()
}

// Redials is how many times the session was opened again after a drop: the
// app stops trying after a few.
func (s *Session) Redials() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.redials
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

// MaxPanes is how many panes one window may show at once: enough for a row
// of servers, few enough that each still has room to be read.
const MaxPanes = 4

// Pane is one tab group: where it sits in the layout, the tabs it shows and
// the one in front.
type Pane struct {
	// ID is the pane's name in the layout tree, "p1", "p2", …, so a saved
	// arrangement finds it again.
	ID      string
	Tabs    []*Session
	Current int
	// fresh is set by Split and cleared by the first tab: a pane that was
	// split open on purpose is empty and expects to stay, while one whose
	// last tab was closed has nothing left to be.
	fresh bool
}

// At is the session in front of the pane, or nil.
func (p *Pane) At() *Session {
	if p == nil || p.Current < 0 || p.Current >= len(p.Tabs) {
		return nil
	}
	return p.Tabs[p.Current]
}

// Add puts a session at the end of the pane and in front.
func (p *Pane) Add(s *Session) {
	p.Tabs = append(p.Tabs, s)
	p.Current = len(p.Tabs) - 1
}

// Show brings the tab at i in front. It reports whether there was one.
func (p *Pane) Show(i int) bool {
	if i < 0 || i >= len(p.Tabs) {
		return false
	}
	p.Current = i
	return true
}

// Snapshot is a window's shape as a saved workspace holds it: the tree of
// panes, and which panel entries each pane's tabs were opened from. The
// terminal and the connection are made again on restore.
type Snapshot struct {
	Layout *layout.Node        `json:"layout,omitempty"`
	Tabs   map[string][]string `json:"tabs,omitempty"`
}

// Set is the window: its panes, arranged by Layout, and the one the
// keyboard goes to. There is always at least one pane, empty or not.
type Set struct {
	Panes []*Pane
	Focus int
	// Layout is how the panes lie in the window. Its leaves name them, so
	// it can be saved and read back without them.
	Layout *layout.Node
}

// New is a window with one empty pane.
func New() *Set {
	s := &Set{}
	p := &Pane{ID: "p1"}
	s.Panes = []*Pane{p}
	s.Layout = layout.Of(p.ID)
	return s
}

// At is the pane at i, or nil.
func (s *Set) At(i int) *Pane {
	if i < 0 || i >= len(s.Panes) {
		return nil
	}
	return s.Panes[i]
}

// PaneByID is the pane with this id, or nil.
func (s *Set) PaneByID(id string) *Pane {
	for _, p := range s.Panes {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// PaneIndex is where pane i of the layout sits among the set's panes, or -1.
func (s *Set) PaneIndex(id string) int {
	for i, p := range s.Panes {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// Focused is the pane the keyboard goes to, or nil.
func (s *Set) Focused() *Pane { return s.At(s.Focus) }

// Active is the session in front of the focused pane, or nil.
func (s *Set) Active() *Session {
	return s.Focused().At()
}

// All is every open tab, pane by pane in layout order.
func (s *Set) All() []*Session {
	var out []*Session
	for _, id := range s.order() {
		p := s.PaneByID(id)
		if p == nil {
			continue
		}
		out = append(out, p.Tabs...)
	}
	return out
}

// order is the panes left to right and top to bottom as the layout has
// them, so a strip, a menu and a saved workspace all agree on the order.
func (s *Set) order() []string {
	if s.Layout == nil {
		return nil
	}
	return s.Layout.Leaves()
}

// nextID is the first pane id not in use.
func (s *Set) nextID() string {
	for i := 1; ; i++ {
		id := "p" + strconv.Itoa(i)
		if s.PaneByID(id) == nil {
			return id
		}
	}
}

// FindProfile is where the first tab opened from this panel entry sits: its
// pane and its tab, or -1, -1 when the entry is not open.
func (s *Set) FindProfile(profile string) (pi, ti int) {
	sess, p := s.Locate(profile)
	if sess == nil {
		return -1, -1
	}
	return s.PaneIndex(p.ID), indexOf(p, sess)
}

// CloseFirst closes the first tab opened from this panel entry, keeping the
// rest of the entry's tabs open.
func (s *Set) CloseFirst(profile string) bool {
	sess, p := s.Locate(profile)
	if sess == nil {
		return false
	}
	return s.closeIn(p, sess)
}

// Has reports whether the tab from this panel entry is open anywhere.
func (s *Set) Has(profile string) bool {
	return s.Opened(profile) != nil
}

// Opened is the first tab opened from this panel entry, or nil.
func (s *Set) Opened(profile string) *Session {
	sess, _ := s.Locate(profile)
	return sess
}

// Count is how many tabs opened from this panel entry are open.
func (s *Set) Count(profile string) int {
	n := 0
	for _, sess := range s.All() {
		if sess.ID() == profile {
			n++
		}
	}
	return n
}

// Find is where the tab with this key sits: its pane and its tab, or -1,
// -1 when it is not open.
func (s *Set) Find(key string) (pi, ti int) {
	sess, p := s.locateKey(key)
	if sess == nil {
		return -1, -1
	}
	return s.PaneIndex(p.ID), indexOf(p, sess)
}

// Locate is the first tab opened from this panel entry, with the pane it is
// in, so the caller can bring both forward.
func (s *Set) Locate(profile string) (*Session, *Pane) {
	for _, id := range s.order() {
		p := s.PaneByID(id)
		if p == nil {
			continue
		}
		for _, sess := range p.Tabs {
			if sess.ID() == profile {
				return sess, p
			}
		}
	}
	return nil, nil
}

// FindByKey is the tab with this key, tab of one entry or not, or nil.
func (s *Set) FindByKey(key string) *Session {
	for _, sess := range s.All() {
		if sess.Key() == key {
			return sess
		}
	}
	return nil
}

// Show brings the tab from this panel entry in front, whichever pane it is
// in. It reports whether it was open.
func (s *Set) Show(profile string) bool {
	sess, p := s.Locate(profile)
	if sess == nil {
		return false
	}
	s.Focus = s.PaneIndex(p.ID)
	return p.Show(indexOf(p, sess))
}

// ShowKey is Show for the tab with this key.
func (s *Set) ShowKey(key string) bool {
	sess, p := s.locateKey(key)
	if sess == nil {
		return false
	}
	s.Focus = s.PaneIndex(p.ID)
	return p.Show(indexOf(p, sess))
}

func (s *Set) locateKey(key string) (*Session, *Pane) {
	for _, id := range s.order() {
		p := s.PaneByID(id)
		if p == nil {
			continue
		}
		for _, sess := range p.Tabs {
			if sess.Key() == key {
				return sess, p
			}
		}
	}
	return nil, nil
}

// indexOf is where sess sits among the pane's tabs, or -1.
func indexOf(p *Pane, sess *Session) int {
	for i, v := range p.Tabs {
		if v == sess {
			return i
		}
	}
	return -1
}

// Add opens a session in the focused pane.
func (s *Set) Add(sess *Session) { s.AddTo("", sess) }

// AddTo opens a session in the pane with this id, or in the focused one when
// the id is unknown or empty, which is how a restored workspace puts tabs
// back where they were.
func (s *Set) AddTo(id string, sess *Session) {
	p := s.PaneByID(id)
	if p == nil {
		p = s.Focused()
	}
	if p == nil {
		p = s.newPane()
	}
	if sess.key == "" {
		sess.key = s.freeKey(sess.ID())
	}
	p.Add(sess)
	p.fresh = false
	s.Focus = s.PaneIndex(p.ID)
}

// newPane appends an empty pane, outside the layout: the caller names it
// there, so the tree and the set never disagree.
func (s *Set) newPane() *Pane {
	p := &Pane{ID: s.nextID()}
	s.Panes = append(s.Panes, p)
	return p
}

// freeKey is the key a new tab gets: its entry's id, or that id with "#2",
// "#3" … when the entry is already open.
func (s *Set) freeKey(base string) string {
	taken := map[string]bool{}
	for _, sess := range s.All() {
		taken[sess.Key()] = true
	}
	if !taken[base] {
		return base
	}
	for i := 2; ; i++ {
		key := base + "#" + strconv.Itoa(i)
		if !taken[key] {
			return key
		}
	}
}

// Split shares the focused pane in two, the new one empty and in front, and
// reports whether it could: a window with no tab in front has nothing to
// split, and MaxPanes is the limit.
func (s *Set) Split(sideBySide bool) bool {
	cur := s.Focused()
	if cur == nil || cur.At() == nil || len(s.Panes) >= MaxPanes {
		return false
	}
	dir := layout.Col
	if sideBySide {
		dir = layout.Row
	}
	s.ensureLayout()
	// The pane is named in the tree before it joins the set, so a tree that
	// refuses the split leaves no stray pane behind.
	id := s.nextID()
	if !s.Layout.SplitLeaf(cur.ID, id, dir, false) {
		return false
	}
	s.Panes = append(s.Panes, &Pane{ID: id, fresh: true})
	s.Focus = len(s.Panes) - 1
	return true
}

// SplitOf splits the pane with this id, so a click in a pane that is not
// the one the keyboard is in splits what was clicked.
func (s *Set) SplitOf(id string, sideBySide bool) bool {
	at := s.PaneIndex(id)
	if at < 0 {
		return false
	}
	s.Focus = at
	return s.Split(sideBySide)
}

// Unsplit closes the focused pane, giving its tabs to the pane that takes
// its place.
func (s *Set) Unsplit() { s.ClosePane(s.Focus) }

// PrunePanes closes the panes that have no tab, while one pane is left: a
// split whose last session was closed has nothing to show, and the window
// gives the room back to the panes that have something. A pane that was
// split open a moment ago stays, since nothing closes a tab to get there.
// It reports how many panes went.
func (s *Set) PrunePanes() int {
	n := 0
	for i := len(s.Panes) - 1; i >= 0 && len(s.Panes) > 1; i-- {
		p := s.Panes[i]
		if len(p.Tabs) > 0 || p.fresh {
			continue
		}
		s.ensureLayout()
		s.Layout.Remove(p.ID)
		s.Panes = append(s.Panes[:i], s.Panes[i+1:]...)
		if s.Focus > i {
			s.Focus--
		}
		n++
	}
	if s.Focus >= len(s.Panes) {
		s.Focus = len(s.Panes) - 1
	}
	if s.Focus < 0 {
		s.Focus = 0
	}
	return n
}

// ClosePane closes the pane at i: its tabs move to the pane that takes its
// place in the layout, and that pane takes the keyboard. The last pane is
// never closed, so a window always has one.
func (s *Set) ClosePane(i int) {
	p := s.At(i)
	if p == nil || len(s.Panes) < 2 {
		return
	}
	s.ensureLayout()
	to := s.At(0)
	if to == p {
		to = s.At(1)
	}
	s.Layout.Remove(p.ID)
	for _, sess := range p.Tabs {
		to.Add(sess)
	}
	// The tab in front of the closed pane is the one the keyboard lands on,
	// which is what a window closed from it expects to see.
	if n := len(to.Tabs); n > 0 {
		to.Current = n - 1
	}
	s.Panes = append(s.Panes[:i], s.Panes[i+1:]...)
	at := s.PaneIndex(to.ID)
	switch {
	case s.Focus > i:
		s.Focus--
	case s.Focus == i || at >= 0:
		s.Focus = at
	}
	if s.Focus < 0 || s.Focus >= len(s.Panes) {
		s.Focus = 0
	}
}

// ensureLayout keeps the tree in step with the panes: a window that has
// never split gets a leaf, and a pane the tree does not name is added beside
// the first one that it does. Saved trees are read through it too, so a
// stale one cannot hide a pane.
func (s *Set) ensureLayout() {
	if len(s.Panes) == 0 {
		s.Panes = append(s.Panes, &Pane{ID: "p1"})
	}
	if s.Layout == nil {
		s.Layout = layout.Of(s.Panes[0].ID)
	}
	for _, p := range s.Panes {
		if s.Layout.Find(p.ID) != nil {
			continue
		}
		if first := s.Layout.Leaves(); len(first) > 0 {
			s.Layout.SplitLeaf(first[0], p.ID, layout.Row, false)
		}
	}
	s.Layout.Normalize()
}

// CloseTab closes the tab at i of the pane at pane. The pane stays, empty,
// when its last tab goes.
func (s *Set) CloseTab(pane, i int) {
	p := s.At(pane)
	if p == nil || i < 0 || i >= len(p.Tabs) {
		return
	}
	sess := p.Tabs[i]
	p.Tabs = append(p.Tabs[:i], p.Tabs[i+1:]...)
	switch {
	case len(p.Tabs) == 0:
		p.Current = 0
	case p.Current > i:
		p.Current--
	case p.Current == i && p.Current >= len(p.Tabs):
		p.Current = len(p.Tabs) - 1
	}
	sess.Close()
}

// CloseKey closes the tab with this key, wherever it is, and reports whether
// it was open.
func (s *Set) CloseKey(key string) bool {
	sess, p := s.locateKey(key)
	if sess == nil {
		return false
	}
	return s.closeIn(p, sess)
}

// CloseID closes every tab opened from this panel entry, and reports whether
// any was open.
func (s *Set) CloseID(profile string) bool {
	closed := false
	for {
		sess, p := s.Locate(profile)
		if sess == nil {
			return closed
		}
		s.closeIn(p, sess)
		closed = true
	}
}

func (s *Set) closeIn(p *Pane, sess *Session) bool {
	i := indexOf(p, sess)
	if i < 0 {
		return false
	}
	s.CloseTab(s.PaneIndex(p.ID), i)
	return true
}

// CloseCurrent closes the tab in front of the focused pane.
func (s *Set) CloseCurrent() { s.CloseTab(s.Focus, s.Focused().Current) }

// CloseAll closes every tab of every pane, keeping the window's shape.
func (s *Set) CloseAll() {
	for _, p := range s.Panes {
		for _, sess := range p.Tabs {
			sess.Close()
		}
		p.Tabs, p.Current = nil, 0
	}
}

// Snapshot is the window's shape, for a workspace saved to disk.
func (s *Set) Snapshot() Snapshot {
	tabs := make(map[string][]string, len(s.Panes))
	for _, p := range s.Panes {
		ids := make([]string, 0, len(p.Tabs))
		for _, sess := range p.Tabs {
			ids = append(ids, sess.ID())
		}
		tabs[p.ID] = ids
	}
	return Snapshot{Layout: s.Layout.Clone(), Tabs: tabs}
}

// Restore is a window of empty panes in the shape of a saved snapshot. The
// caller opens the tabs each pane held; AddTo puts them back.
func Restore(snap Snapshot) *Set {
	s := &Set{}
	if root := snap.Layout.Normalize(); root != nil {
		s.Layout = root
		for _, id := range root.Leaves() {
			s.Panes = append(s.Panes, &Pane{ID: id})
		}
	}
	if len(s.Panes) == 0 {
		return New()
	}
	return s
}
