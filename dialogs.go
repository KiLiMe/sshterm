package main

import (
	"github.com/egoist/mygo/ui"
	"golang.org/x/crypto/ssh"
)

// askDialog asks the one thing that stopped the connection: whether to
// trust a host key, or the password the server wants.
func (a *app) askDialog(c *ui.Context) {
	t := c.Theme()
	open := a.ask != nil
	ui.Modal(c, &open, func() {
		ui.Column(c).Gap(10).Padding(20).Width(440).Children(func() {
			if k := a.ask.key; k != nil {
				ui.Text(c, T("Unknown host key")).FontSize(16).Bold()
				ui.Text(c, a.ask.addr+" "+T("is not in known_hosts.")).FontSize(12).TextColor(t.TextMuted)
				ui.Text(c, k.Key.Type()+" "+ssh.FingerprintSHA256(k.Key)).FontSize(12)
				ui.Text(c, T("Trust it and connect? Compare it with the server if you can.")).FontSize(12).TextColor(t.TextMuted)
				if a.ask.err != "" {
					ui.Text(c, a.ask.err).FontSize(12).TextColor(t.Danger)
				}
				ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
					ui.Button(c, T("Cancel")).OnClick(func() { a.do(func() { a.ask = nil }) })
					ui.PrimaryButton(c, T("Trust and connect")).OnClick(func() { a.do(a.trustKey) })
				})
				return
			}
			ui.Text(c, T("Password")).FontSize(16).Bold()
			ui.Text(c, a.ask.addr).FontSize(12).TextColor(t.TextMuted)
			ui.Form(c, func() {
				ui.Field(c, T("Password"), func() {
					ui.TextInput(c.Key("ask-password"), &a.ask.value).Password().OnSubmit(func() {
						a.do(a.submitPassword)
					})
				}).Error(a.ask.err)
				ui.Checkbox(c, &a.remember, T("Remember passwords"))
			})
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				ui.Button(c, T("Cancel")).OnClick(func() { a.do(func() { a.ask = nil }) })
				ui.PrimaryButton(c, T("Connect")).OnClick(func() { a.do(a.submitPassword) })
			})
		})
	})
	if !open {
		// Escape or a click outside the dialog: the question goes away.
		a.ask = nil
	}
}

// trustKey records the host key and dials again.
func (a *app) trustKey() {
	k := a.ask
	if k == nil || k.key == nil {
		return
	}
	if err := k.key.trust(); err != nil {
		k.err = T("Could not write known_hosts: ") + err.Error()
		return
	}
	a.ask = nil
	a.connect(k.host, k.password)
}

// submitPassword dials again with the password the prompt holds.
func (a *app) submitPassword() {
	k := a.ask
	if k == nil {
		return
	}
	if k.value == "" {
		k.err = T("The password is empty.")
		return
	}
	// The checkbox of the prompt is the setting itself, so a password the
	// user asks to keep is kept from now on.
	a.settings.SavePasswords = a.remember
	a.saveSettingsNow()
	if a.remember {
		if secret, err := protect(k.value); err == nil {
			a.keepSecret(k.host.id(), secret)
		}
	}
	a.ask = nil
	a.connect(k.host, k.value)
}

// manageDialog lists the saved hosts, to edit or forget them.
func (a *app) manageDialog(c *ui.Context) {
	t := c.Theme()
	open := a.managing
	ui.Modal(c, &open, func() {
		ui.Column(c).Gap(10).Padding(20).Width(480).Children(func() {
			ui.Text(c, T("Saved hosts")).FontSize(16).Bold()
			if len(a.hosts) == 0 {
				ui.Text(c, T("None yet.")).FontSize(12).TextColor(t.TextMuted)
			} else {
				ui.Scroll(c).MaxHeight(320).Children(func() {
					ui.Column(c).Gap(6).Children(func() {
						for i, h := range a.hosts {
							i, h := i, h
							ui.Row(c).Key(h.id()).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Column(c).Grow(1).Children(func() {
									ui.Text(c, h.label())
									ui.Text(c, h.id()).FontSize(11).TextColor(t.TextMuted)
								})
								ui.Button(c, T("Edit")).OnClick(func() { a.do(func() { a.editHost(i) }) })
								ui.Button(c, T("Delete")).OnClick(func() { a.do(func() { a.deleteHost(i) }) })
							})
						}
					})
				})
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				ui.PrimaryButton(c, T("New")).OnClick(func() {
					a.do(func() {
						a.managing = false
						a.openForm()
					})
				})
				ui.Button(c, T("Close")).OnClick(func() { a.do(func() { a.managing = false }) })
			})
		})
	})
	if !open {
		a.managing = false
	}
}

