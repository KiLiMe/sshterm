// reconnect.go dials again a session that ended, in the tab it already has:
// the banner over its terminal, the tab's menu and the palette come here, and
// the automatic retry of redial.go is the same one attempt, repeated.
package app

import (
	"errors"
	"io"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
)

// Reconnect dials the session in front again, in its own tab.
func (a *App) Reconnect() {
	if s := a.Active(); s != nil {
		a.reconnect(s)
	}
}

// ReconnectTab is Reconnect for one tab: the banner over a terminal that is
// not the one in front still has to dial its own session.
func (a *App) ReconnectTab(pi, ti int) {
	p := a.PaneAt(pi)
	if p == nil || ti < 0 || ti >= len(p.Tabs) {
		return
	}
	a.reconnect(p.Tabs[ti])
}

// ReconnectWith dials s again with the password the prompt just took, in the
// tab s already has: a reconnect that stopped at a question comes back to its
// own tab, not to a new one.
func (a *App) ReconnectWith(s *session.Session, password string) {
	a.reconnectWith(s, password)
}

// reconnect opens s again, at once and off the UI thread: the tab keeps its
// place and its name, and a dial that fails is one more ending to read.
func (a *App) reconnect(s *session.Session) { a.reconnectWith(s, "") }

// reconnectWith is reconnect with a password the host does not have: empty
// keeps whatever it has.
func (a *App) reconnectWith(s *session.Session, password string) {
	if s.IsClosed() || !a.holdRedial(s) {
		return
	}
	a.Do(func() {
		// A person asking by hand starts the count of automatic tries over:
		// the count is about a link that keeps dropping on its own.
		s.Forgive()
		s.SetRetrying(1)
		a.SyncTitle()
	})
	go func() {
		err := a.dialOnce(s, password)
		if err == nil {
			a.Do(func() { a.answered(s.Host) })
			return
		}
		log.Printf("dial %s: reconnect: %v", s.Host.Label(), err)
		a.Do(func() {
			// The card that sent this dial stays up while it runs.
			a.answered(s.Host)
			a.releaseRedial(s)
			s.SetRetrying(0)
			// A password the host has not got, or a host key there is no
			// record of, is a question in the tab's own frame: the answer
			// dials this tab again, where the banner only said what failed.
			if q := dialAsk(s.Host, sshConfig(sshConfigOf(s.Host, password, a.Insecure)).addr(), password, s, err); q != nil {
				a.Ask = q
				a.SyncTitle()
				a.Invalidate()
				return
			}
			s.EndWith(i18n.T("Could not reconnect") + "：" + err.Error())
			a.SyncTitle()
			a.Invalidate()
		})
	}()
}

// dialOnce opens s again, once, and puts the new connection in its tab: it
// runs off the UI thread, and nil means the tab has a session again. A
// password the prompt just took wins over the one the host kept.
func (a *App) dialOnce(s *session.Session, password string) error {
	h := s.Host
	switch {
	case s.IsLocal() || h.Protocol == "shell":
		opts := a.shellHostOptions(h)
		a.Do(func() { a.revive(s, nil, opts) })
	case h.Protocol == "telnet":
		conn, err := dialTelnet(net.JoinHostPort(h.Host, strconv.Itoa(h.DialPort())))
		if err != nil {
			return err
		}
		a.Do(func() { a.revive(s, conn, terminal.Options{Conn: conn}) })
	case h.Protocol == "serial":
		conn, err := dialSerial(h)
		if err != nil {
			return err
		}
		a.Do(func() { a.revive(s, conn, terminal.Options{Conn: conn}) })
	case h.Protocol == "tcp":
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(h.Host, strconv.Itoa(h.DialPort())), 20*time.Second)
		if err != nil {
			return err
		}
		a.Do(func() { a.revive(s, conn, terminal.Options{Conn: conn}) })
	default:
		if password == "" {
			password = a.secretOf(h)
		}
		conn, err := dial(sshConfig(sshConfigOf(h, password, a.Insecure)))
		if err != nil {
			return err
		}
		a.Do(func() { a.revive(s, conn, terminal.Options{Conn: conn}) })
	}
	return nil
}

// revive puts a connection — nil for a program that has none — into the tab
// that lost its own: the terminal is built again on it, since a terminal
// cannot be shown twice. A session that keeps dropping comes back this way,
// which is why the tab is never taken down and put up again.
func (a *App) revive(s *session.Session, conn io.ReadWriteCloser, opts terminal.Options) {
	a.releaseRedial(s)
	if s.IsClosed() {
		if conn != nil {
			_ = conn.Close()
		}
		return
	}
	if s.Term != nil {
		s.Term.Close()
	}
	s.SetRetrying(0)
	s.Revive()
	s.Conn = conn
	a.buildTerm(s, opts)
	a.SyncTitle()
	a.Invalidate()
	if sc, ok := conn.(*sshConn); ok {
		a.watchSSH(s, sc)
	}
}

// watchSSH records how an SSH session ends: the connection's error is what the
// banner shows, and the session dials again when the settings say so.
func (a *App) watchSSH(s *session.Session, conn *sshConn) {
	go func() {
		err := conn.wait()
		dropped := err != nil && !s.IsClosed()
		if dropped {
			log.Printf("ssh %s: %v", s.Host.Label(), err)
		}
		a.Do(func() {
			// 断开会话 closed the connection on purpose: the tab already
			// says so, and a drop that was asked for is not dialed again.
			if s.Detached() {
				s.SetDetached(false)
				a.SyncTitle()
				a.Invalidate()
				return
			}
			if dropped {
				s.EndWith(endText(err))
			} else {
				s.SetDead()
			}
			a.SyncTitle()
			a.Invalidate()
			if dropped {
				a.dropped(s)
			}
		})
	}()
}

// endText is why a connection ended, in the words the banner shows: what the
// reader got, or a plain statement when the far end simply closed.
func endText(err error) string {
	if err == nil || errors.Is(err, io.EOF) {
		return i18n.T("The connection ended")
	}
	return err.Error()
}

// reportsItsOwnEnd reports whether the connection, not the program, says how
// the session ended: an SSH session is watched for its drop, so its exit code
// would only repeat what the connection already told.
func reportsItsOwnEnd(s *session.Session) bool {
	return s.Host.Protocol == "" && s.Host.Host != ""
}

// staleExit reports whether the exit of self says nothing about s: a reconnect
// builds another terminal for the tab and closes the one it replaces, whose
// reader then reports an exit of its own — of a terminal the tab no longer
// shows. Self is nil while the terminal is still being built, and then the exit
// is that session's own: nothing has replaced it yet.
func staleExit(s *session.Session, self *terminal.Terminal) bool {
	return self != nil && s.Term != session.Terminal(self)
}

// holdRedial marks the one dial a session may have at a time: the wait that
// follows a redial reports a drop of its own, and two loops would double
// every try.
func (a *App) holdRedial(s *session.Session) bool {
	a.redialMu.Lock()
	defer a.redialMu.Unlock()
	if a.redialing == nil {
		a.redialing = map[*session.Session]bool{}
	}
	if a.redialing[s] {
		return false
	}
	a.redialing[s] = true
	return true
}

// releaseRedial lets the next dial of s start.
func (a *App) releaseRedial(s *session.Session) {
	a.redialMu.Lock()
	delete(a.redialing, s)
	a.redialMu.Unlock()
}
