//go:build !windows

// shells_other_test.go holds the reading of a POSIX machine's shells: the
// user's own first, what /etc/shells offers, and /bin/sh for the rest.
package app

import (
	"errors"
	"testing"

	"sshterm/internal/store"
)

// fakeMachine answers like a POSIX system: these shells are in /etc/shells,
// these are installed, and this is the user's own shell.
func fakeMachine(file string, installed []string, envShell string) (string, func(string) ([]byte, error), func(string) (string, error)) {
	has := make(map[string]bool, len(installed))
	for _, path := range installed {
		has[path] = true
	}
	readFile := func(path string) ([]byte, error) {
		if path != shellsFile {
			return nil, errors.New("no such file")
		}
		return []byte(file), nil
	}
	lookPath := func(path string) (string, error) {
		if has[path] {
			return path, nil
		}
		return "", errors.New("not found")
	}
	return envShell, readFile, lookPath
}

const shellsFileContents = `# Pathnames of valid login shells.
/bin/sh
/bin/bash
/bin/rbash
/usr/bin/fish
/usr/bin/git-shell
/usr/bin/systemd-home-fallback-shell
`

func TestTheUsersOwnShellComesFirst(t *testing.T) {
	env, read, look := fakeMachine(shellsFileContents, []string{"/bin/sh", "/bin/bash", "/usr/bin/fish", "/bin/zsh"}, "/bin/zsh")
	got := discover(env, read, look)
	if len(got) == 0 || got[0].Name != "zsh" || got[0].Command != "/bin/zsh" {
		t.Fatalf("the first shell is %v, want the user's own /bin/zsh", got)
	}
}

func TestOnlyShellsATabCanRun(t *testing.T) {
	// git-shell and rbash are in the file but a tab of them exits at once,
	// and fallback-shell is not a shell anyone runs: none of them is seeded.
	env, read, look := fakeMachine(shellsFileContents, []string{
		"/bin/sh", "/bin/bash", "/bin/rbash", "/usr/bin/fish",
		"/usr/bin/git-shell", "/usr/bin/systemd-home-fallback-shell",
	}, "")
	got := discover(env, read, look)
	names := make([]string, 0, len(got))
	for _, sh := range got {
		names = append(names, sh.Name)
	}
	want := []string{"sh", "bash", "fish"} // the order the file lists them in
	if len(names) != len(want) {
		t.Fatalf("the shells are %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("the shells are %v, want %v", names, want)
		}
	}
}

func TestAShellThatIsNotInstalledIsNotSeeded(t *testing.T) {
	env, read, look := fakeMachine(shellsFileContents, []string{"/bin/sh"}, "")
	got := discover(env, read, look)
	if len(got) != 1 || got[0].Name != "sh" {
		t.Fatalf("the shells are %v, want just sh", got)
	}
}

func TestTheSameShellTwiceIsOneRow(t *testing.T) {
	// /bin/sh, /usr/bin/sh and the fallback are all one shell, and a row
	// that says "sh" twice is a row that opens the same tab twice.
	env, read, look := fakeMachine("/usr/bin/sh\n/bin/sh\n", []string{"/bin/sh", "/usr/bin/sh"}, "/bin/sh")
	got := discover(env, read, look)
	if len(got) != 1 || got[0].Name != "sh" {
		t.Fatalf("the shells are %v, want one sh", got)
	}
}

func TestASystemWithoutTheShellsFileStillHasSh(t *testing.T) {
	read := func(string) ([]byte, error) { return nil, errors.New("no such file") }
	look := func(path string) (string, error) {
		if path == "/bin/sh" {
			return path, nil
		}
		return "", errors.New("not found")
	}
	got := discover("", read, look)
	if len(got) != 1 || got[0].Name != "sh" || got[0].Command != "/bin/sh" {
		t.Fatalf("the shells are %v, want /bin/sh", got)
	}
}

