//go:build windows

// shells_windows_test.go holds the probing of a Windows machine's shells: what
// is on the path, in the order the panel lists them.
package app

import (
	"errors"
	"testing"
)

// fakePath answers like a Windows machine: these programs are on the path.
func fakePath(programs map[string]string) func(string) (string, error) {
	return func(exe string) (string, error) {
		if path, ok := programs[exe]; ok {
			return path, nil
		}
		return "", errors.New("not found")
	}
}

func TestPowerShellSevenComesFirst(t *testing.T) {
	// A machine with all three lists them in the order a person wants them:
	// pwsh, then the Windows PowerShell it replaced, then the console host.
	got := discover(fakePath(map[string]string{
		"pwsh.exe":       `C:\Program Files\PowerShell\7\pwsh.exe`,
		"powershell.exe": `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`,
		"cmd.exe":        `C:\Windows\System32\cmd.exe`,
	}))
	want := []localShell{
		{Name: "pwsh", Command: `C:\Program Files\PowerShell\7\pwsh.exe`},
		{Name: "powershell", Command: `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`},
		{Name: "cmd", Command: `C:\Windows\System32\cmd.exe`},
	}
	if len(got) != len(want) {
		t.Fatalf("the shells are %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the shells are %v, want %v", got, want)
		}
	}
}

func TestAShellThatIsNotOnThePathIsNotSeeded(t *testing.T) {
	// Windows PowerShell is not installed on this machine, and PowerShell 7
	// sits somewhere the path does not name: one row, the console host.
	got := discover(fakePath(map[string]string{"cmd.exe": `C:\Windows\System32\cmd.exe`}))
	if len(got) != 1 || got[0].Name != "cmd" {
		t.Fatalf("the shells are %v, want just cmd", got)
	}
}

func TestAWindowsShellRowReadsWithoutExe(t *testing.T) {
	// The row is what the panel shows and what a host is saved under; the
	// program is the path, so a rediscover can move it when it moves.
	got := discover(fakePath(map[string]string{"pwsh.exe": `I:\Scoop\shims\pwsh.exe`}))
	if len(got) != 1 || got[0].Name != "pwsh" || got[0].Command != `I:\Scoop\shims\pwsh.exe` {
		t.Fatalf("the shell is %+v, want pwsh at the path the probe found", got)
	}
}

func TestAMachineWithNothingOnThePathHasNoRows(t *testing.T) {
	if got := discover(fakePath(nil)); len(got) != 0 {
		t.Fatalf("a machine with an empty path seeded %v", got)
	}
}
