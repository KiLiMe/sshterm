//go:build !windows

package store

// secret_other.go keeps a saved password where there is no DPAPI: AES-GCM under
// a random key of this data directory, with the key in a file only this account
// opens. It keeps the password out of the open in hosts.json, and out of a copy
// of that one file; anyone who can read the whole data directory can read it
// too, which is what the master password of SealVault is for (ADR-65).

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// localPrefix marks a secret this machine sealed, as opposed to one the master
// password sealed (vault1:) or a DPAPI blob of a Windows copy, neither of which
// it can read. The colon is not in the base64 alphabet, so no DPAPI blob of a
// password can be taken for one of these.
const localPrefix = "loc1:"

// keyFile is where the key of those secrets lives, beside the files it
// protects, so that a portable copy carries it along.
const keyFile = "secret.key"

// keyLen is the length of that key: 32 bytes is what AES-256 takes.
const keyLen = 32

// key is the key of this data directory: the one in the file, made on the first
// password kept, and never made by Unprotect, which would hand out a key that
// cannot read what the old one sealed.
func key(create bool) ([]byte, error) {
	path, err := dataPath(keyFile)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	switch {
	case err == nil:
		if len(b) != keyLen {
			return nil, fmt.Errorf("%s: %d bytes, want %d", path, len(b), keyLen)
		}
		return b, nil
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	case !create:
		return nil, fmt.Errorf("%s: gone, so the password it sealed cannot be read", path)
	}
	k := make([]byte, keyLen)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// O_EXCL: two windows started at once make one key, and the loser reads
	// the winner's rather than sealing a password with a key nobody keeps.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return key(create)
		}
		return nil, err
	}
	if _, err := f.Write(k); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return k, nil
}

// gcm is AES-GCM under this data directory's key.
func gcm() (cipher.AEAD, error) {
	k, err := key(false)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Protect seals a password with this data directory's key.
func Protect(plain string) (string, error) {
	if _, err := key(true); err != nil {
		return "", err
	}
	a, err := gcm()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return localPrefix + base64.StdEncoding.EncodeToString(a.Seal(nonce, nonce, []byte(plain), nil)), nil
}

// Unprotect reverses Protect. A secret of another scheme — a DPAPI blob of a
// Windows copy, or one the master password sealed — cannot be read here, and
// says so instead of coming back empty.
func Unprotect(secret string) (string, error) {
	if !strings.HasPrefix(secret, localPrefix) {
		return "", errors.New("not a password of this machine")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, localPrefix))
	if err != nil {
		return "", err
	}
	a, err := gcm()
	if err != nil {
		return "", err
	}
	if len(raw) < a.NonceSize() {
		return "", errors.New("the password is short of its nonce")
	}
	plain, err := a.Open(nil, raw[:a.NonceSize()], raw[a.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
