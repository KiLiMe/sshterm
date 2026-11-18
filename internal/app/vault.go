// vault.go is the master password: it seals the saved passwords instead of
// this Windows account, and it is asked for once a run.
package app

import (
	"errors"
	"log"

	"sshterm/internal/store"
)

// vaultMu guards vault, and vault is empty while the window is locked.
func (a *App) vaultPassword() string {
	a.vaultMu.Lock()
	defer a.vaultMu.Unlock()
	return a.vault
}

func (a *App) setVaultPassword(p string) {
	a.vaultMu.Lock()
	a.vault = p
	a.vaultMu.Unlock()
}

// VaultEnabled is whether passwords are sealed with a master password at all,
// and VaultLocked whether this run has not been given it yet.
func (a *App) VaultEnabled() bool { return a.Settings.Vault }

func (a *App) VaultLocked() bool { return a.Settings.Vault && a.vaultPassword() == "" }

// VaultCountSealed is how many saved passwords the master password protects.
func (a *App) VaultCountSealed() int {
	n := 0
	for _, h := range a.Hosts {
		if h.Secret != "" && isVaultSecret(h.Secret) {
			n++
		}
	}
	return n
}

// secretOf is a host's password: opened with the master password when it was
// sealed with one, with this account when it was not. A locked vault answers
// empty, which asks for the password instead of dialing with nothing.
func (a *App) secretOf(h host) string {
	if h.Secret == "" {
		return ""
	}
	if isVaultSecret(h.Secret) {
		pw := a.vaultPassword()
		if pw == "" {
			return ""
		}
		plain, err := openVault(pw, h.Secret)
		if err != nil {
			log.Printf("vault: %v", err)
			return ""
		}
		return plain
	}
	plain, err := store.Unprotect(h.Secret)
	if err != nil {
		log.Printf("vault: %v", err)
		return ""
	}
	return plain
}

// sealSecret keeps a password the way the settings say: sealed with the
// master password, or with this account.
func (a *App) sealSecret(plain string) (string, error) {
	if !a.Settings.Vault {
		return protect(plain)
	}
	pw := a.vaultPassword()
	if pw == "" {
		return "", errors.New("vault: unlock it before a password can be kept")
	}
	return sealVault(pw, plain)
}

// UnlockVault takes the master password, checked against a password it
// sealed: the given one is remembered for this run only.
func (a *App) UnlockVault(password string) error {
	if password == "" {
		return errors.New("vault: the master password is empty")
	}
	for _, h := range a.Hosts {
		if !isVaultSecret(h.Secret) {
			continue
		}
		if _, err := openVault(password, h.Secret); err != nil {
			return err
		}
		break
	}
	a.setVaultPassword(password)
	a.State.VaultPrompt = false
	a.Invalidate()
	return nil
}

// LockVault forgets the master password until it is given again.
func (a *App) LockVault() {
	a.setVaultPassword("")
	a.Invalidate()
}

// SetVault turns the master password on or off and seals every saved
// password again with the other scheme. It has to read them first, so the
// one that sealed them has to be known: a locked vault cannot be turned off.
func (a *App) SetVault(password string, on bool) error {
	if on && password == "" {
		return errors.New("vault: a master password is needed")
	}
	if !on && a.VaultLocked() && a.VaultCountSealed() > 0 {
		return errors.New("vault: unlock it before turning it off")
	}
	// Every password is read with the password that sealed it, before the
	// new one takes its place: reading them afterwards would be reading
	// them with a password that did not seal them.
	plain := make([]string, len(a.Hosts))
	for i := range a.Hosts {
		if a.Hosts[i].Secret != "" {
			plain[i] = a.secretOf(a.Hosts[i])
		}
	}
	if on {
		a.setVaultPassword(password)
	}
	for i := range a.Hosts {
		h := &a.Hosts[i]
		if h.Secret == "" {
			continue
		}
		if plain[i] == "" {
			// Nothing readable: leaving the secret as it is keeps the
			// password, which is better than losing it.
			continue
		}
		var sealed string
		var err error
		if on {
			sealed, err = sealVault(password, plain[i])
		} else {
			sealed, err = protect(plain[i])
		}
		if err != nil {
			continue
		}
		h.Secret = sealed
	}
	if !on {
		a.setVaultPassword("")
	}
	a.Settings.Vault = on
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("save hosts: %v", err)
	}
	if err := saveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	a.Invalidate()
	return nil
}

// vaultState is the vault as the control interface reports it.
func (a *App) vaultState() map[string]any {
	return map[string]any{
		"enabled": a.VaultEnabled(),
		"locked":  a.VaultLocked(),
		"sealed":  a.VaultCountSealed(),
	}
}
