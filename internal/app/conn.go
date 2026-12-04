package app

import (
	"bytes"
	"errors"
	"io"
	"sync"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/i18n"
	"sshterm/internal/session"

	"sshterm/internal/ui"
)

// Connect opens a tab for h, or shows the one already open.
func (a *App) Connect(h host, password string) {
	a.connect(h, password, false, "")
}

// ConnectNew dials h in another tab, even when one is open: a second
// session on the same host is its own login.
func (a *App) ConnectNew(h host, password string) {
	a.connect(h, password, true, "")
}

// ConnectInto dials h in another tab and puts it in the named pane, which
// is how a restored workspace puts a tab back where it was.
func (a *App) ConnectInto(h host, password, pane string) {
	a.connect(h, password, true, pane)
}

// connect is Connect, with fresh telling whether an open tab satisfies
// the request: it dials off the UI thread and adds the tab once the
// terminal can be built on it. pane names the pane the tab goes to, empty
// for the focused one.
func (a *App) connect(h host, password string, fresh bool, pane string) {
	if password == "" {
		// A password the host kept, when it kept one; asking again is what
		// happens when it did not, or the file came from another account.
		password = a.secretOf(h)
	}
	if !fresh && a.Show(h.ID()) {
		return
	}
	switch h.Protocol {
	case "shell":
		a.startShellHost(h, pane)
		return
	case "telnet":
		a.connectTelnet(h, pane)
		return
	case "serial":
		a.connectSerial(h, pane)
		return
	case "tcp":
		a.connectTCP(h, pane)
		return
	}
	cfg := sshConfig(sshConfigOf(h, password, a.Insecure))
	where := cfg.addr()
	go func() {
		conn, err := dial(cfg)
		// Two failures ask a question instead of opening a tab that only
		// says no: a host key known_hosts lacks or has changed, and a server
		// that wants a password the app has not got.
		if q := dialAsk(h, where, password, nil, err); q != nil {
			a.Do(func() { a.Ask = q })
			return
		}
		a.Win.Update(func() {
			// The card that sent this dial stays up while it runs, so it comes
			// down here, whether the tab it opens works or not.
			a.answered(h)
			a.openSSH(h, pane, conn, err)
		})
	}()
}

// answered takes down the question a dial was started from, once that dial is
// done with: a card stays up while its answer is being dialed (ui.Ask.Busy),
// and only that dial's end takes it down. The host is checked so that a
// question about another host keeps its place.
func (a *App) answered(h host) {
	if a.Ask != nil && a.Ask.Busy && a.Ask.Host.ID() == h.ID() {
		a.Ask = nil
	}
}

// answeredTunnel takes down the card a tunnel's start was asked from, once the
// link it dialed is answered: that card stays up while its answer is out, the
// way a tab's does (App.answered), and the answer here is a link, not a tab.
func (a *App) answeredTunnel(host, listen string) {
	if a.Ask != nil && a.Ask.Busy && a.Ask.TunnelListen == listen && a.Ask.Host.ID() == host {
		a.Ask = nil
	}
}

// dialAsk is the question a dial error calls for, or nil when it calls for
// none: a host key known_hosts lacks or has changed, or a server that wants a
// password the app has not got. s is the tab a reconnect asked from, which the
// answer dials again; nil is a dial opening a tab of its own.
func dialAsk(h host, addr, password string, s *session.Session, err error) *ui.Ask {
	var unknown *unknownHostKey
	if errors.As(err, &unknown) {
		return &ui.Ask{Host: h, Addr: addr, Password: password, Key: unknown, Session: s}
	}
	var changed *changedHostKey
	if errors.As(err, &changed) {
		return &ui.Ask{Host: h, Addr: addr, Password: password, Changed: changed, Session: s}
	}
	if err != nil && wantsPassword(err) {
		q := &ui.Ask{Host: h, Addr: addr, Password: password, Session: s}
		if password != "" {
			q.Err = i18n.T("The server turned that password down.")
		}
		return q
	}
	return nil
}

// openSSH adds the tab of a dialed session, or the one that only says why
// it could not be dialed, and watches the connection for a drop.
func (a *App) openSSH(h host, pane string, conn *sshConn, err error) {
	s := &session.Session{Host: h, Pane: pane}
	if err != nil {
		s.EndWith(i18n.T("Could not connect") + "：" + err.Error())
		a.start(s, terminal.Options{Conn: errorConn(err)})
		return
	}
	// Conn stays nil when the dial failed: it is what tells a tab apart
	// from the one that only shows why it could not open.
	s.Conn = conn
	a.start(s, terminal.Options{Conn: conn})
	a.watchSSH(s, conn)
}

// start builds s's terminal with opts and shows it. Must run on the UI
// thread, since the terminal plugin builds its view there.
func (a *App) start(s *session.Session, opts terminal.Options) {
	a.leavePage()
	a.buildTerm(s, opts)
	a.Tabs.AddTo(s.Pane, s)
}

// connectAsync dials off the UI thread, since a dial can take the better
// part of a minute, and opens the tab once it is done. A dial that fails still
// opens one, so that the terminal says why instead of nothing happening.
func (a *App) connectAsync(h host, pane string, dial func() (io.ReadWriteCloser, error)) {
	go func() {
		conn, err := dial()
		a.Do(func() {
			s := &session.Session{Host: h, Pane: pane}
			if err != nil {
				s.EndWith(i18n.T("Could not connect") + "：" + err.Error())
				a.start(s, terminal.Options{Conn: errorConn(err)})
				return
			}
			s.Conn = conn
			a.start(s, terminal.Options{Conn: conn})
		})
	}()
}

// errorConn shows a dial error in the terminal instead of a window that
// never opens, since the message is what the user needs to fix. It never
// reaches EOF, so the terminal does not take it for a shell that exited.
func errorConn(err error) io.ReadWriteCloser {
	msg := "\r\n\x1b[31m" + err.Error() + "\x1b[0m\r\n\r\n" +
		"Fix the connection and try again.\r\n"
	return &failConn{r: bytes.NewReader([]byte(msg)), done: make(chan struct{})}
}

// failConn holds a message for the terminal to read, then waits: a Conn
// that ends is a shell that exited, which would close the tab.
type failConn struct {
	r    *bytes.Reader
	done chan struct{}
	once sync.Once
}

func (c *failConn) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if errors.Is(err, io.EOF) {
		<-c.done
		return 0, io.EOF
	}
	return n, err
}

func (c *failConn) Write(p []byte) (int, error) { return len(p), nil }

func (c *failConn) Close() error {
	c.once.Do(func() { close(c.done) })
	return nil
}
