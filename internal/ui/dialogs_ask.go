package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// vaultDialog asks for the master password once a run: the saved passwords
// are sealed with it, so without it a host dials with the password typed by
// hand, or not at all. It can be dismissed, and the vault stays locked.
func (st *State) vaultDialog(c *myui.Context) {
	t := c.Theme()
	st.VaultPrompt = modalCard(c, st.VaultPrompt, func() {
		myui.Column(c).Gap(10).Padding(20).Width(420).Children(func() {
			myui.Text(c, T("Unlock the vault")).FontSize(16).Bold()
			myui.Text(c, T("Saved passwords are sealed with the master password, which is never written to the disk.")).
				FontSize(12).TextColor(t.TextMuted)
			myui.Form(c, func() {
				myui.Field(c, T("The master password"), func() {
					myui.TextInput(c.Key("vault-unlock"), &st.VaultUnlock).Password().OnSubmit(func() {
						st.Act.Do(st.submitVault)
					})
				}).Error(st.VaultUnlockErr)
			})
			cardFooter(c, "Later", func() { st.Act.Do(func() { st.VaultPrompt = false }) },
				"Unlock", func() { st.Act.Do(st.submitVault) })
		})
	})
}

// submitVault takes the password typed into the card to the vault.
func (st *State) submitVault() {
	if err := st.Act.UnlockVault(st.VaultUnlock); err != nil {
		st.VaultUnlockErr = err.Error()
		return
	}
	st.VaultUnlock, st.VaultUnlockErr, st.VaultPrompt = "", "", false
}

// passwordNote says what seals the saved passwords: the master password
// when the vault is on, and accountNote's own answer when it is not, which is
// per platform (DPAPI here, a key file of the copy elsewhere).
func (st *State) passwordNote() string {
	if st.Vault {
		return T("Saved passwords are sealed with the master password, which is never written to the disk.")
	}
	return accountNote()
}

// langOf is the language of a label of the language picker.
