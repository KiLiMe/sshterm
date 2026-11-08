package app

import (
	"log"
	"time"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/session"
)

// redial opens the session again in its own tab after the connection went
// away, keeping the tab where it was, and gives up after a few tries so a
// server that stays down does not keep the app busy.
func (a *App) redial(s *session.Session, h host, tries int) {
	cfg := sshConfig(sshConfigOf(h, a.secretOf(h), a.Insecure))
	go func() {
		for i, wait := range []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second} {
			time.Sleep(wait)
			if s.IsClosed() {
				return
			}
			a.Do(func() {
				s.SetRetrying(i + 1)
				a.SyncTitle(s)
			})
			conn, err := dial(cfg)
			if err != nil {
				log.Printf("ssh %s: redial: %v", h.Label(), err)
				continue
			}
			a.Do(func() { a.revive(s, conn) })
			return
		}
		a.dialDone(s)
	}()
}

// dialDone gives up the dial to someone else: the session is dead and needs
// a hand.
func (a *App) dialDone(s *session.Session) {
	a.redialMu.Lock()
	delete(a.redialing, s)
	a.redialMu.Unlock()
	a.Do(func() {
		s.SetRetrying(0)
		a.SyncTitle(s)
	})
}

// revive puts a new connection in the tab that lost its own: the terminal
// is built again on it, since a terminal cannot be shown twice.
func (a *App) revive(s *session.Session, conn *sshConn) {
	a.redialMu.Lock()
	delete(a.redialing, s)
	a.redialMu.Unlock()
	if s.IsClosed() {
		conn.Close()
		return
	}
	if s.Term != nil {
		s.Term.Close()
	}
	s.SetRetrying(0)
	s.Revive()
	s.Conn = conn
	a.buildTerm(s, terminal.Options{Conn: conn})
	a.openForwards(s)
	a.Invalidate()
	go func() {
		dropped := conn.wait() != nil
		if dropped && !s.IsClosed() {
			log.Printf("ssh %s: the connection dropped again", s.Host.Label())
		}
		a.Do(func() {
			s.SetDead()
			a.Invalidate()
			if dropped {
				a.dropped(s)
			}
		})
	}()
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
	if s.Host.Protocol != "" && s.Host.Protocol != "ssh" {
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
	a.redialMu.Lock()
	if a.redialing == nil {
		a.redialing = map[*session.Session]bool{}
	}
	if a.redialing[s] {
		a.redialMu.Unlock()
		return
	}
	a.redialing[s] = true
	a.redialMu.Unlock()
	a.redial(s, s.Host, s.Redials()+1)
}
