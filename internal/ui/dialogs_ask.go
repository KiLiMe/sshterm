package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// vaultDialog asks for the master password once a run: the saved passwords
// are sealed with it, so without it a host dials with the password typed by
// hand, or not at all. It can be dismissed, and the vault stays locked.
func (st *State) vaultDialog(c *myui.Context) {
	t := c.Theme()
	open := st.VaultPrompt
	myui.Modal(c, &open, func() {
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
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.Button(c, T("Later")).OnClick(func() {
					st.Act.Do(func() { st.VaultPrompt = false })
				})
				myui.PrimaryButton(c, T("Unlock")).OnClick(func() {
					st.Act.Do(st.submitVault)
				})
			})
		})
	})
	if !open {
		st.VaultPrompt = false
	}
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
// when the vault is on, this Windows account when it is not.
func (st *State) passwordNote() string {
	if st.Vault {
		return T("Saved passwords are sealed with the master password, which is never written to the disk.")
	}
	return T("Saved passwords are encrypted with your Windows account, and only for it.")
}

// aboutDialog names the app, its version, and what it is built on.
func (st *State) aboutDialog(c *myui.Context) {
	open := st.About
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(24).Width(380).Children(func() {
			myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
				myui.Icon(c, iconTerminal.svg).Size(28, 28).TextColor(c.Theme().Accent)
				myui.Text(c, "sshterm").FontSize(18).Bold()
			})
			if st.Version != "" {
				myui.Text(c, "v"+st.Version).FontSize(12).TextColor(c.Theme().TextMuted)
			}
			myui.Text(c, T("A terminal and an SSH client, on mygo.")).FontSize(12).TextColor(c.Theme().TextMuted)
			myui.Text(c, "github.com/KiLiMe/sshterm").FontSize(12).TextColor(c.Theme().TextMuted)
			myui.Row(c).Justify(myui.End).Children(func() {
				myui.PrimaryButton(c, T("Done")).OnClick(func() { st.Act.Do(func() { st.About = false }) })
			})
		})
	})
	if !open {
		st.About = false
	}
}

// langOf is the language of a label of the language picker.
