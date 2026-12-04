package store

import (
	"os"
	"path/filepath"
	"testing"
)

// besideProgram puts a program of its own in a folder of the test's, and
// returns that folder: the data directory goes in it when a test asks for one.
func besideProgram(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	was := exeDir
	exeDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { exeDir = was })
	return dir
}

func TestADataDirectoryBesideTheProgramIsThePortableOne(t *testing.T) {
	dir := besideProgram(t)
	data := filepath.Join(dir, "data")
	if err := os.Mkdir(data, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	got, err := DataDir()
	if err != nil {
		t.Fatalf("DataDir: %v", err)
	}
	if got != data {
		t.Fatalf("the files stay in %q, not beside the program", got)
	}
	if !Portable() {
		t.Fatal("a copy with its files beside it does not call itself portable")
	}
}

func TestACopyWithoutDataBesideItUsesTheConfigurationDirectory(t *testing.T) {
	besideProgram(t)
	configDir(t)
	dir, err := DataDir()
	if err != nil {
		t.Fatalf("DataDir: %v", err)
	}
	if filepath.Base(dir) != "sshterm" {
		t.Fatalf("the files stay in %q, not in the configuration directory", dir)
	}
	if Portable() {
		t.Fatal("a copy without a data directory beside it calls itself portable")
	}
}

func TestAFileCalledDataIsNotAPortableCopy(t *testing.T) {
	dir := besideProgram(t)
	configDir(t)
	if err := os.WriteFile(filepath.Join(dir, "data"), []byte("not a folder"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if Portable() {
		t.Fatal("a file called data makes a copy portable")
	}
}
