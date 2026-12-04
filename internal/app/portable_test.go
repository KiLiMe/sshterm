// portable_test.go is where a portable copy keeps the two files mygo keeps for
// itself: beside the rest of the data, so that the folder travels whole
// (ADR-41).
package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

func TestAPortableCopyKeepsMygosFilesWithTheRest(t *testing.T) {
	var names []mygo.PathName
	var paths []string
	setMygoPaths("/stick/sshterm/data", func(name mygo.PathName, path string) {
		names = append(names, name)
		paths = append(paths, path)
	})
	if len(names) != 2 || names[0] != mygo.PathUserData || names[1] != mygo.PathLogs {
		t.Fatalf("mygo was pointed at %v, want the user data and the logs", names)
	}
	if paths[0] != "/stick/sshterm/data" {
		t.Fatalf("the user data is %q, want the data directory itself", paths[0])
	}
	if want := filepath.Join("/stick/sshterm/data", "logs"); paths[1] != want {
		t.Fatalf("the logs are %q, want %q", paths[1], want)
	}
}

func TestAnInstalledCopyLeavesMygoAlone(t *testing.T) {
	called := false
	setMygoPaths("", func(mygo.PathName, string) { called = true })
	if called {
		t.Fatal("a copy without a data directory moved mygo's files")
	}
}
