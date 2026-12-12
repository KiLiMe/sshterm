// Package app is the machine side of the window: it dials the connections,
// keeps the store, the vault and the processes, and answers the window's
// requests through ui.Actions.
//
// It imports internal/ui (never the other way round), so the window's own
// drawing cannot reach in here: a command the window runs is one line of
// Actions and one method on App.
//
// Go links a package whole, so the files below are boundaries for reading, not
// for loading: conn.go dials, sshauth.go decides how a dial proves who it is,
// tunnel*.go is the tunnels, term.go builds the terminal a session draws in.
package app

import (
	"context"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// App is the window: the state the interface draws, and the window it
// draws it in.
type App struct {
	*ui.State
	Win      *mygo.Window
	Insecure bool
	// winTitle is the window title last set, so it changes only when the
	// remote title does.
	winTitle string
	// caption is the title bar's colors last set, so they are handed to the
	// desktop only when the theme changes.
	caption [4]uint32
	// menus is the appearance last handed to mygo for the popup menus it
	// draws, which are the desktop's: the same guard as caption.
	menus mygo.ThemeSource
	// forms are the windows the app opens beside the session, by name: see
	// forms.go. A form's window is the only record that it is open.
	forms map[form]*mygo.Window

	// resetting is a window on its way out after the settings file was
	// deleted: it writes nothing back, or the next run would read the old
	// settings again.
	resetting bool

	// filesChan is where the next listing goes, for the control interface,
	// which has no frame to wait for. It is touched on the UI thread only.
	filesChan chan ui.Files

	// searchSeq counts the searches of the file view, so that a walk that
	// comes back late does not paint over a newer one.
	searchSeq int
	dirSeq    int

	searchSession *session.Session // source of the content search
	editorSession *session.Session // source of the open document

	// redialing is the sessions with a dial running, so that a drop that
	// comes while one is in flight does not start another.
	redialMu  sync.Mutex
	redialing map[*session.Session]bool

	// links are the connections the hosts' tunnels borrow, one per host,
	// opened when a tunnel asks for one and closed with the last of them. They
	// are the tunnels' own: a tab closed does not close them. UI thread only.
	links map[string]*link

	// runs are the tunnels each host runs now, by host id: which ones took
	// their port and which are waiting for the link. UI thread only.
	runs map[string]*running

	// uiQueue is where Do puts its callback while there is no window: a test's
	// stand-in for the window's thread, so that what a dial goroutine changes
	// stays on the one goroutine that drains it. Nil in a run.
	uiQueue chan func()

	// Triggers are what the output of a session is matched against, and
	// lineBuf is what of that output has not made a line yet. Both are
	// touched off the UI thread, hence lineMu for the buffers.
	Triggers []store.Trigger
	trigMu   sync.RWMutex
	lineMu   sync.Mutex
	lineBuf  map[string][]byte

	// history is the lines typed into each session, and typing is what of
	// the line in progress has not ended yet. Both are touched off the UI
	// thread, since a keypress reads them.
	histMu  sync.Mutex
	history map[string][]string
	typing  map[string][]byte

	// vault is the master password of this run, empty while the window is
	// locked; password reads happen off the UI thread, hence vaultMu.
	vaultMu sync.Mutex
	vault   string
	// fired is the once-only triggers that ran in a session already, and
	// lastFire when each pattern last fired, for the cool-down that keeps a
	// command's echo and its output from firing twice.
	fired    map[string]bool
	lastFire map[string]time.Time

	// trStops is how to stop each transfer still in flight, keyed by its
	// id: a cancel comes from the UI thread while the copy runs elsewhere,
	// hence trMu. The list itself (ui.Transfers) is the UI thread's.
	trMu    sync.Mutex
	trStops map[int]context.CancelFunc
	// trGates is the door each copy in flight waits behind while it is
	// paused, keyed by its id, guarded by the same lock.
	trGates      map[int]*gate
	nextTransfer int
}

// Quit closes the window, which ends the program.
func (a *App) Quit() { a.Win.Close() }

// Do runs fn on the UI thread and redraws, which a click handler needs:
// it runs after the frame it was built in, so the change it makes is not
// on screen until something asks for a frame.
func (a *App) Do(fn func()) {
	if a.Win == nil {
		// No window yet (the first frame is built inside NewWindow) or none at
		// all (a test): fn runs where the caller stands. A test that stands in
		// for the window's thread hands over a queue, and then it runs there
		// instead — a link is written from the goroutine that dialed it, and
		// that is a race only the window's own thread rules out.
		if a.uiQueue != nil {
			a.uiQueue <- fn
			return
		}
		fn()
		return
	}
	a.Win.Update(func() {
		fn()
		a.invalidateForms()
	})
}

// SyncTitle puts the session in front in the window's own title: the window
// keeps the system's title bar, so this is the only place the session is named
// above the menus, which have no title of their own.
func (a *App) SyncTitle() {
	title := a.TitleText()
	if title != "sshterm" {
		title += " — sshterm"
	}
	if a.Win == nil {
		// The first frame is built inside NewWindow, before it returns.
		return
	}
	if title == a.winTitle {
		return
	}
	a.winTitle = title
	a.Win.SetTitle(title)
}

// Invalidate asks for the next frame, which a change made outside a click
// handler needs.
func (a *App) Invalidate() {
	if a.Win != nil {
		a.Win.Invalidate()
	}
	a.invalidateForms()
}
