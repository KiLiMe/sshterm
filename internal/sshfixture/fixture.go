// Package sshfixture is an SSH server for tests and for checking the window
// without a host of its own: it takes a password or a listed key, echoes what
// a shell writes to it, serves SFTP over a directory of this machine, and
// carries forwarded connections both ways.
//
// It is not part of the client: it is what the client's SSH code is run
// against, rather than a real server.
package sshfixture

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// Options is what the server answers to. The zero Options listens on a free
// port of this machine, as the user test with the password test.
type Options struct {
	// Addr is where it listens; empty is 127.0.0.1:0.
	Addr string
	// User and Password are the one login it takes; empty is test/test.
	User     string
	Password string
	// Key, when set, is a public key it also takes.
	Key ssh.PublicKey
	// Root is the directory SFTP serves and a shell starts in.
	Root string
	// Banner is written to a pty shell at start, so that a window shows the
	// connection rather than an empty terminal.
	Banner string
}

// Server is the running server.
type Server struct {
	ln    net.Listener
	sign  ssh.Signer
	opts  Options
	mu    sync.Mutex
	ports map[string]*forwardPort
	shut  bool
	conns atomic.Int64
}

// Conns is how many connections the server has taken, which a test watches
// to know a client made another one rather than another channel.
func (s *Server) Conns() int { return int(s.conns.Load()) }

// Listener is a port the server was asked to listen on, which is what makes a
// remote tunnel reachable from its side.
func (s *Server) Listener() (net.Listener, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, fp := range s.ports {
		return fp.ln, true
	}
	return nil, false
}

// Start listens and serves until Close.
func Start(o Options) (*Server, error) {
	if o.Addr == "" {
		o.Addr = "127.0.0.1:0"
	}
	if o.User == "" {
		o.User = "test"
	}
	if o.Password == "" {
		o.Password = "test"
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	sign, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", o.Addr)
	if err != nil {
		return nil, err
	}
	s := &Server{ln: ln, sign: sign, opts: o, ports: map[string]*forwardPort{}}
	go s.accept()
	return s, nil
}

// Addr is where it listens, as a client names it.
func (s *Server) Addr() string { return s.ln.Addr().String() }

// Port is the port it listens on.
func (s *Server) Port() int {
	if a, ok := s.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	return 0
}

// HostKey is the key it signs with, for a known_hosts that has to know it.
func (s *Server) HostKey() ssh.PublicKey { return s.sign.PublicKey() }

// Close stops it and everything it listens on.
func (s *Server) Close() error {
	s.mu.Lock()
	if s.shut {
		s.mu.Unlock()
		return nil
	}
	s.shut = true
	for _, fp := range s.ports {
		fp.ln.Close()
	}
	s.ports = map[string]*forwardPort{}
	s.mu.Unlock()
	return s.ln.Close()
}

func (s *Server) config() *ssh.ServerConfig {
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == s.opts.User && string(pass) == s.opts.Password {
				return nil, nil
			}
			return nil, errors.New("password rejected")
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if s.opts.Key != nil && c.User() == s.opts.User && string(key.Marshal()) == string(s.opts.Key.Marshal()) {
				return nil, nil
			}
			return nil, errors.New("key rejected")
		},
	}
	cfg.AddHostKey(s.sign)
	return cfg
}

func (s *Server) accept() {
	for {
		nc, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.conns.Add(1)
		go s.serveConn(nc)
	}
}

func (s *Server) serveConn(nc net.Conn) {
	defer nc.Close()
	conn, chans, reqs, err := ssh.NewServerConn(nc, s.config())
	if err != nil {
		return
	}
	defer conn.Close()
	go s.serveGlobal(conn, reqs)
	for nch := range chans {
		switch nch.ChannelType() {
		case "session":
			ch, rq, err := nch.Accept()
			if err != nil {
				continue
			}
			go s.serveSession(ch, rq)
		case "direct-tcpip":
			ch, rq, err := nch.Accept()
			if err != nil {
				continue
			}
			go s.serveDirect(ch, rq, nch.ExtraData())
		default:
			_ = nch.Reject(ssh.UnknownChannelType, "no such channel here")
		}
	}
}

// directRequest is the address a client's forward asks the server to reach.
type directRequest struct {
	Host       string
	Port       uint32
	OriginHost string
	OriginPort uint32
}

// serveDirect carries a connection the client asked for through to where it
// points: the address is the extra data of the channel it opened.
func (s *Server) serveDirect(ch ssh.Channel, rq <-chan *ssh.Request, extra []byte) {
	defer ch.Close()
	go ssh.DiscardRequests(rq)
	var d directRequest
	if err := ssh.Unmarshal(extra, &d); err != nil {
		return
	}
	remote, err := net.Dial("tcp", net.JoinHostPort(d.Host, strconv.Itoa(int(d.Port))))
	if err != nil {
		return
	}
	defer remote.Close()
	bridge(ch, remote)
}

// bridge copies both ways until either side is done, then closes both.
func bridge(a io.ReadWriteCloser, b io.ReadWriteCloser) {
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(b, a); done <- struct{}{} }()
	go func() { _, _ = io.Copy(a, b); done <- struct{}{} }()
	<-done
	a.Close()
	b.Close()
}

