//go:build !windows

package app

import "sshterm/internal/i18n"

// terminalConsole is where the terminals' consoles come from: mygo makes
// them with the system's own pty, so the one on the machine is the one in
// use — there is no second copy for the app to pick between.
func terminalConsole() string { return i18n.T("The system's pty") }

// terminalPath is the file those consoles live in, and there is none to name
// where the pty is the system's own.
func terminalPath() string { return "" }

// useBundledConPTY does nothing here: there is no console of Windows
// Terminal to point at where the terminals are made in the system's pty.
func useBundledConPTY() {}
