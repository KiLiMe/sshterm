// startup_test.go holds the seeding of the local terminals: they are hosts
// once, and only when the file does not already name one, and which shells
// they are comes from the machine.
package app

import (
	"testing"

	"sshterm/internal/store"
	"sshterm/internal/ui"
)

func TestTheLocalTerminalsAreSeededOnce(t *testing.T) {
	shells := discoverShells()
	if len(shells) == 0 {
		t.Fatal("this machine reports no shells at all")
	}
	hosts, seeded := seedShellHosts(nil)
	if !seeded {
		t.Fatal("an empty hosts file was not seeded")
	}
	if len(hosts) != len(shells) {
		t.Fatalf("seeded %d hosts, want the %d shells", len(hosts), len(shells))
	}
	for i, h := range hosts {
		if h.Protocol != "shell" {
			t.Fatalf("%s is a %q host, want shell", h.Name, h.Protocol)
		}
		if h.Group != "Shell" {
			t.Fatalf("%s is in %q, want Shell", h.Name, h.Group)
		}
		if h.Name != shells[i].Name {
			t.Fatalf("host %d is %q, want %q", i, h.Name, shells[i].Name)
		}
		// Every row names a program: a row that names none would be the tab
		// the window can start itself (ADR-42).
		if h.Command == "" || h.Command != shells[i].Command {
			t.Fatalf("%s runs %q, want %q", h.Name, h.Command, shells[i].Command)
		}
		if !h.Discovered || h.Hidden {
			t.Fatalf("%s is %+v, want a discovered shell that shows", h.Name, h)
		}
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

// TestRediscoveringTheShellsWritesWhatIsNew: the advanced section's button
// asks the machine again and leaves the rows already in the file alone.
func TestRediscoveringTheShellsWritesWhatIsNew(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	mine := host{Name: "Local shell", Protocol: "shell", Group: "Shell"}
	a := &App{State: &ui.State{}}
	a.Hosts = []host{mine}
	found, added := a.RediscoverShells()
	if found == 0 || added != found {
		t.Fatalf("probed %d shells and added %d, want all of them", found, added)
	}
	if got := len(a.Hosts); got != found+1 {
		t.Fatalf("the window has %d hosts, want the local terminal and %d shells", got, found)
	}
	if a.Hosts[0].Command != "" {
		t.Fatalf("the local terminal was given a program: %q", a.Hosts[0].Command)
	}

	// What was added is in the file, so the next run lists it.
	saved, err := store.LoadHosts()
	if err != nil {
		t.Fatalf("the hosts were not written: %v", err)
	}
	if len(saved.Hosts) != found+1 {
		t.Fatalf("hosts.json has %d hosts, want %d", len(saved.Hosts), found+1)
	}

	// The second probe finds the same shells and adds none of them again.
	found2, added2 := a.RediscoverShells()
	if added2 != 0 || found2 != found {
		t.Fatalf("probing twice added %d more of %d shells", added2, found2)
	}
}

// TestAShellIsRecognisedByItsProgram: a row reads "cmd" while the program it
// runs is "cmd.exe", so a probe has to recognise the row it made by the
// program (ADR-39). Keyed by the row's name it did not, and on Windows every
// probe both hid the row it had just made and added a copy of it.
func TestAShellIsRecognisedByItsProgram(t *testing.T) {
	shells := []localShell{{Name: "cmd", Command: "cmd.exe"}}
	hosts, c := adoptShells(nil, shells)
	if c.Added != 1 || len(hosts) != 1 {
		t.Fatalf("the first probe changed %+v and the hosts %v, want one added", c, hosts)
	}
	got, c := adoptShells(hosts, shells)
	if c.changed() || len(got) != 1 || got[0].Hidden {
		t.Fatalf("the second probe changed %+v and the hosts %v, want the row left alone", c, got)
	}
}

// TestRediscoveringHidesAShellThisMachineNoLongerHas: a shell that is gone
// leaves the panel but stays in the file, and the row that hid it is the only
// thing the delete button takes.
func TestRediscoveringHidesAShellThisMachineNoLongerHas(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := &App{State: &ui.State{}}
	a.Hosts = []host{
		{Name: "Local shell", Protocol: "shell", Group: "Shell"},
		{Name: "gone", Protocol: "shell", Command: "/bin/gone", Group: "Shell", Discovered: true},
	}
	mine := host{Name: "mine", Host: "10.0.0.1", User: "root"}
	a.Hosts = append(a.Hosts, mine)

	found, added := a.RediscoverShells()
	if added != found {
		t.Fatalf("added %d of %d shells", added, found)
	}
	if !a.Hosts[1].Gone() {
		t.Fatalf("the shell that is gone is %+v, want it hidden", a.Hosts[1])
	}
	if a.Hosts[0].Hidden {
		t.Fatal("the local terminal was hidden")
	}
	kept := false
	for _, h := range a.Hosts {
		kept = kept || h.Name == "mine"
	}
	if !kept {
		t.Fatalf("an SSH host was not kept: %v", a.Hosts)
	}
	saved, err := store.LoadHosts()
	if err != nil {
		t.Fatalf("the hosts were not written: %v", err)
	}
	if !saved.Hosts[1].Gone() {
		t.Fatalf("hosts.json has %+v, want the gone shell hidden in the file too", saved.Hosts[1])
	}

	// The button deletes the row that was hidden and nothing else.
	before := len(a.Hosts)
	if dropped := a.ForgetGoneShells(); dropped != 1 {
		t.Fatalf("deleted %d rows, want the one shell that is gone", dropped)
	}
	if len(a.Hosts) != before-1 || a.Hosts[1].Name == "gone" {
		t.Fatalf("the hosts are %v, want the hidden row gone", a.Hosts)
	}
	saved, err = store.LoadHosts()
	if err != nil {
		t.Fatalf("the hosts were not written: %v", err)
	}
	for _, h := range saved.Hosts {
		if h.Gone() {
			t.Fatalf("hosts.json still has %+v", h)
		}
	}

	// Nothing hidden: nothing to delete, and nothing to write.
	if dropped := a.ForgetGoneShells(); dropped != 0 {
		t.Fatalf("deleted %d rows of nothing", dropped)
	}
}
