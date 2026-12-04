package app

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// authMethods prefers a key over a password, since the password may be a
// fallback the user would rather not type on every start.
func authMethods(cfg config) ([]ssh.AuthMethod, error) {
	var auths []ssh.AuthMethod
	keyPath, err := keyFile(cfg.Key)
	if err != nil {
		return nil, err
	}
	if keyPath != "" {
		key, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, fmt.Errorf("read key %s: %w", keyPath, err)
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("parse key %s (passphrases are not asked for yet): %w", keyPath, err)
		}
		auths = append(auths, ssh.PublicKeys(signer))
	}
	if cfg.Password != "" {
		auths = append(auths, ssh.Password(cfg.Password))
	}
	if len(auths) == 0 {
		return nil, fmt.Errorf("no credentials: give a key or a password")
	}
	return auths, nil
}

// keyFile returns the key to use, or "" when there is none to try.
func keyFile(flagPath string) (string, error) {
	if flagPath != "" {
		return expandHome(flagPath)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", nil
	}
	for _, name := range []string{"id_ed25519", "id_rsa", "id_ecdsa"} {
		path := filepath.Join(home, ".ssh", name)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	return "", nil
}

func expandHome(path string) (string, error) {
	if len(path) == 0 || path[0] != '~' {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, path[1:]), nil
}

func hostKeyCallback(cfg config) (ssh.HostKeyCallback, error) {
	if cfg.InsecureHostKey {
		return ssh.InsecureIgnoreHostKey(), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".ssh", "known_hosts")
	// The file is read per handshake, since trusting a key adds a line to
	// it while the app runs.
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		cb, err := readKnownHosts(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return &unknownHostKey{Host: hostname, Key: key}
			}
			return fmt.Errorf("known_hosts: %w", err)
		}
		err = cb(hostname, remote, key)
		var missing *knownhosts.KeyError
		if errors.As(err, &missing) {
			// Want is empty when the host is simply not there yet, which is a
			// question; a key that differs from a recorded one is a different
			// question, with a record to replace.
			if len(missing.Want) == 0 {
				return &unknownHostKey{Host: hostname, Key: key}
			}
			was := make([]ssh.PublicKey, len(missing.Want))
			for i, known := range missing.Want {
				was[i] = known.Key
			}
			return &changedHostKey{Host: hostname, Key: key, Was: was}
		}
		return err
	}, nil
}

// readKnownHosts is knownhosts.New over a file other clients have written
// keys into: ssh keeps a line per algorithm, and one naming an algorithm this
// library does not have (a post-quantum name, say) must not take the whole
// file — and with it every host in it — out of service. Those lines are left
// out and said so in the log; the file is read whole unless one is found.
func readKnownHosts(path string) (ssh.HostKeyCallback, error) {
	cb, err := knownhosts.New(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return cb, err
	}
	body, readErr := os.ReadFile(path)
	if readErr != nil {
		return nil, err
	}
	kept, readable, dropped := readableLines(body)
	if readable == 0 {
		return nil, err // nothing left to read: the fault is the file's
	}
	if dropped == 0 {
		return nil, err // a fault this does not explain: knownhosts says it better
	}
	log.Printf("known_hosts: %d line(s) name an algorithm this library does not have; reading the rest", dropped)
	tmp, createErr := os.CreateTemp("", "sshterm-known_hosts-")
	if createErr != nil {
		return nil, err
	}
	name := tmp.Name()
	_, writeErr := tmp.Write(kept)
	closeErr := tmp.Close()
	defer os.Remove(name)
	if writeErr != nil || closeErr != nil {
		return nil, err
	}
	cb, err = knownhosts.New(name)
	if err != nil {
		return nil, err
	}
	return cb, nil
}

// readableLines keeps the known_hosts lines whose key this library can parse,
// and counts the keys it kept and the lines it could not read. A line is read
// the way knownhosts reads it: an optional marker, the names, the algorithm,
// and the key as base64.
func readableLines(body []byte) (kept []byte, readable, dropped int) {
	var out []byte
	for _, line := range strings.Split(string(body), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			out = append(out, []byte(line+"\n")...)
			continue
		}
		fields := strings.Fields(trimmed)
		at := 2 // names, algorithm, key
		if strings.HasPrefix(fields[0], "@") {
			at = 3 // the marker comes first
		}
		if len(fields) <= at {
			dropped++
			continue
		}
		blob, err := base64.StdEncoding.DecodeString(fields[at])
		if err != nil {
			dropped++
			continue
		}
		if _, err := ssh.ParsePublicKey(blob); err != nil {
			dropped++
			continue
		}
		readable++
		out = append(out, []byte(line+"\n")...)
	}
	return out, readable, dropped
}

