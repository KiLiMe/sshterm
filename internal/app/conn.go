package app

import (
	"bytes"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/session"
	"sshterm/internal/store"

	"sshterm/internal/ui"
)

// OpenLocal opens a tab of the local shell, or shows the one open.
func (a *App) OpenLocal() {
	if a.Show(localID) {
		return
	}
	a.OpenLocalNew()
}

// OpenLocalNew starts another tab of the local shell, even when one is
// open.
func (a *App) OpenLocalNew() { a.startLocal("") }

// startLocal starts a tab of the local shell in a pane, empty for the
// focused one.
func (a *App) startLocal(pane string) {
	a.start(&session.Session{Host: store.Host{Name: "Local shell"}, Pane: pane}, a.localOptions())
}

// localOptions is how the local shell starts: the program, arguments and
// folder of 会话设置 when there are any, the system's own shell otherwise.
func (a *App) localOptions() terminal.Options {
	_, command := defaultShell()
	opts := terminal.Options{Command: command}
	if s := a.Settings.Session; s != nil && s.Program != "" {
		opts.Command = append([]string{s.Program}, splitArgs(s.Args)...)
		opts.Dir = s.Dir
	}
	return opts
}

// OpenShell opens a tab of a local shell: "cmd" or "powershell", or
// shows the one already open. The elevated ones are not built yet, so
// asking for one does nothing.
func (a *App) OpenShell(shell string, admin bool) {
	if admin || shell == "" {
		return
	}
	if a.Show(store.ShellID(shell, false)) {
		return
	}
	a.OpenShellNew(shell)
}

// OpenShellNew starts another tab of a local shell, even when one is
// open.
func (a *App) OpenShellNew(shell string) { a.startShell("", shell) }

// startShell starts a tab of a named local shell in a pane, empty for the
// focused one.
func (a *App) startShell(pane, shell string) {
	if shell == "" {
		return
	}
	a.start(&session.Session{Host: store.Host{Name: shell, Shell: shell}, Pane: pane},
		terminal.Options{Command: shellCommand(shell)})
}

// startShellHost opens a saved local shell: the program the form names,
// with its arguments, started in the directory it says.
func (a *App) startShellHost(h host, pane string) {
	opts := terminal.Options{Command: shellCommandOf(h), Dir: h.Dir}
	if strings.TrimSpace(h.Command) == "" && strings.TrimSpace(h.Shell) == "" {
		// A shell host that names no program runs what Session settings say:
		// the seeded Local shell is that host, not a row of the window's own.
		opts = a.localOptions()
		if h.Dir != "" {
			opts.Dir = h.Dir
		}
	}
	a.start(&session.Session{Host: h, Pane: pane}, opts)
}

// shellCommandOf is the program and the arguments of a shell host: the
// command the form names, or the shell it named from the usual three, or
// nothing at all, which leaves the choice to the terminal plugin.
func shellCommandOf(h host) []string {
	program := strings.TrimSpace(h.Command)
	if program == "" {
		program = h.Shell
	}
	if program == "" {
		_, command := defaultShell()
		return command
	}
	// A name on the path is looked up, so that "pwsh" and a full path both
	// work, and an absolute one is used as typed even when neither check
	// passes.
	if path, err := exec.LookPath(program); err == nil {
		program = path
	}
	return append([]string{program}, splitArgs(h.Args)...)
}

// splitArgs cuts a command line where the spaces are, keeping what quotes
// hold together, so that a path with a space in it is one argument.
func splitArgs(line string) []string {
	var out []string
	var b strings.Builder
	quote := byte(0)
	started := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		switch {
		case quote != 0 && ch == quote:
			quote = 0
		case quote == 0 && (ch == '"' || ch == '\''):
			quote = ch
			started = true
		case quote == 0 && (ch == ' ' || ch == '\t'):
			if started {
				out = append(out, b.String())
				b.Reset()
				started = false
			}
		default:
			b.WriteByte(ch)
			started = true
		}
	}
	if started {
		out = append(out, b.String())
	}
	return out
}

// defaultShell is the shell the local terminal runs when no shell is
// named, in the order the terminal plugin looks for one, and the name the
// panel shows it by. The command is explicit so that the name and what
// runs cannot drift apart; on other systems it stays empty, since there
// the plugin starts the user's shell as a login shell.
func defaultShell() (name string, command []string) {
	if runtime.GOOS != "windows" {
		sh := os.Getenv("SHELL")
		if sh == "" {
			return "", nil
		}
		return filepath.Base(sh), nil
	}
	for _, candidate := range []string{"pwsh.exe", "powershell.exe", os.Getenv("COMSPEC"), "cmd.exe"} {
		if candidate == "" {
			continue
		}
		if _, err := exec.LookPath(candidate); err == nil {
			return strings.TrimSuffix(strings.ToLower(filepath.Base(candidate)), ".exe"), []string{candidate}
		}
	}
	return "", nil
}

