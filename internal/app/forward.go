// forward.go is the tunnels a host asks for: a port that carries a
// connection through the server, which is what reaching a service on the far
// side of a jump needs. The port is on this machine, unless the tunnel is a
// remote one and the server listens instead.
package app

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/crypto/ssh"

	"sshterm/internal/store"
)

// The codes a tunnel says why it carries nothing with, so that what reads one
// maps a code to words instead of reading an error string.
const (
	codePortInUse         = "E_PORT_IN_USE"
	codeListenDenied      = "E_LISTEN_DENIED"
	codeForwardDenied     = "E_FORWARD_DENIED"
	codeTargetUnreachable = "E_TARGET_UNREACHABLE"
	// codeLinkFailed is the tunnel's reason when the connection it would run
	// on could not be made: the tunnel is not at fault, the host is.
	codeLinkFailed = "E_NO_LINK"
	// codeNoCreds is the tunnel's reason when the host has nothing to log in
	// with — no key it can read, no password anyone kept. It is the one way a
	// link fails that a question can mend, so it is a code of its own: the
	// tunnel asks for the password instead of only saying it cannot connect
	// (ADR-66).
	codeNoCreds = "E_NO_CREDS"
)

// forwarder is one tunnel that runs on the link of its host: it is either
// listening, or it says why it is not: a port another program has taken is a
// thing to show, not a line in the log.
type forwarder struct {
	spec  store.Forward
	ln    net.Listener
	code  string // why it carries nothing, empty while it listens
	err   error
	since time.Time
	// failed counts the connections that could not be carried to where they
	// pointed, while the tunnel itself is up.
	failed atomic.Int64
}

// at is where the tunnel listens now: the address it asked for, except that a
// port of 0 was answered with one the system picked.
func (f *forwarder) at() string {
	if f.ln != nil {
		return f.ln.Addr().String()
	}
	return f.spec.Listen
}

// openForward takes the port the tunnel wants: this machine's for a tunnel
// to the far side, the server's for a remote one.
func openForward(client *ssh.Client, spec store.Forward) (net.Listener, error) {
	if spec.Remote {
		return client.Listen("tcp", spec.Listen)
	}
	return net.Listen("tcp", spec.Listen)
}

// listenCode says why a port could not be taken: another program holds it,
// the server turned the forward down, or this user may not take it.
func listenCode(err error) string {
	switch {
	case errors.Is(err, syscall.EADDRINUSE), errors.Is(err, syscall.Errno(10048)): // 10048 is Windows' addrinuse
		return codePortInUse
	case strings.Contains(err.Error(), "tcpip-forward request denied"):
		return codeForwardDenied
	}
	return codeListenDenied
}

// serve takes the connections the listener gets and carries each through the
// server: to the one address of a tunnel, or where a SOCKS client asks. A
// remote tunnel goes the other way: a connection the server took is carried
// to where this machine reaches it.
func (f *forwarder) serve(client interface {
	Dial(network, addr string) (net.Conn, error)
}) {
	for {
		local, err := f.ln.Accept()
		if err != nil {
			return
		}
		if f.spec.Remote {
			go f.toLocal(local)
			continue
		}
		go f.carry(client, local)
	}
}

// toLocal sends a connection the server took on to the address the tunnel
// names, from this machine: that is what a remote tunnel is for.
func (f *forwarder) toLocal(local net.Conn) {
	remote, err := net.Dial("tcp", f.spec.To)
	if err != nil {
		f.failed.Add(1)
		log.Printf("forward %s: %s: %s: %v", f.spec.Listen, codeTargetUnreachable, f.spec.To, err)
		local.Close()
		return
	}
	carry(local, remote)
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
		f.failed.Add(1)
		log.Printf("forward %s: %s: %v", f.spec.Listen, codeTargetUnreachable, err)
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
		f.failed.Add(1)
		log.Printf("forward %s: %s: %s: %v", f.spec.Listen, codeTargetUnreachable, target, err)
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
