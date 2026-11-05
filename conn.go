package main

import (
	"bytes"
	"errors"
	"io"
	"log"
	"sync"

	"github.com/egoist/mygo/plugins/terminal"
)

// openLocal opens a tab of the local shell, or shows the one open.
func (a *app) openLocal() {
	for i, s := range a.sessions {
		if s.host.Host == "" {
			a.current = i
			return
		}
	}
	a.start(&session{host: host{Name: "Local shell"}}, terminal.Options{})
}

// connect opens a tab for h, or shows the one already open, dialing off
// the UI thread and adding the tab once the terminal can be built on it.
func (a *app) connect(h host, password string) {
	if password == "" {
		// A password the host kept, when it kept one; asking again is what
		// happens when it did not, or the file came from another account.
		password = h.savedPassword()
	}
	for i, s := range a.sessions {
		if s.host.id() == h.id() {
			a.current = i
			return
		}
	}
	cfg := sshConfig(h.config(password, a.insecure))
	where := cfg.addr()
	go func() {
		conn, err := dial(cfg)
		// Two failures ask a question instead of opening a tab that only
		// says no: a host key known_hosts lacks, and a server that wants a
		// password the app has not got.
		var unknown *unknownHostKey
		if errors.As(err, &unknown) {
			a.do(func() { a.ask = &ask{host: h, addr: where, password: password, key: unknown} })
			return
		}
		if err != nil && wantsPassword(err) {
			a.do(func() {
				q := &ask{host: h, addr: where, password: password}
				if password != "" {
					q.err = "The server turned that password down."
				}
				a.ask = q
			})
			return
		}
		a.win.Update(func() {
			s := &session{host: h, conn: conn}
			if err != nil {
				a.start(s, terminal.Options{Conn: errorConn(err)})
				return
			}
			a.start(s, terminal.Options{Conn: conn})
			go func() {
				if err := conn.wait(); err != nil && !s.isClosed() {
					log.Printf("ssh %s: %v", h.label(), err)
				}
				s.setDead()
				a.invalidate()
			}()
		})
	}()
}

// start builds s's terminal with opts and shows it. Must run on the UI
// thread, since the terminal plugin builds its view there.
func (a *app) start(s *session, opts terminal.Options) {
	// The terminal answers a program's color questions (OSC 4, 10, 11,
	// 12), so it needs the colors before the first frame draws, not after.
	if opts.Theme == nil {
		if a.dark {
			opts.Theme = terminal.DarkTheme()
		} else {
			opts.Theme = terminal.LightTheme()
		}
	}
	opts.OnTitle = func(title string) {
		s.setTitle(title)
		a.invalidate()
	}
	opts.OnExit = func(int) {
		s.setDead()
		a.invalidate()
	}
	term, err := terminal.New(opts)
	if err != nil {
		term, err = terminal.New(terminal.Options{Conn: errorConn(err)})
		if err != nil {
			log.Printf("terminal: %v", err)
			return
		}
	}
	s.term = term
	a.sessions = append(a.sessions, s)
	a.current = len(a.sessions) - 1
}

// closeCurrent closes the tab in front.
func (a *app) closeCurrent() {
	i := a.current
	if i < 0 || i >= len(a.sessions) {
		return
	}
	s := a.sessions[i]
	s.setClosed()
	s.term.Close()
	if s.conn != nil {
		s.conn.Close()
	}
	a.sessions = append(a.sessions[:i], a.sessions[i+1:]...)
	if a.current >= len(a.sessions) {
		a.current = len(a.sessions) - 1
	}
	if a.current < 0 {
		a.current = 0
	}
	// The sidebar selection still names the tab that just closed; clear it
	// so this frame's dispatch does not reopen it, while a later click on
	// the same host still counts as a change.
	if a.sel == s.id() {
		a.sel = ""
		a.handled = ""
	}
}

// closeAll closes every tab, on the way out of the window.
func (a *app) closeAll() {
	for _, s := range a.sessions {
		s.term.Close()
		if s.conn != nil {
			s.conn.Close()
		}
	}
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
