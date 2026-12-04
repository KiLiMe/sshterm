// paths.go is where the window's own files are, and what the advanced
// section of the settings does with them: show the folders, and start over
// from the defaults.
package app

import (
	"errors"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"sshterm/internal/store"
)

// OpenSettingsFolder shows the folder settings.json lives in. The file
// itself would open in whatever editor the desktop points .json at, which a
// machine may have none of, so the folder is what opens.
func (a *App) OpenSettingsFolder() {
	dir, err := store.DataDir()
	if err != nil {
		log.Printf("settings folder: %v", err)
		return
	}
	if err := mygo.Shell.OpenPath(dir); err != nil {
		log.Printf("open %s: %v", dir, err)
	}
}

// OpenProgramFolder shows the folder the executable is in.
func (a *App) OpenProgramFolder() {
	exe, err := os.Executable()
	if err != nil {
		log.Printf("program folder: %v", err)
		return
	}
	dir := filepath.Dir(exe)
	if err := mygo.Shell.OpenPath(dir); err != nil {
		log.Printf("open %s: %v", dir, err)
	}
}

// ResetSettings deletes settings.json and starts the window again: the next
// run reads the defaults and probes this machine, as the first one did. The
// hosts, the snippets, the triggers and the workspace stay.
func (a *App) ResetSettings() {
	if path, err := store.SettingsPath(); err != nil {
		log.Printf("settings: %v", err)
	} else if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("settings: %v", err)
	}
	// Nothing is written back on the way out: the file just deleted has to
	// stay deleted, or the next run would read the settings it held.
	a.resetting = true
	mygo.App.Relaunch()
}
