package app

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// newHostKey is a key of the shape a server has, made here so a test needs no
// server to compare against.
func newHostKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return signer.PublicKey()
}

// homeWithKnownHosts points the home directory at a temporary one and writes
// the lines into its known_hosts, so trusting or forgetting writes there.
func homeWithKnownHosts(t *testing.T, lines ...string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "known_hosts")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func where() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 22} }

// TestAChangedKeySaysWhatTheRecordWas: a server whose key differs from the one
// known_hosts has is a question, not an error, and the question carries the
// record so the card can show what is being replaced.
func TestAChangedKeySaysWhatTheRecordWas(t *testing.T) {
	was, now := newHostKey(t), newHostKey(t)
	homeWithKnownHosts(t, knownhosts.Line([]string{"archlinux-hp"}, was))
	cb, err := hostKeyCallback(config{})
	if err != nil {
		t.Fatal(err)
	}
	err = cb("archlinux-hp:22", where(), now)
	var changed *changedHostKey
	if !errors.As(err, &changed) {
		t.Fatalf("a key that differs came back as %v, wanted a question", err)
	}
	if got, want := changed.Old(), []string{was.Type() + " " + ssh.FingerprintSHA256(was)}; len(got) != 1 || got[0] != want[0] {
		t.Fatalf("the card says the record was %q, wanted %q", got, want)
	}
	if got, want := changed.Fingerprint(), ssh.FingerprintSHA256(now); got != want {
		t.Fatalf("the card says the server gave %q, wanted %q", got, want)
	}
}

// TestReplacingTheKeyLeavesOnlyTheNewOne: replacing the record drops every line
// for that host, keeps the rest of the file, and records the key that came
// instead — so the next handshake finds what the server gives.
func TestReplacingTheKeyLeavesOnlyTheNewOne(t *testing.T) {
	was, now := newHostKey(t), newHostKey(t)
	path := homeWithKnownHosts(t,
		"# written by hand",
		knownhosts.Line([]string{"archlinux-hp"}, was),
		knownhosts.Line([]string{"other.example"}, was),
	)
	changed := &changedHostKey{Host: "archlinux-hp", Key: now, Was: []ssh.PublicKey{was}}
	if err := changed.Replace(); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(lines) != 3 {
		t.Fatalf("known_hosts is %q, wanted the comment, the other host and the new key", lines)
	}
	if lines[0] != "# written by hand" || lines[1] != knownhosts.Line([]string{"other.example"}, was) {
		t.Fatalf("replacing the key dropped lines it should keep: %q", lines)
	}
	if lines[2] != knownhosts.Line([]string{"archlinux-hp"}, now) {
		t.Fatalf("the new key was not recorded: %q", lines[2])
	}
	old, err := os.ReadFile(path + ".old")
	if err != nil {
		t.Fatalf("no backup of the file as it was: %v", err)
	}
	if !strings.Contains(string(old), knownhosts.Line([]string{"archlinux-hp"}, was)) {
		t.Fatal("the backup does not hold the line that was replaced")
	}
}

// TestAHashedRecordIsForgottenToo: ssh writes hosts as a hash when
// HashKnownHosts is on, and a line like that cannot be found by its name, so
// forgetting has to hash the name the same way ssh did.
func TestAHashedRecordIsForgottenToo(t *testing.T) {
	was, now := newHostKey(t), newHostKey(t)
	salt := []byte("0123456789abcdefghij")
	sum := hmac.New(sha1.New, salt)
	sum.Write([]byte("archlinux-hp"))
	hashed := "|1|" + base64.StdEncoding.EncodeToString(salt) + "|" + base64.StdEncoding.EncodeToString(sum.Sum(nil))
	line := hashed + " " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(was)))
	path := homeWithKnownHosts(t, line)
	changed := &changedHostKey{Host: "archlinux-hp", Key: now, Was: []ssh.PublicKey{was}}
	if err := changed.Replace(); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), hashed) {
		t.Fatalf("the hashed record is still there: %q", body)
	}
	if !strings.Contains(string(body), strings.TrimSpace(string(ssh.MarshalAuthorizedKey(now)))) {
		t.Fatalf("the new key was not recorded: %q", body)
	}
}

// TestAKeyThatMatchesIsLetThrough: the ordinary case still says yes.
func TestAKeyThatMatchesIsLetThrough(t *testing.T) {
	key := newHostKey(t)
	homeWithKnownHosts(t, knownhosts.Line([]string{"archlinux-hp"}, key))
	cb, err := hostKeyCallback(config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := cb("archlinux-hp:22", where(), key); err != nil {
		t.Fatalf("a key known_hosts has was refused: %v", err)
	}
}

// unparsableKeyBlob is a key blob naming an algorithm this library does not
// have, base64 as known_hosts writes it: the length and the name, and a body
// that is never read. OpenSSH 10 writes such a line for the post-quantum
// algorithms, which x/crypto has not got.
func unparsableKeyBlob() string {
	name := "ssh-mldsa44-ed25519"
	blob := []byte{0, 0, 0, byte(len(name))}
	blob = append(blob, name...)
	blob = append(blob, 0, 0, 0, 32)
	blob = append(blob, make([]byte, 32)...)
	return base64.StdEncoding.EncodeToString(blob)
}

// TestALineThisLibraryCannotReadDoesNotHideTheOthers: ssh keeps a line per
// algorithm, so a line naming one this library has not got — written by a
// newer ssh — must only cost its own host, not the file and every host in it.
func TestALineThisLibraryCannotReadDoesNotHideTheOthers(t *testing.T) {
	key := newHostKey(t)
	homeWithKnownHosts(t,
		"[frp.example]:27839 ssh-mldsa44-ed25519 "+unparsableKeyBlob(),
		knownhosts.Line([]string{"archlinux-hp"}, key),
	)
	cb, err := hostKeyCallback(config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := cb("archlinux-hp:22", where(), key); err != nil {
		t.Fatalf("a readable line was lost to an unreadable one: %v", err)
	}
}

// TestAFileWithNothingToReadStillSaysWhy: filtering is for a file that is
// mostly readable. One with nothing left would turn every host into a
// question, which hides the fault instead of reporting it.
func TestAFileWithNothingToReadStillSaysWhy(t *testing.T) {
	homeWithKnownHosts(t, "[frp.example]:27839 ssh-mldsa44-ed25519 "+unparsableKeyBlob())
	cb, err := hostKeyCallback(config{})
	if err != nil {
		t.Fatal(err)
	}
	err = cb("archlinux-hp:22", where(), newHostKey(t))
	var unknown *unknownHostKey
	if errors.As(err, &unknown) {
		t.Fatalf("a file that could not be read became a question about %s", err)
	}
	if err == nil || !strings.Contains(err.Error(), "known_hosts") {
		t.Fatalf("an unreadable known_hosts came back as %v", err)
	}
}
