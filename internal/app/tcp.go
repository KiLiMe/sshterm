// tcp.go is the raw connection: no protocol above the socket at all, which
// is what a serial-over-TCP, a mud or a hand-typed HTTP request needs.
package app

import (
	"io"
	"net"
	"strconv"
	"time"
)

// connectTCP opens a tab on a plain socket. There is nothing between the
// socket and the terminal, so the line discipline is whatever runs there.
func (a *App) connectTCP(h host, pane string) {
	addr := net.JoinHostPort(h.Host, strconv.Itoa(h.DialPort()))
	a.connectAsync(h, pane, func() (io.ReadWriteCloser, error) {
		return net.DialTimeout("tcp", addr, 20*time.Second)
	})
}
