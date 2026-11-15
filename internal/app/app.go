package app

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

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
	// dialog is the window the connection dialog has to itself, nil while
	// it is shut. It is a window of its own so it can be moved anywhere,
	// even past the edge of the screen, as the dialogs of other terminal
	// apps can.
	dialog *mygo.Window

	// filesChan is where the next listing goes, for the control interface,
	// which has no frame to wait for. It is touched on the UI thread only.
	filesChan chan ui.Files

	// searchSeq counts the searches of the file view, so that a walk that
	// comes back late does not paint over a newer one.
	searchSeq int

	// redialing is the sessions with a dial running, so that a drop that
	// comes while one is in flight does not start another.
	redialMu  sync.Mutex
	redialing map[*session.Session]bool

	// raw is the connection under each terminal's, so that a broadcast
	// writes once and does not loop back through the relay. UI thread only.
	raw   map[*session.Session]io.Writer
	rawMu sync.RWMutex

	// forwards are the tunnels each session opened, closed with it. UI
	// thread only.
	forwards map[*session.Session][]*forwarder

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
		fn()
		return
	}
	a.Win.Update(func() {
		fn()
		if a.dialog != nil {
			a.dialog.Invalidate()
		}
	})
}

// SyncTitle puts the active session's remote title in the title bar.
func (a *App) SyncTitle(s *session.Session) {
	title := "sshterm"
	if s != nil {
		if t := s.RemoteTitle(); t != "" {
			title = t + " — sshterm"
		}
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
	if a.dialog != nil {
		a.dialog.Invalidate()
	}
}

// openDialog opens the connection dialog in a window of its own, modal to
// the window that asked for it: it stays above that window, and closes
// with it.
func (a *App) openDialog() {
	if a.Win == nil {
		return
	}
	if a.dialog != nil {
		a.dialog.SetTitle(a.DialogTitle())
		a.dialog.Focus()
		return
	}
	a.dialog = mygo.NewWindow(mygo.WindowOptions{
		Title:     a.DialogTitle(),
		Width:     720,
		Height:    540,
		MinWidth:  520,
		MinHeight: 360,
		Parent:    a.Win,
		Modal:     true,
		// The dialog draws its own bar, as the main window does, so the
		// window brings no title bar and no buttons of its own: one ✕ in
		// the bar, in the theme of the app.
		TitleBarStyle:     mygo.TitleBarHidden,
		TitleBarHeight:    40,
		HideWindowButtons: true,
		// Where the dialog was left is where it opens again, even off the
		// screen.
		StateKey: "connection-dialog",
		Content: myui.View(func(c *myui.Context) {
			ui.DialogView(c, a.State)
		}),
	})
	// Closing the window, by its own button or by ours, is the same thing
	// as cancelling the dialog.
	a.dialog.OnClosed(func() {
		a.dialog = nil
		// Every card that fills the window is dropped with it, or the
		// window would be gone while the state still says it is open.
		a.Adding, a.Managing, a.SettingsOpen, a.About, a.Ask = false, false, false, false, nil
		a.Invalidate()
	})
}

// closeDialog closes the dialog's window, if it is open.
func (a *App) closeDialog() {
	w := a.dialog
	a.dialog = nil
	if w != nil {
		w.Close()
	}
}
