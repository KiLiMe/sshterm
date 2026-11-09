package app

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"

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
		cb, err := knownhosts.New(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return &unknownHostKey{Host: hostname, Key: key}
			}
			return fmt.Errorf("known_hosts: %w", err)
		}
		err = cb(hostname, remote, key)
		// Want is empty when the host is simply not there yet, which is a
		// question; a key that differs from a recorded one is not.
		var missing *knownhosts.KeyError
		if errors.As(err, &missing) && len(missing.Want) == 0 {
			return &unknownHostKey{Host: hostname, Key: key}
		}
		return err
	}, nil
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
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	line := knownhosts.Line([]string{knownhosts.Normalize(e.Host)}, e.Key) + "\n"
	f, err := os.OpenFile(filepath.Join(dir, "known_hosts"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write([]byte(line))
	return err
}

func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return os.Getenv("USERNAME")
}
