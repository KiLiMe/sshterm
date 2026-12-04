//go:build windows

package app

import (
	"os/exec"
	"strings"
)

// windowsCandidates are the shells a Windows machine is probed for, in the
// order the panel lists them: PowerShell 7 first, since a person who installed
// it means it when they open a terminal, then what the machine ships with.
//
// Unlike the POSIX systems there is no file to read, so the probe is the path:
// a shell that is not on it is not seeded (ADR-63). Where a program is usually
// installed is a guess, and a guess that is wrong on the machine that needs it
// most; a row that is missing is a row a person can add with +, one that runs
// the wrong program is not.
var windowsCandidates = []string{"pwsh.exe", "powershell.exe", "cmd.exe"}

// discoverShells is the shells this machine has on its path, in the order the
// panel lists them.
func discoverShells() []localShell { return discover(exec.LookPath) }

// discover is discoverShells with the machine's answer handed in, so that a
// test can say what the path holds.
func discover(lookPath func(string) (string, error)) []localShell {
	var shells []localShell
	for _, exe := range windowsCandidates {
		path, err := lookPath(exe)
		if err != nil {
			continue
		}
		// The row reads what the program is called without ".exe", as "cmd"
		// for "cmd.exe": it is the name a Windows machine always gave it, and
		// the name a host of it is saved under.
		name := strings.TrimSuffix(strings.ToLower(exe), ".exe")
		shells = append(shells, localShell{Name: name, Command: path})
	}
	return shells
}
