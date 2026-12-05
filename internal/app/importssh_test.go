package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// sshAnswers is what ~/.ssh/config says about a host, without a file: the
// import reads the names off the config the package points at and the values
// of each name off sshFile, so a test that wants a HostName answers here.
type sshAnswers map[string]map[string]string

func (a sshAnswers) Get(alias, key string) string { return a[alias][key] }

func (a sshAnswers) GetAll(alias, key string) []string {
	if v := a[alias][key]; v != "" {
		return []string{v}
	}
	return nil
}

// Default is the value the ssh package would name when the file names none.
// This answers "" for every key, so what a test sets is what the import reads.
func (a sshAnswers) Default(string) string { return "" }

// anSSHConfig writes a ~/.ssh/config and points the app at it, with the values
// each alias resolves to. hosts.json is kept in a folder of the test's, so the
// machine running the tests takes no part in them.
func anSSHConfig(t *testing.T, body string, answers sshAnswers) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	wasPath, wasFile := sshConfigPath, sshFile
	sshConfigPath = func() string { return path }
	sshFile = answers
	t.Cleanup(func() { sshConfigPath, sshFile = wasPath, wasFile })
	return path
}

// speakingEnglish puts the words back to English: the app composes the note the
// window shows, and a test wants to read it.
func speakingEnglish(t *testing.T) {
	t.Helper()
	was := i18n.Lang()
	i18n.Set("en")
	t.Cleanup(func() { i18n.Set(was) })
}

// TestAnImportSaysWhatCameIn: the import raises the window with the file it
// read, the hosts it added and the two things the panel will show them by —
// which is the point of the window (ADR-74). A name the list already has is not
// added twice, and a name that was added is not listed twice either.
func TestAnImportSaysWhatCameIn(t *testing.T) {
	speakingEnglish(t)
	path := anSSHConfig(t,
		"Host prod-web\n  HostName 10.0.0.1\n  User root\n\nHost db\n  HostName db.example\n  Port 2222\n",
		sshAnswers{"prod-web": {"HostName": "10.0.0.1", "User": "root"}, "db": {"HostName": "db.example", "Port": "2222"}},
	)
	a := &App{State: &ui.State{Hosts: []store.Host{{Name: "prod-web", Host: "10.0.0.1", User: "root"}}}}
	a.ImportSSH()

	if a.Import == nil {
		t.Fatal("the import raised no window to say what came in")
	}
	if a.Import.File != path {
		t.Fatalf("the window names the file as %q, it is %q", a.Import.File, path)
	}
	if a.Import.Note != "" {
		t.Fatalf("an import that worked says %q", a.Import.Note)
	}
	if len(a.Import.Hosts) != 1 {
		t.Fatalf("the window lists %+v, wanted the one host that was not saved", a.Import.Hosts)
	}
	if got := a.Import.Hosts[0]; got.Name != "db" || got.Host != "db.example" || got.Port != 2222 {
		t.Fatalf("the window lists %+v", got)
	}
	if len(a.Hosts) != 2 {
		t.Fatalf("the panel holds %+v", a.Hosts)
	}
}

// TestAnImportWithoutAFileSaysWhy: a file that is not there is not "nothing
// new", and the window would be lying if it said so.
func TestAnImportWithoutAFileSaysWhy(t *testing.T) {
	speakingEnglish(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	was := sshConfigPath
	sshConfigPath = func() string { return filepath.Join(t.TempDir(), "config") }
	t.Cleanup(func() { sshConfigPath = was })

	a := &App{State: &ui.State{}}
	a.ImportSSH()
	if a.Import == nil || len(a.Import.Hosts) != 0 {
		t.Fatalf("the window lists %+v", a.Import)
	}
	if !strings.Contains(a.Import.Note, "~/.ssh/config was not read") {
		t.Fatalf("the window does not say why nothing came in: %q", a.Import.Note)
	}
	if len(a.Hosts) != 0 {
		t.Fatalf("a file that could not be read added %+v", a.Hosts)
	}
}

// TestTheSecondImportSaysNothingIsNew: the panel already has every name, which
// is good news and is told without the colour an error gets.
func TestTheSecondImportSaysNothingIsNew(t *testing.T) {
	speakingEnglish(t)
	anSSHConfig(t, "Host db\n  HostName db.example\n", sshAnswers{"db": {"HostName": "db.example"}})
	a := &App{State: &ui.State{}}
	a.ImportSSH()
	a.ImportSSH()
	if len(a.Import.Hosts) != 0 || a.Import.Note != "" {
		t.Fatalf("the second import says %+v", a.Import)
	}
	if len(a.Hosts) != 1 {
		t.Fatalf("the same name came in twice: %+v", a.Hosts)
	}
}

// TestClosingTheImportWindowDropsItsReport: the report belongs to the window
// (ADR-67): a flag left standing would draw a report nothing shows.
func TestClosingTheImportWindowDropsItsReport(t *testing.T) {
	a := &App{State: &ui.State{Import: &ui.ImportReport{File: "config"}}}
	a.CloseSurface(ui.SurfaceImport)
	if a.Import != nil {
		t.Fatalf("the report outlived its window: %+v", a.Import)
	}
}
