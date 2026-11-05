package ui

import (
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// askDialog asks the one thing that stopped the connection: whether to
// trust a host key, or the password the server wants.
func (st *State) askDialog(c *myui.Context) {
	t := c.Theme()
	open := st.Ask != nil
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(20).Width(440).Children(func() {
			if k := st.Ask.Key; k != nil {
				myui.Text(c, T("Unknown host key")).FontSize(16).Bold()
				myui.Text(c, st.Ask.Addr+" "+T("is not in known_hosts.")).FontSize(12).TextColor(t.TextMuted)
				myui.Text(c, k.Type()+" "+k.Fingerprint()).FontSize(12)
				myui.Text(c, T("Trust it and connect? Compare it with the server if you can.")).FontSize(12).TextColor(t.TextMuted)
				if st.Ask.Err != "" {
					myui.Text(c, st.Ask.Err).FontSize(12).TextColor(t.Danger)
				}
				myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
					myui.Button(c, T("Cancel")).OnClick(func() { st.Act.Do(func() { st.Ask = nil }) })
					myui.PrimaryButton(c, T("Trust and connect")).OnClick(func() { st.Act.Do(st.trustKey) })
				})
				return
			}
			myui.Text(c, T("Password")).FontSize(16).Bold()
			myui.Text(c, st.Ask.Addr).FontSize(12).TextColor(t.TextMuted)
			myui.Form(c, func() {
				myui.Field(c, T("Password"), func() {
					myui.TextInput(c.Key("ask-password"), &st.Ask.Value).Password().OnSubmit(func() {
						st.Act.Do(st.submitPassword)
					})
				}).Error(st.Ask.Err)
				myui.Checkbox(c, &st.Remember, T("Remember passwords"))
			})
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.Button(c, T("Cancel")).OnClick(func() { st.Act.Do(func() { st.Ask = nil }) })
				myui.PrimaryButton(c, T("Connect")).OnClick(func() { st.Act.Do(st.submitPassword) })
			})
		})
	})
	if !open {
		// Escape or a click outside the dialog: the question goes away.
		st.Ask = nil
	}
}

// trustKey records the host key and dials again.
func (st *State) trustKey() {
	k := st.Ask
	if k == nil || k.Key == nil {
		return
	}
	if err := k.Key.Trust(); err != nil {
		k.Err = T("Could not write known_hosts: ") + err.Error()
		return
	}
	st.Ask = nil
	st.Act.Connect(k.Host, k.Password)
}

// submitPassword dials again with the password the prompt holds.
func (st *State) submitPassword() {
	k := st.Ask
	if k == nil {
		return
	}
	if k.Value == "" {
		k.Err = T("The password is empty.")
		return
	}
	// The checkbox of the prompt is the setting itself, so a password the
	// user asks to keep is kept from now on.
	st.Settings.SavePasswords = st.Remember
	st.Act.SaveSettings()
	if st.Remember {
		if secret, err := store.Protect(k.Value); err == nil {
			st.Act.KeepSecret(k.Host.ID(), secret)
		}
	}
	st.Ask = nil
	st.Act.Connect(k.Host, k.Value)
}

// manageDialog lists the saved hosts, to edit or forget them.
func (st *State) manageDialog(c *myui.Context) {
	t := c.Theme()
	open := st.Managing
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(20).Width(480).Children(func() {
			myui.Text(c, T("Saved hosts")).FontSize(16).Bold()
			if len(st.Hosts) == 0 {
				myui.Text(c, T("None yet.")).FontSize(12).TextColor(t.TextMuted)
			} else {
				myui.Scroll(c).MaxHeight(320).Children(func() {
					myui.Column(c).Gap(6).Children(func() {
						for i, h := range st.Hosts {
							i, h := i, h
							myui.Row(c).Key(h.ID()).Gap(8).AlignItems(myui.Center).Children(func() {
								myui.Column(c).Grow(1).Children(func() {
									myui.Text(c, h.Label())
									myui.Text(c, h.ID()).FontSize(11).TextColor(t.TextMuted)
								})
								myui.Button(c, T("Edit")).OnClick(func() { st.Act.Do(func() { st.Act.EditHost(i) }) })
								myui.Button(c, T("Delete")).OnClick(func() { st.Act.Do(func() { st.Act.DeleteHost(i) }) })
							})
						}
					})
				})
			}
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.PrimaryButton(c, T("New")).OnClick(func() {
					st.Act.Do(func() {
						st.Managing = false
						st.Act.OpenForm()
					})
				})
				myui.Button(c, T("Close")).OnClick(func() { st.Act.Do(func() { st.Managing = false }) })
			})
		})
	})
	if !open {
		st.Managing = false
	}
}

