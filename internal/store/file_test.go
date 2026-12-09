// file_test.go is about the two promises the JSON files keep: a save leaves
// either the old file or the new one, never half of each (ADR-78), and a file
// the build cannot read is left where it is instead of being written over.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestASaveReplacesTheFileInOneStep: the bytes of a save go to a temporary file
// that is renamed over the one being saved, and the file the rename replaced is
// kept beside it as a backup.
func TestASaveReplacesTheFileInOneStep(t *testing.T) {
	configDir(t)
	first := HostsFile{Hosts: []Host{{Name: "box", Host: "10.0.0.2"}}}
	if err := SaveHosts(first); err != nil {
		t.Fatalf("SaveHosts: %v", err)
	}
	path, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("the first save kept a backup of a file that was not there: %v", err)
	}
	second := HostsFile{Hosts: []Host{{Name: "box", Host: "10.0.0.3"}, {Name: "web", Host: "10.0.0.4"}}}
	if err := SaveHosts(second); err != nil {
		t.Fatalf("SaveHosts: %v", err)
	}
	got, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts: %v", err)
	}
	if len(got.Hosts) != 2 || got.Hosts[1].Name != "web" {
		t.Fatalf("the file holds %v, want the second list", got.Hosts)
	}
	backup, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("the backup is not readable: %v", err)
	}
	var kept HostsFile
	if err := json.Unmarshal(backup, &kept); err != nil {
		t.Fatalf("the backup is not hosts: %v", err)
	}
	if len(kept.Hosts) != 1 || kept.Hosts[0].Host != "10.0.0.2" {
		t.Fatalf("the backup holds %v, want the list the save replaced", kept.Hosts)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("a temporary file was left behind: %v", err)
	}
}

// TestAFileThatCannotBeReadIsLeftAlone: the half-written file is the only copy
// of what it held, so a read says so and changes nothing.
func TestAFileThatCannotBeReadIsLeftAlone(t *testing.T) {
	configDir(t)
	path, err := ConfigPath()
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
	if _, err := LoadHosts(); err == nil {
		t.Fatal("a half-written hosts file was read as a list")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the file the build could not read is gone: %v", err)
	}
	if string(after) != string(half) {
		t.Fatalf("the file changed: %q", after)
	}
	for _, name := range []string{".bak", ".tmp", ".bad"} {
		if _, err := os.Stat(path + name); !os.IsNotExist(err) {
			t.Fatalf("reading made a %s file: %v", name, err)
		}
	}
}

// TestAFileThatCannotBeReadIsStillSavedOverOnAsk: the window refuses to write
// the empty list it could not read, but a save the user asked for is a save.
func TestAFileThatCannotBeReadIsStillSavedOverOnAsk(t *testing.T) {
	configDir(t)
	path, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"hosts": [`), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := SaveHosts(HostsFile{Hosts: []Host{{Name: "new", Host: "10.0.0.9"}}}); err != nil {
		t.Fatalf("SaveHosts: %v", err)
	}
	got, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts: %v", err)
	}
	if len(got.Hosts) != 1 || got.Hosts[0].Name != "new" {
		t.Fatalf("the file holds %v, want the list that was saved", got.Hosts)
	}
	// What was written over is still there to be read by hand.
	if _, err := os.Stat(filepath.Clean(path + ".bak")); err != nil {
		t.Fatalf("the file the save replaced is gone: %v", err)
	}
}
