package app

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// config is what the flags, the form, or ~/.ssh/config say about the host
// to connect to. Empty fields are filled from ~/.ssh/config.
type config struct {
	Host            string
	User            string
	Key             string
	Password        string
	Port            int
	Jump            string
	InsecureHostKey bool
	// Term is the TERM the server is told it is talking to; empty means
	// the terminal this window is.
	Term string
	// The algorithms the host is negotiated with, in the order it tries
	// them; empty lists leave the library's own.
	Kex, Mac, Cipher, HostKey []string
}

// sshConn adapts an SSH session to what the terminal plugin reads and
// writes (terminal.Options.Conn). Resize is called whenever the window
// changes size, and tells the remote pty.
type sshConn struct {
	sess   *ssh.Session
	in     io.Reader
	out    io.WriteCloser
	client *ssh.Client
	jump   *ssh.Client
	// cfg is what the connection was made with, so that the file view can
	// make another one the same way.
	cfg config

	// mu guards the file view's connection: a client of its own, and the
	// SFTP client over it, made once. Files are not a channel of the
	// terminal's: a listing that stalls costs a listing, and the keystrokes
	// of the shell go on.
	mu       sync.Mutex
	fileConn *ssh.Client
	fileJump *ssh.Client
	sf       *sftp.Client
}

func (c *sshConn) Read(p []byte) (int, error)  { return c.in.Read(p) }
func (c *sshConn) Write(p []byte) (int, error) { return c.out.Write(p) }

func (c *sshConn) Close() error {
	err := c.sess.Close()
	c.mu.Lock()
	if c.sf != nil {
		_ = c.sf.Close()
		c.sf = nil
	}
	if c.fileConn != nil {
		_ = c.fileConn.Close()
		c.fileConn = nil
	}
	if c.fileJump != nil {
		_ = c.fileJump.Close()
		c.fileJump = nil
	}
	c.mu.Unlock()
	c.client.Close()
	if c.jump != nil {
		c.jump.Close()
	}
	return err
}

func (c *sshConn) Resize(cols, rows int) error {
	return c.sess.WindowChange(rows, cols)
}

func (c *sshConn) wait() error { return c.sess.Wait() }

func dial(cfg config) (*sshConn, error) {
	client, jump, err := dialClient(dialConfig(cfg))
	if err != nil {
		return nil, err
	}
	sess, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("session: %w", err)
	}
	in, err := sess.StdoutPipe()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("stdout: %w", err)
	}
	out, err := sess.StdinPipe()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("stdin: %w", err)
	}
	// The window has no size until it draws, and the first Resize fixes it.
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := sess.RequestPty(ptyTerm(cfg.Term), 24, 80, modes); err != nil {
		client.Close()
		return nil, fmt.Errorf("pty: %w", err)
	}
	if err := sess.Shell(); err != nil {
		client.Close()
		return nil, fmt.Errorf("shell: %w", err)
	}
	return &sshConn{sess: sess, in: in, out: out, client: client, jump: jump, cfg: cfg}, nil
}

// dialConfig is what a connection needs before it is made: what ~/.ssh/config
// says about the host named (the name may be a Host alias), and the defaults
// the form leaves out. Every way into a host goes through it — a tunnel's link
// and a tab dial the same host with the same name.
func dialConfig(cfg config) config { return withDefaults(sshConfig(cfg)) }

// withDefaults fills what the form left out and the ssh config did not say: the
// port to dial and the user to dial as. A jump host is dialed the same way, so
// it is the same two questions rather than a second copy of them.
func withDefaults(cfg config) config {
	if cfg.Port == 0 {
		cfg.Port = 22
	}
	if cfg.User == "" {
		cfg.User = currentUser()
	}
	return cfg
}

// ptyTerm is what the server is told TERM is: what the host asks for, or
// the terminal this window is.
func ptyTerm(want string) string {
	if want = strings.TrimSpace(want); want != "" {
		return want
	}
	return "xterm-256color"
}

