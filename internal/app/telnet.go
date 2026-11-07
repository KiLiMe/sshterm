// telnet.go is the plain telnet side: a TCP connection whose bytes are
// unescaped as they come in, and whose option requests are all turned down,
// which is all a terminal of this kind needs from a telnet server.
package app

import (
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/session"
)

// The telnet commands, as RFC 854 names them.
const (
	iac  = 255
	dont = 254
	do   = 253
	wont = 252
	will = 251
)

// telnetConn is a telnet session as a terminal reads and writes it: option
// requests are refused and dropped, and a literal 0xFF on the way out is
// escaped, so what the terminal sees is the program's own bytes.
type telnetConn struct {
	net.Conn
	mu    sync.Mutex
	state byte
	cmd   byte
	// out holds what was decoded but not read yet: one read of the socket
	// decodes to more than the caller asks for.
	out []byte
}

// dialTelnet opens a telnet session to addr.
func dialTelnet(addr string) (net.Conn, error) {
	c, err := net.DialTimeout("tcp", addr, 20*time.Second)
	if err != nil {
		return nil, err
	}
	return &telnetConn{Conn: c}, nil
}

// Read answers the terminal with the bytes of the session, telnet commands
// taken out.
func (c *telnetConn) Read(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.out) == 0 {
		buf := make([]byte, 4096)
		n, err := c.Conn.Read(buf)
		if n > 0 {
			c.decode(buf[:n])
		}
		if err != nil {
			if len(c.out) == 0 {
				return 0, err
			}
			break
		}
	}
	n := copy(p, c.out)
	c.out = c.out[n:]
	return n, nil
}

// Write sends what was typed, an 0xFF doubled so the server reads one.
func (c *telnetConn) Write(p []byte) (int, error) {
	esc := make([]byte, 0, len(p)+8)
	for _, b := range p {
		esc = append(esc, b)
		if b == iac {
			esc = append(esc, iac)
		}
	}
	if _, err := c.Conn.Write(esc); err != nil {
		return 0, err
	}
	return len(p), nil
}

// decode takes the telnet commands out of what came off the socket and
// refuses every option, which is what a terminal that has none does.
func (c *telnetConn) decode(b []byte) {
	for _, ch := range b {
		switch c.state {
		case 0:
			if ch == iac {
				c.state = 1
				continue
			}
			c.out = append(c.out, ch)
		case 1:
			switch ch {
			case iac:
				c.out = append(c.out, iac)
				c.state = 0
			case will, wont, do, dont:
				c.cmd = ch
				c.state = 2
			default:
				// A two-byte command, like NOP or GA: nothing to pass on.
				c.state = 0
			}
		case 2:
			switch c.cmd {
			case will:
				c.send(dont, ch)
			case do:
				c.send(wont, ch)
			}
			c.state = 0
		}
	}
}

// send writes one three-byte command.
func (c *telnetConn) send(cmd, opt byte) {
	_, _ = c.Conn.Write([]byte{iac, cmd, opt})
}

// connectTelnet opens a tab on a plain telnet server: no SSH, no host key,
// no SFTP, just the bytes.
func (a *App) connectTelnet(h host, pane string) {
	addr := net.JoinHostPort(h.Host, strconv.Itoa(h.DialPort()))
	go func() {
		conn, err := dialTelnet(addr)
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