// dialog edits one host: the fields of a Form, with the complaint of the
// field that has it under that field.
func (st *State) dialog(c *myui.Context) {
	open := st.Adding
	title := T("New connection")
	if st.Edit >= 0 {
		title = T("Edit connection")
	}
	passwordHelp := "Only when no key works. Never saved."
	if st.Settings.SavePasswords {
		passwordHelp = "Only when no key works. Saved encrypted."
	}
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(20).Width(440).Children(func() {
			myui.Text(c, title).FontSize(16).Bold()
			myui.Form(c, func() {
				myui.Field(c, T("Name"), func() {
					myui.TextInput(c.Key("form-name"), &st.Form.Name).Placeholder(T("Optional"))
				})
				myui.Field(c, T("Group"), func() {
					myui.TextInput(c.Key("form-group"), &st.Form.Group).Placeholder(T("Optional"))
				})
				myui.Field(c, T("Host"), func() {
					myui.TextInput(c.Key("form-host"), &st.Form.Host).Placeholder("example.com")
				}).Error(st.fieldErr("host"))
				myui.Field(c, T("Port"), func() {
					myui.TextInput(c.Key("form-port"), &st.Form.Port).Placeholder("22").Width(80)
				}).Error(st.fieldErr("port"))
				myui.Field(c, T("User"), func() {
					myui.TextInput(c.Key("form-user"), &st.Form.User).Placeholder(T("me"))
				})
				myui.Field(c, T("Key"), func() {
					myui.TextInput(c.Key("form-key"), &st.Form.Key).Placeholder("~/.ssh/id_ed25519")
				}).Description(T("Empty tries ~/.ssh/id_ed25519, then id_rsa, id_ecdsa"))
				myui.Field(c, T("Password"), func() {
					myui.TextInput(c.Key("form-password"), &st.Form.Password).Password()
				}).Description(T(passwordHelp))
			})
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.Button(c, T("Cancel")).OnClick(func() { st.Act.Do(st.Act.CloseForm) })
				myui.PrimaryButton(c, T("Connect")).OnClick(func() { st.Act.Do(st.Act.Submit) })
			})
		})
	})
	if !open {
		st.Act.CloseForm()
	}
}

// settingsDialog holds the two things the app remembers about itself.
func (st *State) settingsDialog(c *myui.Context) {
	open := st.SettingsOpen
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(12).Padding(20).Width(460).Children(func() {
			myui.Text(c, T("Settings")).FontSize(16).Bold()
			myui.Form(c, func() {
				myui.Field(c, T("Language"), func() {
					if myui.Select(c, &st.LangLabel, []string{"English", "中文"}).Changed() {
						st.Act.Do(func() { st.Act.SetLang(st.LangOf(st.LangLabel)) })
					}
				})
				myui.Field(c, T("Passwords"), func() {
					myui.Checkbox(c, &st.Settings.SavePasswords, T("Remember passwords"))
				}).Description(T("Saved passwords are encrypted with your Windows account, and only for it."))
			})
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.PrimaryButton(c, T("Done")).OnClick(func() {
					st.Act.Do(func() {
						st.SettingsOpen = false
						st.Act.SaveSettings()
					})
				})
			})
		})
	})
	if !open {
		st.SettingsOpen = false
		st.Act.SaveSettings()
	}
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
func (st *State) LangOf(label string) string {
	if label == "中文" {
		return "zh"
	}
	return "en"
}

// labelOf is the picker's label for a language.
func (st *State) LabelOf(l string) string {
	if l == "zh" {
		return "中文"
	}
	return "English"
}

// fieldErr is the complaint about this field, or nothing.
func (st *State) fieldErr(field string) string {
	if st.FormErrOn == field {
		return st.FormErr
	}
	return ""
}
