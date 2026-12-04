package app

// secret_test.go is the promise of 记住密码 on every platform: a password the
// user asked to keep comes back the next time, without being kept in the open
// (ADR-65).

import (
	"strings"
	"testing"

	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// TestASavedPasswordComesBack keeps a password the way the password card does,
// writes the hosts, and reads the password back the way a dial does: a host
// with a kept password dials with it instead of asking again.
func TestASavedPasswordComesBack(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	a := &App{State: &ui.State{}}
	a.Settings.SavePasswords = true
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.1", User: "root"}}
	a.KeepPassword(a.Hosts[0].ID(), "hunter2")
	kept := a.Hosts[0].Secret
	if kept == "" {
		t.Fatal("the password was not kept: nothing was sealed")
	}
	if strings.Contains(kept, "hunter2") {
		t.Fatalf("the password was kept in the open: %q", kept)
	}
	// The file is what the next start reads: the secret has to survive it.
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		t.Fatalf("save hosts: %v", err)
	}
	f, err := store.LoadHosts()
	if err != nil {
		t.Fatalf("load hosts: %v", err)
	}
	if len(f.Hosts) != 1 {
		t.Fatalf("the file has %d hosts, want 1", len(f.Hosts))
	}
	if got := a.secretOf(f.Hosts[0]); got != "hunter2" {
		t.Fatalf("secretOf = %q, want hunter2", got)
	}
}
