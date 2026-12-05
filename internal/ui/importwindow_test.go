package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// anImport is what the app hands the window after it read ~/.ssh/config: the
// file, the hosts it added and, when there were none, why.
func anImport(hosts ...store.Host) *ImportReport {
	return &ImportReport{File: "/home/me/.ssh/config", Hosts: hosts}
}

// TestTheWindowSaysWhatCameIn: the report names the count, the file it read and
// each host by the name and the address the panel will show it under — the two
// things that say the import did what the click asked for (ADR-74).
func TestTheWindowSaysWhatCameIn(t *testing.T) {
	english(t)
	st := &State{Act: &pageActions{}}
	st.Import = anImport(
		store.Host{Name: "prod-web", Host: "10.0.0.1", User: "root", Port: 22},
		store.Host{Name: "db", Host: "db.example", Port: 2222},
	)
	tt := myui.NewTester(func(c *myui.Context) { importCard(c, st) }, 520, 480)
	for _, want := range []string{
		"2 hosts were added.",
		"/home/me/.ssh/config",
		"prod-web",
		"root@10.0.0.1:22",
		"db",
		"db.example:2222",
		T("Done"),
	} {
		if !tt.HasText(want) {
			t.Fatalf("the window does not say %q, texts were %q", want, tt.Texts())
		}
	}
}

// TestOneHostIsCountedInTheSingular: "1 hosts" is the sentence that makes a
// window look finished by halves.
func TestOneHostIsCountedInTheSingular(t *testing.T) {
	english(t)
	st := &State{Act: &pageActions{}}
	st.Import = anImport(store.Host{Name: "db", Host: "db.example"})
	tt := myui.NewTester(func(c *myui.Context) { importCard(c, st) }, 520, 480)
	if !tt.HasText("1 host was added.") || tt.HasText("1 hosts were added.") {
		t.Fatalf("one host reads as %q", tt.Texts())
	}
}

// TestAnImportThatNamedNothingSaysSo: a file that is not there, one that does
// not parse and a list that already has every name are three answers, and the
// window says the one it has rather than showing an empty list that reads like
// a window that failed to load.
func TestAnImportThatNamedNothingSaysSo(t *testing.T) {
	english(t)
	empty := &State{Act: &pageActions{}}
	empty.Import = anImport()
	tt := myui.NewTester(func(c *myui.Context) { importCard(c, empty) }, 520, 480)
	if !tt.HasText("Nothing in ~/.ssh/config is new.") || !tt.HasText("/home/me/.ssh/config") {
		t.Fatalf("an import with nothing new says %q", tt.Texts())
	}

	broken := &State{Act: &pageActions{}}
	broken.Import = anImport()
	broken.Import.Note = "~/.ssh/config was not read: open /home/me/.ssh/config: no such file or directory"
	tt = myui.NewTester(func(c *myui.Context) { importCard(c, broken) }, 520, 480)
	if !tt.HasText("Nothing was imported.") || !tt.HasText(broken.Import.Note) {
		t.Fatalf("an import that read nothing says %q", tt.Texts())
	}
}

// TestDoneShutsTheImportWindow: the window cannot close itself, so the button
// asks the app to (ADR-67). Escape is formWindow's, and formwindow_test.go
// holds it for every window built on it.
func TestDoneShutsTheImportWindow(t *testing.T) {
	english(t)
	act := &pageActions{}
	st := &State{Act: act}
	st.Import = anImport(store.Host{Name: "db", Host: "db.example"})
	tt := myui.NewTester(func(c *myui.Context) { importCard(c, st) }, 520, 480)
	tt.Click(T("Done"))
	if len(act.closed) != 1 || act.closed[0] != SurfaceImport {
		t.Fatalf("Done asked to close %v", act.closed)
	}
}
