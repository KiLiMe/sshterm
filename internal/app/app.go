package app

import (
	"github.com/egoist/mygo"

	"sshterm/internal/session"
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
	a.Win.Update(fn)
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
}