// unknownHostKey is a host key known_hosts does not have yet. The window
// shows its fingerprint and, if the user agrees, records it.
type unknownHostKey struct {
	Host string
	Key  ssh.PublicKey
}

func (e *unknownHostKey) Error() string {
	return "unknown host key for " + e.Host + ": " + ssh.FingerprintSHA256(e.Key)
}

// Type is the algorithm of the key, as ssh names it.
func (e *unknownHostKey) Type() string { return e.Key.Type() }

// Fingerprint is the key, as ssh shows it.
func (e *unknownHostKey) Fingerprint() string { return ssh.FingerprintSHA256(e.Key) }

// Trust records the key, so the next connection knows it.
func (e *unknownHostKey) Trust() error { return e.trust() }

// trust appends the key to ~/.ssh/known_hosts, as ssh does after a yes.
func (e *unknownHostKey) trust() error {
	path, err := knownHostsPath()
	if err != nil {
		return err
	}
	return appendKey(path, e.Host, e.Key)
}

// changedHostKey is a host key that differs from the one known_hosts has.
// The window shows both and, if the user agrees, replaces the record: ssh
// itself only says the keys differ and leaves the line to be found by hand.
type changedHostKey struct {
	Host string
	Key  ssh.PublicKey
	Was  []ssh.PublicKey
}

func (e *changedHostKey) Error() string {
	return "host key for " + e.Host + " changed: " + ssh.FingerprintSHA256(e.Key) +
		" is not the one known_hosts has"
}

// Type is the algorithm of the key, as ssh names it.
func (e *changedHostKey) Type() string { return e.Key.Type() }

// Fingerprint is the key the server gave this time, as ssh shows it.
func (e *changedHostKey) Fingerprint() string { return ssh.FingerprintSHA256(e.Key) }

// Old is what known_hosts has for the host, to compare the two on screen.
func (e *changedHostKey) Old() []string {
	out := make([]string, len(e.Was))
	for i, key := range e.Was {
		out[i] = key.Type() + " " + ssh.FingerprintSHA256(key)
	}
	return out
}

// Replace forgets what known_hosts had for the host and records this key, so
// the next handshake finds what the server gives.
func (e *changedHostKey) Replace() error {
	path, err := knownHostsPath()
	if err != nil {
		return err
	}
	if err := forgetHost(path, e.Host); err != nil {
		return err
	}
	return appendKey(path, e.Host, e.Key)
}

// knownHostsPath is the file ssh keeps its trusted keys in.
func knownHostsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh", "known_hosts"), nil
}

// appendKey records key for host, as ssh does after a yes.
func appendKey(path, host string, key ssh.PublicKey) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	line := knownhosts.Line([]string{knownhosts.Normalize(host)}, key) + "\n"
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write([]byte(line))
	return err
}

// forgetHost drops every line that speaks for host, the way ssh-keygen -R
// does, and keeps the file as it was in known_hosts.old. Lines are matched by
// name, by [host]:port, and by the hash ssh may have written instead of the
// name: a file with HashKnownHosts on would otherwise never be cleaned.
func forgetHost(path, host string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	// ssh hands the callback host:port and hashes the name known_hosts holds,
	// which is that address without the port it already implies.
	host = knownhosts.Normalize(host)
	var kept strings.Builder
	dropped := false
	for _, line := range strings.Split(strings.TrimSuffix(string(body), "\n"), "\n") {
		if speaksFor(line, host) {
			dropped = true
			continue
		}
		kept.WriteString(line)
		kept.WriteString("\n")
	}
	if !dropped {
		return nil
	}
	if err := os.WriteFile(path+".old", body, 0o600); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(kept.String()), 0o600)
}

// speaksFor says whether a known_hosts line records keys for host.
func speaksFor(line, host string) bool {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		return false
	}
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return false
	}
	names := fields[0]
	if strings.HasPrefix(names, "@") {
		// @cert-authority and @revoked name the host in the field after.
		if len(fields) < 3 {
			return false
		}
		names = fields[1]
	}
	for _, name := range strings.Split(names, ",") {
		if matchesHost(name, host) {
			return true
		}
	}
	return false
}

// matchesHost compares one name from known_hosts with the host ssh hands the
// callback: the same name, a [host]:port, or a hash of either.
func matchesHost(name, host string) bool {
	if !strings.HasPrefix(name, "|1|") {
		return knownhosts.Normalize(name) == host
	}
	parts := strings.Split(name, "|")
	if len(parts) != 4 {
		return false
	}
	salt, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	sum := hmac.New(sha1.New, salt)
	sum.Write([]byte(host))
	return base64.StdEncoding.EncodeToString(sum.Sum(nil)) == parts[3]
}

func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return os.Getenv("USERNAME")
}
