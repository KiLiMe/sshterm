//go:build !windows

package ui

// accountNote says what seals a saved password when the vault is off: a key
// file of this copy, because there is no DPAPI here (ADR-65).
func accountNote() string {
	return T("Saved passwords are encrypted with a key file of this copy, secret.key; the master password seals them better.")
}
