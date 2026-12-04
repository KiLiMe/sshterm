package app

import (
	"log"
	"time"

	"sshterm/internal/session"
)

// redial tries the dial of a session again after its connection went away,
// keeping the tab where it was, and gives up after a few tries so a server
// that stays down does not keep the app busy. It is dialOnce, waited for.
func (a *App) redial(s *session.Session, tries int) {
	go func() {
		for i, wait := range []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second} {
			time.Sleep(wait)
			if s.IsClosed() {
				return
			}
			a.Do(func() {
				s.SetRetrying(i + 1)
				a.SyncTitle()
			})
			if err := a.dialOnce(s, ""); err != nil {
				log.Printf("ssh %s: redial: %v", s.Host.Label(), err)
				continue
			}
			return
		}
		a.dialDone(s)
	}()
}

// dialDone gives up the dial to someone else: the session is dead and needs
// a hand.
func (a *App) dialDone(s *session.Session) {
	a.releaseRedial(s)
	a.Do(func() {
		s.SetRetrying(0)
		a.SyncTitle()
	})
}

// dropped is what a session does when its connection ends: a host that the
// user did not close dials again, a few times, while the setting says so.
// The local shell is not dialed at all, and one that exits on purpose is
// not a drop.
func (a *App) dropped(s *session.Session) {
	if s.Host.Host == "" || s.IsClosed() {
		return
	}
	// A telnet server or a serial device is not dialed again on its own:
	// there is no host key and no password to retry, so a closed one stays
	// closed.
	if !s.Host.IsSSH() {
		return
	}
	if !a.Settings.ReconnectOn() {
		return
	}
	// Three tries with a backoff: a laptop that wakes, or a server that
	// restarts, comes back within that; one that does not needs a hand.
	if s.Redials() >= 3 {
		return
	}
	// One dial at a time: the wait that follows a redial reports a drop of
	// its own, and two loops would double every try.
	if !a.holdRedial(s) {
		return
	}
	a.redial(s, s.Redials()+1)
}
