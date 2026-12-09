// hosts_test.go is about the window's first look at the saved hosts: a file it
// cannot read is an error and not a first run (ADR-78).
package app

import (
	"os"
	"path/filepath"
	"testing"

	"sshterm/internal/store"
)

// halfWritten puts a hosts file that stops mid-address in a configuration
// directory of the test's own, and returns its path and its bytes.
func halfWritten(t *testing.T) (string, []byte) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	path, err := store.ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	half := []byte(`{"hosts": [{"name": "box", "host": "10.0.`)
	if err := os.WriteFile(path, half, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path, half
}

// TestAHostsFileThatCannotBeReadIsNotOverwritten: a save of the three shell
// rows the window seeds would write them over the file, and the user's hosts
// went with them the next time the window opened.
func TestAHostsFileThatCannotBeReadIsNotOverwritten(t *testing.T) {
	path, half := halfWritten(t)
	hosts, err := loadHosts()
	if err == nil {
		t.Fatal("a half-written hosts file was read as a list")
	}
	if hosts != nil {
		t.Fatalf("the window took %v from a file it could not read", hosts)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the hosts file is gone: %v", err)
	}
	if string(after) != string(half) {
		t.Fatalf("the hosts file was written over: %q", after)
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("the window backed up a file it did not read: %v", err)
	}
}

// TestAFirstRunSeedsTheShellsAndWritesThem: a hosts file that is not there is
// the one case a first run is, and the rows it makes are saved so the next run
// lists them.
func TestAFirstRunSeedsTheShellsAndWritesThem(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	hosts, err := loadHosts()
	if err != nil {
		t.Fatalf("loadHosts: %v", err)
	}
	shells := 0
	for _, h := range hosts {
		if h.Protocol == "shell" && h.Discovered {
			shells++
		}
	}
	if shells == 0 {
		t.Fatalf("the first run made %v, want the shells this machine has", hosts)
	}
	saved, err := store.LoadHosts()
	if err != nil {
		t.Fatalf("the seeded hosts were not written: %v", err)
	}
	if len(saved.Hosts) != len(hosts) {
		t.Fatalf("hosts.json has %d hosts, want the %d the window made", len(saved.Hosts), len(hosts))
	}
}
