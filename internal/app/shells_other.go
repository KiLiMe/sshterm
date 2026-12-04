//go:build !windows

package app

import (
	"os"
	"os/exec"
	"strings"
)

// shellsFile lists the shells a POSIX system offers, one path a line.
const shellsFile = "/etc/shells"

// fallbackShell is the shell every POSIX system must have.
const fallbackShell = "/bin/sh"

// runnable are the shells a tab can run, by the name of their program:
// /etc/shells also lists the ones a person may not start interactively —
// git-shell and rbash are there to be a login shell and nothing else — and a
// tab that runs one is a tab that exits.
var runnable = map[string]bool{
	"bash": true,
	"zsh":  true,
	"fish": true,
	"sh":   true,
	"dash": true,
	"ksh":  true,
	"tcsh": true,
	"nu":   true,
	"pwsh": true,
}

// discoverShells is the shells this machine has, in the order the panel lists
// them: the user's own shell, the ones /etc/shells lists that a tab can run,
// then /bin/sh. A shell that is not installed is left out.
func discoverShells() []localShell {
	return discover(os.Getenv("SHELL"), os.ReadFile, exec.LookPath)
}

// discover is discoverShells with the machine's answers handed in, so a test
// can say what /etc/shells holds and what is installed.
func discover(envShell string, readFile func(string) ([]byte, error), lookPath func(string) (string, error)) []localShell {
	var shells []localShell
	seen := make(map[string]bool)
	add := func(path string) {
		if strings.TrimSpace(path) == "" {
			return
		}
		command, err := lookPath(path)
		if err != nil {
			return
		}
		name := shellName(command)
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		shells = append(shells, localShell{Name: name, Command: command})
	}

	// The user's own shell comes first: it is what a person means by "a
	// terminal", and the one everything else is a detour from.
	add(envShell)
	if data, err := readFile(shellsFile); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if !runnable[shellName(line)] {
				continue
			}
			add(line)
		}
	}
	add(fallbackShell)
	return shells
}
