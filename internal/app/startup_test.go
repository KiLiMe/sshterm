// startup_test.go holds the seeding of the local terminals: they are hosts
// once, and only when the file does not already name one.
package app

import (
	"testing"

	"sshterm/internal/store"
)

func TestTheLocalTerminalsAreSeededOnce(t *testing.T) {
	hosts, seeded := seedShellHosts(nil)
	if !seeded {
		t.Fatal("an empty hosts file was not seeded")
	}
	if len(hosts) != 3 {
		t.Fatalf("seeded %d hosts, want 3", len(hosts))
	}
	names := []string{T("Local shell"), "cmd", "powershell"}
	for i, h := range hosts {
		if h.Protocol != "shell" {
			t.Fatalf("%s is a %q host, want shell", h.Name, h.Protocol)
		}
		if h.Group != "Shell" {
			t.Fatalf("%s is in %q, want Shell", h.Name, h.Group)
		}
		if h.Name != names[i] {
			t.Fatalf("host %d is %q, want %q", i, h.Name, names[i])
		}
	}
	if hosts[0].Command != "" {
		t.Fatalf("the local terminal names a program: %q", hosts[0].Command)
	}
	if hosts[1].Command != "cmd.exe" || hosts[2].Command != "powershell.exe" {
		t.Fatalf("the named shells are %q and %q", hosts[1].Command, hosts[2].Command)
	}

	// The second run leaves the file alone, which is what makes a deleted
	// terminal stay deleted.
	again, seeded := seedShellHosts(hosts)
	if seeded {
		t.Fatal("the hosts were seeded twice")
	}
	if len(again) != len(hosts) {
		t.Fatalf("the hosts became %d rows, want %d", len(again), len(hosts))
	}
}

func TestAHostsFileWithAShellIsLeftAlone(t *testing.T) {
	mine := []store.Host{{Name: "my shell", Protocol: "shell", Command: "pwsh.exe"}}
	got, seeded := seedShellHosts(mine)
	if seeded {
		t.Fatal("a hosts file with a local shell was seeded")
	}
	if len(got) != 1 || got[0].Name != "my shell" {
		t.Fatalf("the hosts changed: %v", got)
	}
}
