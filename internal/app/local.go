package app

// local.go: a shell on this machine, as a tab.
// OpenLocal opens one, OpenLocalNew opens a new tab for one, startLocal runs it and
// localOptions are the bell and the size it is given.
// The program is the shell row's (shellsess.go); this file is the session that
// holds it, so a local shell and an SSH one are built by the same code below.

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/session"
	"sshterm/internal/store"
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
	opts := a.localOptions()
	a.start(&session.Session{
		Host: store.Host{Name: "Local shell"}, Pane: pane, LocalProgram: localProgramName(opts.Command),
	}, opts)
}

func localProgramName(command []string) string {
	var program string
	switch {
	case len(command) > 0:
		program = command[0]
	case runtime.GOOS != "windows":
		// A nil command leaves the login shell to mygo. Mirror only its
		// name selection so the options keep the login-shell behavior.
		program = os.Getenv("SHELL")
		if program == "" {
			program = "/bin/sh"
			if runtime.GOOS == "darwin" {
				program = "/bin/zsh"
			}
		}
	default:
		return ""
	}
	name := filepath.Base(program)
	if strings.EqualFold(filepath.Ext(name), ".exe") {
		name = name[:len(name)-len(".exe")]
	}
	return name
}

// localOptions is how the local shell starts, the tab no host names: the
// program, arguments and folder of 会话设置 when there are any, the system's
// own shell otherwise (ADR-42).
func (a *App) localOptions() terminal.Options {
	opts := terminal.Options{Command: defaultShell()}
	if s := a.Settings.Session; s != nil && s.Program != "" {
		opts.Command = append([]string{s.Program}, splitArgs(s.Args)...)
		opts.Dir = s.Dir
	}
	return opts
}
