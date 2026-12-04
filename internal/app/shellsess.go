package app

// shellsess.go: the program of a shell session, and the options it runs with.
// OpenShell and OpenShellNew open a tab for one, startShell and startShellHost run
// it, shellCommandOf, defaultShell and shellCommand decide what to run and
// splitArgs split the command line mygo is handed.
// A shell row is a store.Host with Protocol "shell" (store/config.go); only a
// shell host reaches this file, which is why it reads apart from conn.go.

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// OpenShell opens a tab of a local shell this machine has, by the name the
// panel gives it — "cmd" or "powershell" on Windows, "zsh" or "bash" on a
// POSIX system — or shows the one already open. The elevated ones are not
// built yet, so asking for one does nothing.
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
	a.start(&session.Session{Host: h, Pane: pane}, a.shellHostOptions(h))
}

// shellHostOptions is how a saved local shell starts, both the first time and
// after one exits: the program the form names, in the directory it says.
func (a *App) shellHostOptions(h host) terminal.Options {
	opts := terminal.Options{Command: shellCommandOf(h), Dir: h.Dir}
	if strings.TrimSpace(h.Command) == "" && strings.TrimSpace(h.Shell) == "" {
		// A shell host that names no program runs what Session settings say.
		// A file written before ADR-42 has one of these -- the seeded "Local
		// shell" row -- and it keeps working as it always did.
		opts = a.localOptions()
		if h.Dir != "" {
			opts.Dir = h.Dir
		}
	}
	return opts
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
		return defaultShell()
	}
	// shellCommand looks a name on the path up, so that "pwsh" and a full
	// path both work, and uses an absolute one as typed even when neither
	// check passes.
	return append(shellCommand(program), splitArgs(h.Args)...)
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

// defaultShell is the shell the local terminal runs when no shell is named,
// in the order the terminal plugin looks for one. Nil leaves the choice to the
// plugin, which on other systems starts the user's own shell as a login shell.
func defaultShell() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	for _, candidate := range []string{"pwsh.exe", "powershell.exe", os.Getenv("COMSPEC"), "cmd.exe"} {
		if candidate == "" {
			continue
		}
		if _, err := exec.LookPath(candidate); err == nil {
			return []string{candidate}
		}
	}
	return nil
}

// shellCommand is the program a named shell runs: the name or path as given,
// looked up on the path when it is there, and empty for no name at all, which
// leaves the choice to the terminal plugin. Nothing is hardcoded to one
// system's file names, since which shells exist is the machine's business.
func shellCommand(shell string) []string {
	shell = strings.TrimSpace(shell)
	if shell == "" {
		return nil
	}
	if path, err := exec.LookPath(shell); err == nil {
		return []string{path}
	}
	return []string{shell}
}