func TestAdoptingAShellThatIsNotThereYet(t *testing.T) {
	hosts := []store.Host{
		{Name: "Local shell", Protocol: "shell", Group: "Shell"},
		{Name: "bash", Protocol: "shell", Command: "/bin/bash", Group: "Shell", Discovered: true},
	}
	shells := []localShell{
		{Name: "bash", Command: "/usr/bin/bash"},
		{Name: "zsh", Command: "/bin/zsh"},
	}
	got, c := adoptShells(hosts, shells)
	if c.Added != 1 || c != (shellAdopt{Added: 1, Moved: 1}) {
		t.Fatalf("adopting changed %+v, want one added and one moved", c)
	}
	if len(got) != 3 || got[2].Name != "zsh" || got[2].Command != "/bin/zsh" ||
		got[2].Group != "Shell" || got[2].Protocol != "shell" || !got[2].Discovered {
		t.Fatalf("the hosts are %v, want zsh added last as a discovered shell", got)
	}
	// A discovered row carries the program the machine puts the shell at.
	if got[1].Command != "/usr/bin/bash" {
		t.Fatalf("bash runs %q, want the /usr/bin/bash the probe found", got[1].Command)
	}
	// The local terminal is not a shell the machine names: nothing touches it.
	if got[0].Command != "" || got[0].Discovered {
		t.Fatalf("the local terminal was adopted: %+v", got[0])
	}
}

func TestAUserRowIsNotAdopted(t *testing.T) {
	// A row the user made is that shell under another name, with arguments
	// and a folder of its own: it is not added a second time, and it is not
	// rewritten either.
	mine := store.Host{
		Name: "my shell", Protocol: "shell", Command: "/usr/bin/zsh",
		Args: "-l", Dir: "/srv", Group: "Shell",
	}
	got, c := adoptShells([]store.Host{mine}, []localShell{{Name: "zsh", Command: "/bin/zsh"}})
	if c.changed() || len(got) != 1 {
		t.Fatalf("adopting changed %+v and the hosts %v, want the row left alone", c, got)
	}
	if got[0].Command != mine.Command || got[0].Args != mine.Args ||
		got[0].Dir != mine.Dir || got[0].Name != mine.Name || got[0].Hidden {
		t.Fatalf("the row became %+v, want %+v", got[0], mine)
	}
}

func TestAShellThatIsGoneIsHiddenNotDeleted(t *testing.T) {
	hosts := []store.Host{
		{Name: "Local shell", Protocol: "shell", Group: "Shell"},
		{Name: "bash", Protocol: "shell", Command: "/bin/bash", Group: "Shell", Discovered: true},
		{Name: "zsh", Protocol: "shell", Command: "/bin/zsh", Group: "Shell", Discovered: true},
	}
	got, c := adoptShells(hosts, []localShell{{Name: "bash", Command: "/bin/bash"}})
	if c.Hidden != 1 || c.Added != 0 || len(got) != 3 {
		t.Fatalf("adopting changed %+v and the hosts %v, want zsh hidden and kept", c, got)
	}
	if !got[2].Hidden || !got[2].Gone() {
		t.Fatalf("zsh is %+v, want it hidden", got[2])
	}
	if got[0].Hidden || got[1].Hidden {
		t.Fatalf("the hosts are %v, want only the shell that is gone hidden", got)
	}

	// Probing again finds it still gone and changes nothing.
	got, c = adoptShells(got, []localShell{{Name: "bash", Command: "/bin/bash"}})
	if c.changed() || !got[2].Hidden {
		t.Fatalf("the second probe changed %+v, want nothing", c)
	}

	// The shell comes back: so does the row, in the place it was.
	got, c = adoptShells(got, []localShell{
		{Name: "bash", Command: "/bin/bash"},
		{Name: "zsh", Command: "/usr/local/bin/zsh"},
	})
	if c != (shellAdopt{Moved: 1, Unhidden: 1}) || got[2].Hidden || got[2].Command != "/usr/local/bin/zsh" {
		t.Fatalf("the shell that came back changed %+v and the host %+v", c, got[2])
	}
}

func TestAdoptingNothingWhenTheMachineHasNothingNew(t *testing.T) {
	got, c := adoptShells(nil, nil)
	if c.changed() || len(got) != 0 {
		t.Fatalf("a machine with no shells changed %+v: %v", c, got)
	}
}