// shellCommand is the program a named shell runs, empty for the user's
// own shell.
func shellCommand(shell string) []string {
	switch shell {
	case "cmd":
		return []string{"cmd.exe"}
	case "powershell":
		return []string{"powershell.exe"}
	}
	return nil
}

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
		// says no: a host key known_hosts lacks, and a server that wants a
		// password the app has not got.
		var unknown *unknownHostKey
		if errors.As(err, &unknown) {
			a.Do(func() { a.Ask = &ui.Ask{Host: h, Addr: where, Password: password, Key: unknown} })
			return
		}
		if err != nil && wantsPassword(err) {
			a.Do(func() {
				q := &ui.Ask{Host: h, Addr: where, Password: password}
				if password != "" {
					q.Err = "The server turned that password down."
				}
				a.Ask = q
			})
			return
		}
		a.Win.Update(func() { a.openSSH(h, pane, conn, err) })
	}()
}

// openSSH adds the tab of a dialed session, or the one that only says why
// it could not be dialed, and watches the connection for a drop.
func (a *App) openSSH(h host, pane string, conn *sshConn, err error) {
	s := &session.Session{Host: h, Pane: pane}
	if err != nil {
		a.start(s, terminal.Options{Conn: errorConn(err)})
		return
	}
	// Conn stays nil when the dial failed: it is what tells a tab apart
	// from the one that only shows why it could not open.
	s.Conn = conn
	a.start(s, terminal.Options{Conn: conn})
	go func() {
		if err := conn.wait(); err != nil && !s.IsClosed() {
			log.Printf("ssh %s: %v", h.Label(), err)
		}
		a.Do(func() {
			s.SetDead()
			a.Invalidate()
			a.dropped(s)
		})
	}()
}

// start builds s's terminal with opts and shows it. Must run on the UI
// thread, since the terminal plugin builds its view there.
func (a *App) start(s *session.Session, opts terminal.Options) {
	a.buildTerm(s, opts)
	a.Tabs.AddTo(s.Pane, s)
	a.openForwards(s)
}

// buildTerm is the terminal of start, without the tab: a session that dials
// again keeps its tab and gets a new terminal.
func (a *App) buildTerm(s *session.Session, opts terminal.Options) {
	// A dial that failed still gets a terminal, to say why it did: the tab
	// stays, but it is not a live session, so it reads as ended.
	if _, failed := opts.Conn.(*failConn); failed {
		s.SetDead()
	}
	// A server's terminal types through a relay, which copies what is typed
	// to the other servers when the window broadcasts. The raw connection
	// is kept apart, so a broadcast writes once and does not come back.
	if opts.Conn != nil && s.Conn != nil {
		if w, ok := s.Conn.(io.Writer); ok {
			a.rawMu.Lock()
			if a.raw == nil {
				a.raw = make(map[*session.Session]io.Writer)
			}
			a.raw[s] = w
			a.rawMu.Unlock()
			opts.Conn = &relayConn{ReadWriteCloser: opts.Conn, raw: w, a: a, s: s}
		}
	}
	// The terminal answers a program's color questions (OSC 4, 10, 11,
	// 12), so it needs the colors before the first frame draws, not after.
	font, theme := a.termLook()
	opts.Font = font
	if opts.Theme == nil {
		opts.Theme = theme
	}
	opts.OnTitle = func(title string) {
		s.SetTitle(title)
		a.Invalidate()
	}
	opts.OnExit = func(int) {
		s.SetDead()
		a.Invalidate()
		a.dropped(s)
	}
	// A program's bell rings the machine's own sound, unless the settings
	// say a busy build should keep quiet; it runs on the terminal's
	// goroutine, so the settings are read on the window's.
	opts.CopyOnSelect = terminal.CopyOnSelectNone
	if a.Settings.CopyOnSelect {
		opts.CopyOnSelect = terminal.CopyOnSelectClipboard
	}
	opts.RightClick, _ = rightClickOf(a.Settings.RightClick)
	if mb := a.Settings.Scrollback; mb > 0 {
		opts.Scrollback = mb << 20
	}
	opts.OnBell = func() {
		a.Do(func() {
			if a.bellEnabled() {
				ringBell()
			}
		})
	}
	// What the terminal reads is kept in a file when the settings say so,
	// outside the relay: a broadcast writes to the others, not here.
	if f := a.sessionLog(s); f != nil {
		opts.Conn = &logConn{ReadWriteCloser: opts.Conn, f: f}
	}
	term, err := terminal.New(opts)
	if err != nil {
		term, err = terminal.New(terminal.Options{Conn: errorConn(err), Font: font, Theme: theme})
		if err != nil {
			log.Printf("terminal: %v", err)
			return
		}
	}
	s.Term = term
}

// termLook is the font and the colors of a new terminal, from the settings:
// the system's font at 13 DIPs when they name none, and the window's colors
// unless the terminal has a theme of its own. A named window palette brings
// its own terminal colors, so a dark window no longer sits beside a light
// terminal.
func (a *App) termLook() (terminal.Font, *terminal.Theme) {
	s := a.Settings
	theme := terminal.DarkTheme()
	if !a.Dark {
		theme = terminal.LightTheme()
	}
	switch s.TermTheme {
	case "dark":
		theme = terminal.DarkTheme()
	case "light":
		theme = terminal.LightTheme()
	default:
		if th := ui.TerminalThemeFor(s.Palette, ui.SystemDark()); th != nil {
			theme = th
		}
	}
	// A terminal palette of its own wins: the window and the terminal can
	// dress apart.
	if th := ui.TerminalThemeFor(s.TermPalette, ui.SystemDark()); th != nil {
		theme = th
	}
	font := terminal.Font{Family: s.Font, Size: float32(s.FontSize), LineHeight: float32(s.LineHeight)}
	return font, theme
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