// dialog edits one host: the fields of a Form, with the complaint of the
// field that has it under that field.
func (a *app) dialog(c *ui.Context) {
	open := a.adding
	title := T("New connection")
	if a.edit >= 0 {
		title = T("Edit connection")
	}
	passwordHelp := "Only when no key works. Never saved."
	if a.settings.SavePasswords {
		passwordHelp = "Only when no key works. Saved encrypted."
	}
	ui.Modal(c, &open, func() {
		ui.Column(c).Gap(10).Padding(20).Width(440).Children(func() {
			ui.Text(c, title).FontSize(16).Bold()
			ui.Form(c, func() {
				ui.Field(c, T("Name"), func() {
					ui.TextInput(c.Key("form-name"), &a.form.name).Placeholder(T("Optional"))
				})
				ui.Field(c, T("Group"), func() {
					ui.TextInput(c.Key("form-group"), &a.form.group).Placeholder(T("Optional"))
				})
				ui.Field(c, T("Host"), func() {
					ui.TextInput(c.Key("form-host"), &a.form.host).Placeholder("example.com")
				}).Error(a.fieldErr("host"))
				ui.Field(c, T("Port"), func() {
					ui.TextInput(c.Key("form-port"), &a.form.port).Placeholder("22").Width(80)
				}).Error(a.fieldErr("port"))
				ui.Field(c, T("User"), func() {
					ui.TextInput(c.Key("form-user"), &a.form.user).Placeholder(T("me"))
				})
				ui.Field(c, T("Key"), func() {
					ui.TextInput(c.Key("form-key"), &a.form.key).Placeholder("~/.ssh/id_ed25519")
				}).Description(T("Empty tries ~/.ssh/id_ed25519, then id_rsa, id_ecdsa"))
				ui.Field(c, T("Password"), func() {
					ui.TextInput(c.Key("form-password"), &a.form.password).Password()
				}).Description(T(passwordHelp))
			})
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				ui.Button(c, T("Cancel")).OnClick(func() { a.do(a.closeForm) })
				ui.PrimaryButton(c, T("Connect")).OnClick(func() { a.do(a.submit) })
			})
		})
	})
	if !open {
		a.closeForm()
	}
}

// settingsDialog holds the two things the app remembers about itself.
func (a *app) settingsDialog(c *ui.Context) {
	open := a.settingsOpen
	ui.Modal(c, &open, func() {
		ui.Column(c).Gap(12).Padding(20).Width(460).Children(func() {
			ui.Text(c, T("Settings")).FontSize(16).Bold()
			ui.Form(c, func() {
				ui.Field(c, T("Language"), func() {
					if ui.Select(c, &a.langLabel, []string{"English", "中文"}).Changed() {
						a.do(func() { a.setLang(a.langOf(a.langLabel)) })
					}
				})
				ui.Field(c, T("Passwords"), func() {
					ui.Checkbox(c, &a.settings.SavePasswords, T("Remember passwords"))
				}).Description(T("Saved passwords are encrypted with your Windows account, and only for it."))
			})
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				ui.PrimaryButton(c, T("Done")).OnClick(func() {
					a.do(func() {
						a.settingsOpen = false
						a.saveSettingsNow()
					})
				})
			})
		})
	})
	if !open {
		a.settingsOpen = false
		a.saveSettingsNow()
	}
}

// aboutDialog names the app, its version, and what it is built on.
func (a *app) aboutDialog(c *ui.Context) {
	open := a.about
	ui.Modal(c, &open, func() {
		ui.Column(c).Gap(10).Padding(24).Width(380).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, iconTerminal.svg).Size(28, 28).TextColor(c.Theme().Accent)
				ui.Text(c, "sshterm").FontSize(18).Bold()
			})
			ui.Text(c, T("A terminal and an SSH client, on mygo.")).FontSize(12).TextColor(c.Theme().TextMuted)
			ui.Text(c, "github.com/KiLiMe/sshterm").FontSize(12).TextColor(c.Theme().TextMuted)
			ui.Row(c).Justify(ui.End).Children(func() {
				ui.PrimaryButton(c, T("Done")).OnClick(func() { a.do(func() { a.about = false }) })
			})
		})
	})
	if !open {
		a.about = false
	}
}

// langOf is the language of a label of the language picker.
func (a *app) langOf(label string) string {
	if label == "中文" {
		return "zh"
	}
	return "en"
}

// labelOf is the picker's label for a language.
func (a *app) labelOf(l string) string {
	if l == "zh" {
		return "中文"
	}
	return "English"
}

// fieldErr is the complaint about this field, or nothing.
func (a *app) fieldErr(field string) string {
	if a.formErrOn == field {
		return a.formErr
	}
	return ""
}
