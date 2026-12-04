//go:build !windows

package store

// secret_other_test.go checks what loc1: rests on, on the systems that use it
// (ADR-65): a key file of this copy alone, and no way back into a secret
// without it. Store_test.go's TestSecret stays platform-neutral, since a test
// file without a build tag has to compile for Windows too.

import (
	"os"
	"testing"
)

// TestTheKeyIsThisCopysAlone: the secret is sealed under a key file beside the
// other files, saved 0600, and removing it makes the secret unreadable — which
// is what a copy of hosts.json on its own is worth.
func TestTheKeyIsThisCopysAlone(t *testing.T) {
	configDir(t)
	secret, err := Protect("hunter2")
	if err != nil {
		t.Fatalf("Protect: %v", err)
	}
	path, err := dataPath(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("the key is saved %v, want 0600", mode)
	}
	if size := info.Size(); size != keyLen {
		t.Fatalf("the key is %d bytes, want %d", size, keyLen)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Unprotect(secret); err == nil {
		t.Fatal("Unprotect without the key file read the password")
	}
}
