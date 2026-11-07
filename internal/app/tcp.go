// tcp.go is the raw connection: no protocol above the socket at all, which
// is what a serial-over-TCP, a mud or a hand-typed HTTP request needs.
package app

import (
	"net"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/session"
)

// connectTCP opens a tab on a plain socket. There is nothing between the
// socket and the terminal, so the line discipline is whatever runs there.
func (a *App) connectTCP(h host, pane string) {
	addr := net.JoinHostPort(h.Host, strconv.Itoa(h.DialPort()))
	go func() {
		conn, err := net.DialTimeout("tcp", addr, 20*time.Second)
		a.Do(func() {
			s := &session.Session{Host: h, Pane: pane}
			if err != nil {
				a.start(s, terminal.Options{Conn: errorConn(err)})
				return
			}
			s.Conn = conn
			a.start(s, terminal.Options{Conn: conn})
		})
	}()
}
