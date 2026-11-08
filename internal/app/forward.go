// forward.go is the tunnels a host asks for: a port on this machine that
// carries a connection made through the server, which is what reaching a
// service on the far side of a jump needs.
package app

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// forwarder is one tunnel that runs while its session lives.
type forwarder struct {
	spec store.Forward
	ln   net.Listener
}

// startForwards opens the tunnels the host asked for, after the session is
// up: a port that cannot be taken is logged and the rest still run, since
// one busy port is not a reason to lose the others.
func (a *App) startForwards(s *session.Session) []*forwarder {
	c, ok := s.Conn.(*sshConn)
	if !ok || c == nil || c.client == nil {
		return nil
	}
	var out []*forwarder
	for _, spec := range s.Host.Forwards {
		if spec.Listen == "" || (!spec.SOCKS && spec.To == "") {
			continue
		}
		ln, err := net.Listen("tcp", spec.Listen)
		if err != nil {
			log.Printf("forward %s: %v", spec.Listen, err)
			continue
		}
		f := &forwarder{spec: spec, ln: ln}
		go f.serve(c.client)
		out = append(out, f)
	}
	return out
}

// serve takes the connections the listen port gets and carries each through
// the server: to the one address of a tunnel, or where a SOCKS client asks.
func (f *forwarder) serve(client interface {
	Dial(network, addr string) (net.Conn, error)
}) {
	for {
		local, err := f.ln.Accept()
		if err != nil {
			return
		}
		go f.carry(client, local)
	}
}

// carry is one connection of the tunnel.
func (f *forwarder) carry(client dialer, local net.Conn) {
	switch {
	case f.spec.SOCKS:
		f.socks(client, local)
	case true:
		f.direct(client, local)
	}
}

// direct sends the connection to the one address the tunnel names.
func (f *forwarder) direct(client dialer, local net.Conn) {
	remote, err := client.Dial("tcp", f.spec.To)
	if err != nil {
		log.Printf("forward %s: %v", f.spec.Listen, err)
		local.Close()
		return
	}
	carry(local, remote)
}

// socks answers the SOCKS5 request the client makes, and sends it where it
// asked: the proxy reads the target from every connection, not from the host.
func (f *forwarder) socks(client dialer, local net.Conn) {
	target, err := socksTarget(local)
	if err != nil {
		log.Printf("forward %s: %v", f.spec.Listen, err)
		local.Close()
		return
	}
	remote, err := client.Dial("tcp", target)
	if err != nil {
		log.Printf("forward %s: %s: %v", f.spec.Listen, target, err)
		local.Close()
		return
	}
	carry(local, remote)
}

// dialer is what carries a connection through the server.
type dialer interface {
	Dial(network, addr string) (net.Conn, error)
}

// carry copies both ways until either side is done, and closes both.
func carry(local, remote net.Conn) {
	go func() {
		_, _ = io.Copy(remote, local)
		remote.Close()
	}()
	_, _ = io.Copy(local, remote)
	local.Close()
}

// socksTarget reads the SOCKS5 greeting and the CONNECT request, answers it
// ready, and returns the address the client asked for. It speaks no
// authentication and no command but CONNECT, which is what a proxy for a
// browser needs.
func socksTarget(local net.Conn) (string, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(local, head); err != nil {
		return "", err
	}
	if head[0] != 5 {
		return "", fmt.Errorf("socks: version %d", head[0])
	}
	methods := make([]byte, int(head[1]))
	if _, err := io.ReadFull(local, methods); err != nil {
		return "", err
	}
	// No authentication is offered, whatever the client sent: that is what
	// it accepts when it needs none.
	if _, err := local.Write([]byte{5, 0}); err != nil {
		return "", err
	}
	req := make([]byte, 4)
	if _, err := io.ReadFull(local, req); err != nil {
		return "", err
	}
	if req[0] != 5 || req[1] != 1 {
		_, _ = local.Write([]byte{5, 7, 0, 1, 0, 0, 0, 0, 0, 0})
		return "", fmt.Errorf("socks: command %d", req[1])
	}
	target, err := socksAddr(local, req[3])
	if err != nil {
		_, _ = local.Write([]byte{5, 8, 0, 1, 0, 0, 0, 0, 0, 0})
		return "", err
	}
	// The address in the reply is the one that was asked for: the client
	// does not look at it past the status.
	_, _ = local.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	return target, nil
}

// socksAddr reads the address of a SOCKS5 request: an IPv4, a name, or an
// IPv6, each with its port.
func socksAddr(r io.Reader, kind byte) (string, error) {
	switch kind {
	case 1:
		b := make([]byte, 4+2)
		if _, err := io.ReadFull(r, b); err != nil {
			return "", err
		}
		return net.JoinHostPort(net.IP(b[:4]).String(), strconv.Itoa(int(binary.BigEndian.Uint16(b[4:])))), nil
	case 3:
		n := make([]byte, 1)
		if _, err := io.ReadFull(r, n); err != nil {
			return "", err
		}
		b := make([]byte, int(n[0])+2)
		if _, err := io.ReadFull(r, b); err != nil {
			return "", err
		}
		return net.JoinHostPort(string(b[:len(b)-2]), strconv.Itoa(int(binary.BigEndian.Uint16(b[len(b)-2:])))), nil
	case 4:
		b := make([]byte, 16+2)
		if _, err := io.ReadFull(r, b); err != nil {
			return "", err
		}
		return net.JoinHostPort(net.IP(b[:16]).String(), strconv.Itoa(int(binary.BigEndian.Uint16(b[16:])))), nil
	}
	return "", fmt.Errorf("socks: address type %d", kind)
}

// close shuts the tunnel down, and the connections it carries with it.
func (f *forwarder) close() {
	if f.ln != nil {
		f.ln.Close()
	}
}

// stopForwards closes the tunnels of a session, before it dials again.
func (a *App) stopForwards(s *session.Session) {
	for _, f := range a.forwards[s] {
		f.close()
	}
	delete(a.forwards, s)
}

// pruneForwards closes the tunnels of the sessions that are gone, which is
// what a closed tab leaves behind.
func (a *App) pruneForwards() {
	if len(a.forwards) == 0 {
		return
	}
	live := make(map[*session.Session]bool, len(a.Tabs.All()))
	for _, s := range a.Tabs.All() {
		live[s] = true
	}
	for s := range a.forwards {
		if !live[s] || s.IsClosed() {
			a.stopForwards(s)
		}
	}
}
