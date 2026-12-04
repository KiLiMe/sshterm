//go:build windows

package ui

// accountNote says what seals a saved password when the vault is off: this
// account, through DPAPI (internal/store/secret_windows.go).
func accountNote() string {
	return T("Saved passwords are encrypted with your Windows account, and only for it.")
}