// algorithmList is a field of algorithms, comma separated, in the order it
// was written. Blank entries go.
func algorithmList(field string) []string {
	var out []string
	for _, name := range strings.Split(field, ",") {
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// checkAlgorithms turns down a name the SSH library does not have: given to
// it, an unknown name is dropped without a word, and the handshake then
// says only that no common algorithm was found.
func checkAlgorithms(kex, cipher, mac, hostKey []string) error {
	known := ssh.SupportedAlgorithms()
	for _, group := range []struct {
		what  string
		names []string
		known []string
	}{
		{"key exchange", kex, known.KeyExchanges},
		{"cipher", cipher, known.Ciphers},
		{"MAC", mac, known.MACs},
		{"host key", hostKey, known.HostKeys},
	} {
		for _, name := range group.names {
			if !slices.Contains(group.known, name) {
				return fmt.Errorf("the %s %q is not one this SSH library has", group.what, name)
			}
		}
	}
	return nil
}

// dialClient connects, through the jump host when ~/.ssh/config names a
// ProxyJump, which is how ssh reaches a host behind another.
func dialClient(cfg config) (client, jump *ssh.Client, err error) {
	auths, err := authMethods(cfg)
	if err != nil {
		return nil, nil, err
	}
	hostKey, err := hostKeyCallback(cfg)
	if err != nil {
		return nil, nil, err
	}
	clientCfg := &ssh.ClientConfig{
		User:            cfg.User,
		Auth:            auths,
		HostKeyCallback: hostKey,
		Timeout:         20 * time.Second,
	}
	// What the host asks for, in the order it wrote it: the library keeps
	// the preference among its own, and turns down a name it does not
	// have before the handshake rather than silently after it.
	clientCfg.Config.KeyExchanges = cfg.Kex
	clientCfg.Config.Ciphers = cfg.Cipher
	clientCfg.Config.MACs = cfg.Mac
	clientCfg.HostKeyAlgorithms = cfg.HostKey
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	if cfg.Jump == "" {
		client, err := ssh.Dial("tcp", addr, clientCfg)
		if err != nil {
			return nil, nil, fmt.Errorf("ssh %s@%s: %w", cfg.User, addr, err)
		}
		return client, nil, nil
	}
	jumpCfg := withDefaults(sshConfig(jumpHost(cfg.Jump)))
	jumpCfg.Jump = "" // one hop, so a ProxyJump of a ProxyJump cannot loop
	jumpCfg.Password = cfg.Password
	jumpCfg.InsecureHostKey = cfg.InsecureHostKey
	jump, _, err = dialClient(jumpCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("jump %s: %w", cfg.Jump, err)
	}
	conn, err := jump.Dial("tcp", addr)
	if err != nil {
		jump.Close()
		return nil, nil, fmt.Errorf("through %s to %s: %w", cfg.Jump, addr, err)
	}
	cc, chans, reqs, err := ssh.NewClientConn(conn, addr, clientCfg)
	if err != nil {
		conn.Close()
		jump.Close()
		return nil, nil, fmt.Errorf("ssh %s@%s: %w", cfg.User, addr, err)
	}
	return ssh.NewClient(cc, chans, reqs), jump, nil
}

// addr is where cfg points, for a dialog to name.
func (c config) addr() string {
	port := c.Port
	if port == 0 {
		port = 22
	}
	return net.JoinHostPort(c.Host, strconv.Itoa(port))
}

// sshConfigPath is where ~/.ssh/config is; a variable so a test can point
// it at a file it wrote.
var sshConfigPath = func() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ssh", "config")
}

// sshConfigOf is what the SSH layer dials for a saved host.
func sshConfigOf(h host, password string, insecure bool) config {
	return config{
		Host:            h.Host,
		Port:            h.Port,
		User:            h.User,
		Key:             h.Key,
		Password:        password,
		InsecureHostKey: insecure,
		// What the dialog's Terminal page says the server is talking to.
		Term:    h.Terminal,
		Kex:     algorithmList(h.Kex),
		Mac:     algorithmList(h.Mac),
		Cipher:  algorithmList(h.Cipher),
		HostKey: algorithmList(h.HostKey),
	}
}
