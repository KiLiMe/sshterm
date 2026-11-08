package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kevinburke/ssh_config"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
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

	// mu guards sf, the SFTP client the file view opens over client, made
	// once and shared, since a session costs a channel.
	mu sync.Mutex
	sf *sftp.Client
}

func (c *sshConn) Read(p []byte) (int, error)  { return c.in.Read(p) }
func (c *sshConn) Write(p []byte) (int, error) { return c.out.Write(p) }

func (c *sshConn) Close() error {
	err := c.sess.Close()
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
	cfg = sshConfig(cfg)
	if cfg.Port == 0 {
		cfg.Port = 22
	}
	if cfg.User == "" {
		cfg.User = currentUser()
	}
	client, jump, err := dialClient(cfg)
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
	return &sshConn{sess: sess, in: in, out: out, client: client, jump: jump}, nil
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
	jumpCfg := sshConfig(jumpHost(cfg.Jump))
	jumpCfg.Jump = "" // one hop, so a ProxyJump of a ProxyJump cannot loop
	jumpCfg.Password = cfg.Password
	jumpCfg.InsecureHostKey = cfg.InsecureHostKey
	if jumpCfg.Port == 0 {
		jumpCfg.Port = 22
	}
	if jumpCfg.User == "" {
		jumpCfg.User = currentUser()
	}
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

// sshAliases lists the names ~/.ssh/config gives hosts, in the order the
// file has them. A pattern with a wildcard stands for many hosts and is not
// one of them, so it is left out.
func sshAliases() []string {
	path := sshConfigPath()
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	cfg, err := ssh_config.Decode(f)
	if err != nil {
		return nil
	}
	var names []string
	seen := map[string]bool{}
	for _, h := range cfg.Hosts {
		for _, p := range h.Patterns {
			name := p.String()
			if name == "" || strings.ContainsAny(name, "*?!") || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}

// sshImport is the hosts ~/.ssh/config names that the list already saved
// does not have: the alias is the name, the address, user and key are what
// ssh would use for it.
func sshImport(hs []host) []host {
	have := map[string]bool{}
	for _, h := range hs {
		have[h.ID()] = true
	}
	var adds []host
	for _, alias := range sshAliases() {
		cfg := sshConfig(config{Host: alias})
		h := host{Name: alias, Host: cfg.Host, Port: cfg.Port, User: cfg.User, Key: cfg.Key}
		if have[h.ID()] {
			continue
		}
		have[h.ID()] = true
		adds = append(adds, h)
	}
	return adds
}

// sshFile is what ~/.ssh/config says. It is a variable so a test can
// answer for it, without a file in the way.
var sshFile sshSettings = sshConfigFile{}

// sshSettings is the part of the ssh_config package the app uses.
type sshSettings interface {
	Get(alias, key string) string
	GetAll(alias, key string) []string
	Default(key string) string
}

type sshConfigFile struct{}

func (sshConfigFile) Get(alias, key string) string      { return ssh_config.Get(alias, key) }
func (sshConfigFile) GetAll(alias, key string) []string { return ssh_config.GetAll(alias, key) }
func (sshConfigFile) Default(key string) string         { return ssh_config.Default(key) }

// sshConfig fills in what ~/.ssh/config says about the host, the way ssh
// reads it: the name in the form may be a Host alias, whose HostName is
// the real one, and the block may give the user, the port, the key, and
// a jump host. What the form or a flag already said wins.
func sshConfig(cfg config) config {
	alias := cfg.Host
	if alias == "" {
		return cfg
	}
	if name := sshFile.Get(alias, "HostName"); name != "" && name != alias && name != "%h" {
		cfg.Host = expandTokens(name, alias)
	}
	if cfg.User == "" {
		cfg.User = sshValue(alias, "User")
	}
	if cfg.Port == 0 {
		if p := sshValue(alias, "Port"); p != "" {
			if n, err := strconv.Atoi(p); err == nil {
				cfg.Port = n
			}
		}
	}
	if cfg.Key == "" {
		for _, file := range sshFile.GetAll(alias, "IdentityFile") {
			if file == sshFile.Default("IdentityFile") {
				continue // what the package says when the file names none
			}
			cfg.Key = expandTokens(file, cfg.Host)
			break
		}
	}
	if jump := sshValue(alias, "ProxyJump"); cfg.Jump == "" && !strings.EqualFold(jump, "none") {
		cfg.Jump = jump
	}
	return cfg
}

// sshValue reads a setting, or "" when the file does not set it and the
// answer would only be the package's default, as Port 22 and a key that
// OpenSSH stopped using in 2005.
func sshValue(alias, key string) string {
	value := sshFile.Get(alias, key)
	if value == sshFile.Default(key) {
		return ""
	}
	return value
}

// jumpHost reads the forms ssh accepts for ProxyJump: host, user@host,
// and either with :port.
func jumpHost(spec string) config {
	cfg := config{}
	rest := spec
	if i := strings.LastIndex(rest, "@"); i >= 0 {
		cfg.User = rest[:i]
		rest = rest[i+1:]
	}
	if host, port, err := net.SplitHostPort(rest); err == nil {
		cfg.Host = host
		if n, err := strconv.Atoi(port); err == nil {
			cfg.Port = n
		}
		return cfg
	}
	cfg.Host = strings.Trim(rest, "[]")
	return cfg
}

// expandTokens replaces the parts of an ssh_config value that name the
// home directory and the host, which the file may write as ~, %d and %h.
func expandTokens(value, hostname string) string {
	home, _ := os.UserHomeDir()
	if strings.HasPrefix(value, "~/") {
		value = filepath.Join(home, value[2:])
	}
	if !strings.Contains(value, "%") {
		return value
	}
	value = strings.ReplaceAll(value, "%%", "\x00")
	value = strings.ReplaceAll(value, "%d", home)
	value = strings.ReplaceAll(value, "%h", hostname)
	return strings.ReplaceAll(value, "\x00", "%")
}

// authMethods prefers a key over a password, since the password may be a
// fallback the user would rather not type on every start.
func authMethods(cfg config) ([]ssh.AuthMethod, error) {
	var auths []ssh.AuthMethod
	keyPath, err := keyFile(cfg.Key)
	if err != nil {
		return nil, err
	}
	if keyPath != "" {
		key, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, fmt.Errorf("read key %s: %w", keyPath, err)
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("parse key %s (passphrases are not asked for yet): %w", keyPath, err)
		}
		auths = append(auths, ssh.PublicKeys(signer))
	}
	if cfg.Password != "" {
		auths = append(auths, ssh.Password(cfg.Password))
	}
	if len(auths) == 0 {
		return nil, fmt.Errorf("no credentials: give a key or a password")
	}
	return auths, nil
}

// keyFile returns the key to use, or "" when there is none to try.
func keyFile(flagPath string) (string, error) {
	if flagPath != "" {
		return expandHome(flagPath)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", nil
	}
	for _, name := range []string{"id_ed25519", "id_rsa", "id_ecdsa"} {
		path := filepath.Join(home, ".ssh", name)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	return "", nil
}

func expandHome(path string) (string, error) {
	if len(path) == 0 || path[0] != '~' {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, path[1:]), nil
}

func hostKeyCallback(cfg config) (ssh.HostKeyCallback, error) {
	if cfg.InsecureHostKey {
		return ssh.InsecureIgnoreHostKey(), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".ssh", "known_hosts")
	// The file is read per handshake, since trusting a key adds a line to
	// it while the app runs.
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		cb, err := knownhosts.New(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return &unknownHostKey{Host: hostname, Key: key}
			}
			return fmt.Errorf("known_hosts: %w", err)
		}
		err = cb(hostname, remote, key)
		// Want is empty when the host is simply not there yet, which is a
		// question; a key that differs from a recorded one is not.
		var missing *knownhosts.KeyError
		if errors.As(err, &missing) && len(missing.Want) == 0 {
			return &unknownHostKey{Host: hostname, Key: key}
		}
		return err
	}, nil
}

// unknownHostKey is a host key known_hosts does not have yet. The window
// shows its fingerprint and, if the user agrees, records it.
type unknownHostKey struct {
	Host string
	Key  ssh.PublicKey
}

func (e *unknownHostKey) Error() string {
	return "unknown host key for " + e.Host + ": " + ssh.FingerprintSHA256(e.Key)
}

// Type is the algorithm of the key, as ssh names it.
func (e *unknownHostKey) Type() string { return e.Key.Type() }

// Fingerprint is the key, as ssh shows it.
func (e *unknownHostKey) Fingerprint() string { return ssh.FingerprintSHA256(e.Key) }

// Trust records the key, so the next connection knows it.
func (e *unknownHostKey) Trust() error { return e.trust() }

// trust appends the key to ~/.ssh/known_hosts, as ssh does after a yes.
func (e *unknownHostKey) trust() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	line := knownhosts.Line([]string{knownhosts.Normalize(e.Host)}, e.Key) + "\n"
	f, err := os.OpenFile(filepath.Join(dir, "known_hosts"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write([]byte(line))
	return err
}

func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return os.Getenv("USERNAME")
}
