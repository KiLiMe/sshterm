package app

import (
	"path/filepath"
	"strings"

	"sshterm/internal/store"
)

// localShell is a shell this machine has: what a tab of it runs, and what the
// panel calls it.
type localShell struct {
	// Name is the row in the panel and the tab: the program's own name, as
	// "zsh", which is also what a saved host of it is called.
	Name string
	// Command is the program as a host keeps it: the path this machine has,
	// which a session uses whether or not it is still on the path.
	Command string
}

// shellName is what a shell program is called: the lowercase base name of its
// path, so that /bin/zsh and /usr/local/bin/zsh are the same shell, and a row
// reads "zsh" rather than a path.
func shellName(path string) string {
	return strings.ToLower(filepath.Base(path))
}

// shellAdopt is what bringing the discovered rows in step with this machine
// changed: the shells it added, the rows whose program moved, the rows whose
// shell is gone, and the rows whose shell came back.
type shellAdopt struct {
	Added    int
	Moved    int
	Hidden   int
	Unhidden int
}

// changed is whether hosts.json has anything to write back.
func (s shellAdopt) changed() bool { return s != shellAdopt{} }

// adoptShells brings the rows the window discovered in step with the shells
// this machine has now, answering the hosts and what changed.
//
// A discovered row follows the machine: its program becomes the one the probe
// found, and a row whose shell is gone is hidden — hidden, not deleted, so it
// comes back with the shell. A row the user made is not touched at all, even
// when it runs the same shell: it may be that shell under another name, with
// arguments and a folder of its own.
func adoptShells(hosts []store.Host, shells []localShell) ([]store.Host, shellAdopt) {
	// A shell is recognised by its program, not by the row it sits in
	// (ADR-39): a row reads "cmd" while the program is "cmd.exe", so both
	// maps are keyed by the program — keyed by Name, a probe would miss the
	// row it just made and add a copy of it on every probe.
	found := make(map[string]localShell, len(shells))
	for _, sh := range shells {
		found[shellName(sh.Command)] = sh
	}
	var c shellAdopt
	out := make([]store.Host, 0, len(hosts)+len(shells))
	have := make(map[string]bool, len(hosts))
	for _, h := range hosts {
		if h.Protocol == "shell" && h.Command != "" {
			have[shellName(h.Command)] = true
		}
		out = append(out, h)
	}
	for i := range out {
		h := &out[i]
		if !h.Discovered || h.Command == "" {
			continue
		}
		sh, ok := found[shellName(h.Command)]
		if !ok {
			if !h.Hidden {
				h.Hidden, c.Hidden = true, c.Hidden+1
			}
			continue
		}
		if h.Command != sh.Command {
			h.Command, c.Moved = sh.Command, c.Moved+1
		}
		if h.Hidden {
			h.Hidden, c.Unhidden = false, c.Unhidden+1
		}
	}
	for _, sh := range shells {
		if have[shellName(sh.Command)] {
			continue
		}
		have[shellName(sh.Command)] = true
		out = append(out, store.Host{
			Name: sh.Name, Protocol: "shell", Command: sh.Command,
			Group: "Shell", Discovered: true,
		})
		c.Added++
	}
	return out, c
}

// discoverShells is the shells this machine offers, in the order the panel
// lists them, and is what a hosts file is seeded with. It is asked of the
// system itself rather than written down here, since which shells a machine
// has is the machine's business: the POSIX systems are read from
// /etc/shells (shells_other.go), and Windows, which has no such file, offers
// the ones it comes with (shells_windows.go).
