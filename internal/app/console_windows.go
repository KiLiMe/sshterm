//go:build windows

package app

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/i18n"
)

// terminalConsole is where the terminals' consoles come from, and it is mygo
// that knows: its terminals are made in the ConPTY the program ships beside
// itself when there is one — the console of Windows Terminal, which hands a
// program what the terminal writes into its input — and in Windows' own
// otherwise. The name of the file says which, since the two behave differently
// and a bug report has to say which one it was.
func terminalConsole() string {
	info := terminal.ConPTY()
	if info.Path != "" {
		return i18n.T("The ConPTY this program ships")
	}
	return i18n.T("The ConPTY Windows ships")
}

// terminalPath is the conpty.dll the terminals are made in, and "" when it is
// the one in kernel32: a person who put a copy in MYGO_CONPTY is owed the
// path, so that they can see their copy is the one in use.
func terminalPath() string { return terminal.ConPTY().Path }

// useBundledConPTY points MYGO_CONPTY at the conpty\ directory beside the
// program, which is where the release ships the console of Windows Terminal:
// mygo looks for conpty.dll directly beside the executable, but two files of
// their own are easier to see, and to replace, in a directory. A person who
// named their own copy keeps it — their environment is read before this runs.
func useBundledConPTY() {
	if os.Getenv("MYGO_CONPTY") != "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Join(filepath.Dir(exe), "conpty")
	if _, err := os.Stat(filepath.Join(dir, "conpty.dll")); err != nil {
		return
	}
	os.Setenv("MYGO_CONPTY", dir)
}
