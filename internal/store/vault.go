package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/scrypt"
)

// vaultPrefix marks a secret the master password sealed, as opposed to one
// this machine sealed for this account.
const vaultPrefix = "vault1:"

// vaultSalt is 16 bytes of salt per secret: two hosts with the same password
// must not show the same bytes.
const vaultSalt = 16

// IsVaultSecret reports whether the secret was sealed with a master
// password, which this run has to be given before it can read it.
func IsVaultSecret(secret string) bool { return strings.HasPrefix(secret, vaultPrefix) }

// SealVault encrypts plain with a key derived from password: scrypt with the
// salt in front, then AES-GCM. The password never touches the disk.
func SealVault(password, plain string) (string, error) {
	if password == "" {
		return "", errors.New("vault: the master password is empty")
	}
	salt := make([]byte, vaultSalt)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, nonce, []byte(plain), salt)
	out := append(append(append([]byte(nil), salt...), nonce...), sealed...)
	return vaultPrefix + base64.StdEncoding.EncodeToString(out), nil
}

// OpenVault reverses SealVault, and answers with an error when the password
// is not the one that sealed it.
func OpenVault(password, secret string) (string, error) {
	if password == "" {
		return "", errors.New("vault: the master password is empty")
	}
	if !IsVaultSecret(secret) {
		return "", errors.New("vault: the secret is not sealed with a master password")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, vaultPrefix))
	if err != nil {
		return "", err
	}
	if len(raw) < vaultSalt {
		return "", errors.New("vault: the secret is too short")
	}
	salt, rest := raw[:vaultSalt], raw[vaultSalt:]
	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(rest) < gcm.NonceSize() {
		return "", errors.New("vault: the secret is too short")
	}
	nonce, body := rest[:gcm.NonceSize()], rest[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, body, salt)
	if err != nil {
		return "", errors.New("vault: the master password does not open this")
	}
	return string(plain), nil
}
