// about.go is the card about the program: what this build is, what it was
// built from, and where it keeps its files. All of it is read here, since the
// interface cannot read the program it is drawn in.
package app

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/egoist/mygo"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// projectPage is the project's page: the card names it and its button opens
// it.
const projectPage = "https://github.com/KiLiMe/sshterm"

// openPage opens a page in the desktop's browser. It is a variable so a test
// can watch the card's button without starting one. OpenExternal, not
// OpenPath: a path is turned into a file: URI, so a URL handed to it arrives
// at the browser as "file:///…/https:/github.com/…" and the desktop answers
// "Error when getting information for file …: No such file or directory".
var openPage = mygo.Shell.OpenExternal

// OpenAbout raises the window about the program (ADR-67).
func (a *App) OpenAbout() {
	about := a.about()
	a.About = &about
	a.openForm(formAbout)
}

// OpenProjectPage opens the project's page, and says so on the card when the
// desktop has no browser to open it with: a button that does nothing when it
// is clicked gets clicked again.
func (a *App) OpenProjectPage() {
	if a.About == nil {
		return
	}
	if err := openPage(projectPage); err != nil {
		a.About.Note = fmt.Sprintf(i18n.T("The project page could not be opened: %v"), err)
		a.Invalidate()
		return
	}
	a.About.Note = ""
	a.Invalidate()
}

// about is what the card says: the version this build names, the commit it
// came from when the toolchain stamped one, and the files of this machine.
func (a *App) about() ui.About {
	return ui.About{
		Version:  Version,
		Revision: revision(),
		Mygo:     mygo.Version,
		Go:       runtime.Version(),
		Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Portable: store.Portable(),
		Terminal: terminalConsole(),
		Console:  terminalPath(),
		Settings: a.settingsFile(),
		Logs:     a.logFolder(),
		Project:  strings.TrimPrefix(projectPage, "https://"),
	}
}

// settingsFile is the file the settings are kept in, named in full: the
// settings' folder comes from the run, the file within it is fixed.
func (a *App) settingsFile() string {
	path, err := store.SettingsPath()
	if err != nil {
		return a.SettingsDir
	}
	return path
}

// logFolder is where session logs go, and "" when they are not kept: a
// folder named on the card is a promise that something is in it.
func (a *App) logFolder() string {
	if !a.Settings.Log {
		return ""
	}
	dir, err := logFolder(a.Settings.LogDir)
	if err != nil {
		return ""
	}
	return dir
}

// revision is the commit this build came from, as the toolchain stamped it
// into the binary when it was built in a checkout, and "" when it stamped
// none. The last word says the tree had edits the commit does not hold.
func revision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	var rev, dirty string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "-dirty"
			}
		}
	}
	if rev == "" {
		return ""
	}
	if len(rev) > 7 {
		rev = rev[:7]
	}
	return rev + dirty
}