func (s *Server) serveSession(ch ssh.Channel, rq <-chan *ssh.Request) {
	defer ch.Close()
	pty := false
	for r := range rq {
		switch r.Type {
		case "pty-req":
			pty = true
			_ = r.Reply(true, nil)
		case "window-change", "env":
			_ = r.Reply(true, nil)
		case "shell":
			_ = r.Reply(true, nil)
			s.shell(ch, pty)
			return
		case "subsystem":
			var sub struct{ Name string }
			_ = ssh.Unmarshal(r.Payload, &sub)
			if sub.Name != "sftp" {
				_ = r.Reply(false, nil)
				continue
			}
			_ = r.Reply(true, nil)
			s.sftp(ch)
			return
		default:
			if r.WantReply {
				_ = r.Reply(false, nil)
			}
		}
	}
}

// shell is what a terminal sees: the banner, then everything written to it
// echoed back, which is enough to know the keystrokes arrive.
func (s *Server) shell(ch ssh.Channel, pty bool) {
	if pty && s.opts.Banner != "" {
		_, _ = io.WriteString(ch, s.opts.Banner)
	}
	buf := make([]byte, 4096)
	for {
		n, err := ch.Read(buf)
		if n > 0 {
			if _, werr := ch.Write(buf[:n]); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func (s *Server) sftp(ch ssh.Channel) {
	root := s.opts.Root
	if root == "" {
		root = os.TempDir()
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return
	}
	srv, err := sftp.NewServer(ch, sftp.WithServerWorkingDirectory(root))
	if err != nil {
		return
	}
	defer srv.Close()
	_ = srv.Serve()
}

// forwardPort is a port the server listens on at the client's asking, and the
// address the client asked it under: the channels that come back have to name
// that address, or the client does not know which tunnel they belong to.
type forwardPort struct {
	ln   net.Listener
	host string
}

// forwardRequest is a port the client asks the server to listen on, which is
// what a remote forward is.
type forwardRequest struct {
	BindAddr string
	BindPort uint32
}

func (s *Server) serveGlobal(conn *ssh.ServerConn, reqs <-chan *ssh.Request) {
	for r := range reqs {
		switch r.Type {
		case "tcpip-forward":
			var req forwardRequest
			if err := ssh.Unmarshal(r.Payload, &req); err != nil {
				if r.WantReply {
					_ = r.Reply(false, nil)
				}
				continue
			}
			port, err := s.listenFor(conn, req)
			if err != nil {
				if r.WantReply {
					_ = r.Reply(false, nil)
				}
				continue
			}
			if r.WantReply {
				if req.BindPort == 0 {
					_ = r.Reply(true, ssh.Marshal(struct{ Port uint32 }{uint32(port)}))
				} else {
					_ = r.Reply(true, nil)
				}
			}
		case "cancel-tcpip-forward":
			var req forwardRequest
			if err := ssh.Unmarshal(r.Payload, &req); err == nil {
				s.dropForward(net.JoinHostPort(req.BindAddr, strconv.Itoa(int(req.BindPort))))
			}
			if r.WantReply {
				_ = r.Reply(true, nil)
			}
		default:
			if r.WantReply {
				_ = r.Reply(false, nil)
			}
		}
	}
}

// listenFor opens the port the client asked for, and hands each connection
// made to it back over the connection the request came from.
func (s *Server) listenFor(conn *ssh.ServerConn, req forwardRequest) (int, error) {
	ln, err := net.Listen("tcp", net.JoinHostPort(req.BindAddr, strconv.Itoa(int(req.BindPort))))
	if err != nil {
		return 0, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	s.mu.Lock()
	if s.shut {
		s.mu.Unlock()
		ln.Close()
		return 0, errors.New("server closed")
	}
	s.ports[ln.Addr().String()] = &forwardPort{ln: ln, host: req.BindAddr}
	s.mu.Unlock()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.forward(conn, req.BindAddr, ln, c)
		}
	}()
	return port, nil
}

func (s *Server) forward(conn *ssh.ServerConn, host string, ln net.Listener, c net.Conn) {
	defer c.Close()
	local := ln.Addr().(*net.TCPAddr)
	remote := c.RemoteAddr().(*net.TCPAddr)
	// The address the client asked for, and the port it got: that is how it
	// knows which of its listeners the channel belongs to.
	payload := ssh.Marshal(struct {
		Host       string
		Port       uint32
		OriginHost string
		OriginPort uint32
	}{host, uint32(local.Port), remote.IP.String(), uint32(remote.Port)})
	ch, reqs, err := conn.OpenChannel("forwarded-tcpip", payload)
	if err != nil {
		return
	}
	defer ch.Close()
	go ssh.DiscardRequests(reqs)
	bridge(ch, c)
}

func (s *Server) dropForward(addr string) {
	s.mu.Lock()
	fp := s.ports[addr]
	delete(s.ports, addr)
	s.mu.Unlock()
	if fp != nil {
		fp.ln.Close()
	}
}
