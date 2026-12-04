package app

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"sshterm/internal/ui"
)

// TestTheCardIsFilledFromThisBuild: the card about the program names the
// version this build was made from, the mygo it links, and the machine it
// runs on — all of it read here, since the interface can read none of it.
func TestTheCardIsFilledFromThisBuild(t *testing.T) {
	a := &App{State: &ui.State{}}
	got := a.about()
	if got.Version != Version {
		t.Fatalf("the card names version %q, the build is %q", got.Version, Version)
	}
	if got.Mygo != mygo.Version {
		t.Fatalf("the card names mygo %q, the build links %q", got.Mygo, mygo.Version)
	}
	if got.Go != runtime.Version() {
		t.Fatalf("the card names %q, the build is %q", got.Go, runtime.Version())
	}
	if got.Platform != runtime.GOOS+"/"+runtime.GOARCH {
		t.Fatalf("the card names platform %q", got.Platform)
	}
	if strings.Contains(got.Project, "://") {
		t.Fatalf("the card shows the page with its scheme: %q", got.Project)
	}
	if !strings.HasSuffix(got.Settings, "settings.json") {
		t.Fatalf("the card names the settings file as %q", got.Settings)
	}
}

// TestACommitIsShortEnoughToRead: a revision is shown as the seven letters
// people compare, not the forty the toolchain stamped.
func TestACommitIsShortEnoughToRead(t *testing.T) {
	if rev := revision(); len(rev) > 7+len("-dirty") {
		t.Fatalf("the card would show the whole commit: %q", rev)
	}
}

// TestAPageThatCannotOpenIsSaidOnTheCard: the button hands the work to the
// app, and a desktop with no browser gets a reason on the card rather than a
// button that does nothing.
func TestAPageThatCannotOpenIsSaidOnTheCard(t *testing.T) {
	old := openPage
	t.Cleanup(func() { openPage = old })

	a := &App{State: &ui.State{}}
	a.OpenAbout()
	openPage = func(string) error { return errors.New("no browser is set") }
	a.OpenProjectPage()
	if a.About.Note == "" || !strings.Contains(a.About.Note, "no browser is set") {
		t.Fatalf("the card does not say why: %q", a.About.Note)
	}
	openPage = func(string) error { return nil }
	a.OpenProjectPage()
	if a.About.Note != "" {
		t.Fatalf("the card keeps a note after the page opened: %q", a.About.Note)
	}
}

// TestTheLogsAreOnlyNamedWhenTheyAreKept: a folder named on the card is a
// promise that something is in it.
func TestTheLogsAreOnlyNamedWhenTheyAreKept(t *testing.T) {
	dir := t.TempDir()
	a := &App{State: &ui.State{}}
	a.Settings.Log = false
	if got := a.about().Logs; got != "" {
		t.Fatalf("the card names a log folder nothing writes to: %q", got)
	}
	a.Settings.Log, a.Settings.LogDir = true, dir
	if got := a.about().Logs; got != filepath.Clean(dir) {
		t.Fatalf("the card names the log folder as %q, the settings say %q", got, dir)
	}
}
