package ui

// settingspages.go: the six sections of the settings, each drawn inside the page.
// General, Terminal, Logging, Panel, Security and Advanced build the cards
// settings.go lays out; the actions their buttons run go through State.Act, so a
// section only says what is on the page.
// Called by settingsPage when the section in front is the one it draws. A new
// setting is a change to its section, and settings.go stays as it is.

import (
	"fmt"
	"strings"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

func (st *State) settingsGeneral(c *myui.Context) {
	st.settingsCard(c, "Startup", func() {
		myui.RadioGroup(c, func() {
			myui.Radio(c, &st.Settings.Startup, store.StartupNone, T("No session"))
			myui.Radio(c, &st.Settings.Startup, store.StartupLast, T("Last session"))
			myui.Radio(c, &st.Settings.Startup, store.StartupShell, T("Default terminal"))
		})
		st.settingsNote(c, "What the window opens with: nothing, the tabs it had when it last closed, or a local shell.")
	})
	st.settingsCard(c, "Language", func() {
		label := myui.Select(c, &st.LangLabel, []string{"English", "中文"})
		if label.Changed() {
			st.Act.Do(func() { st.Act.SetLang(st.LangOf(st.LangLabel)) })
		}
	})
	st.settingsCard(c, "Theme", func() {
		st.settingsPalette(c)
	})
	st.settingsCard(c, "Reconnect", func() {
		myui.Checkbox(c, &st.Reconnect, T("Reconnect automatically"))
		st.settingsNote(c, "A session whose connection drops dials again, three times, before it stays dead.")
	})
	st.settingsCard(c, "Terminal", func() { st.settingsTerminal(c) })
	st.settingsCard(c, "Logging", func() { st.settingsLogging(c) })
}

// settingsTerminal is the font, its size and line height, and the colours of
// the terminal: the open ones change at once.
func (st *State) settingsTerminal(c *myui.Context) {
	// One row a field, as the other cards do: a label of the same width
	// and the control after it.
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Font")).Width(90)
		myui.TextInput(c.Key("settings-font"), &st.Settings.Font).
			Placeholder(T("monospace")).Width(280)
	})
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Size")).Width(90)
		myui.NumberInput(c, &st.Settings.FontSize, 9, 28, 1).Width(90)
	})
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Line height")).Width(90)
		myui.NumberInput(c, &st.Settings.LineHeight, 0.8, 2, 0.05).Width(90)
	})
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Terminal theme")).Width(90)
		st.settingsTermPalette(c)
	})
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Copy on select")).Width(90)
		myui.Checkbox(c, &st.Settings.CopyOnSelect, T("Copy what the pointer selects"))
	})
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Right click")).Width(90)
		labels := []string{T("Menu"), T("Paste"), T("Copy"), T("Copy or paste")}
		keys := []string{"menu", "paste", "copy", "copyOrPaste"}
		at := 0
		for i, k := range keys {
			if k == st.Settings.RightClick {
				at = i
			}
		}
		pick := labels[at]
		if myui.Select(c, &pick, labels).Width(180).Changed() {
			for i, l := range labels {
				if l == pick {
					st.Settings.RightClick = keys[i]
				}
			}
		}
	})
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Scrollback")).Width(90)
		mb := float64(st.Settings.Scrollback)
		if myui.NumberInput(c, &mb, 0, 100, 1).Width(90).Changed() {
			st.Settings.Scrollback = int(mb + 0.5)
		}
		myui.Text(c, T("MB of output kept above")).FontSize(12).TextColor(c.Theme().TextMuted)
	})
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Bell")).Width(90)
		labels := []string{T("Sound"), T("Off")}
		keys := []string{"sound", "none"}
		pick := labels[0]
		if st.Settings.Bell == "none" {
			pick = labels[1]
		}
		if myui.Select(c, &pick, labels).Width(160).Changed() {
			for i, l := range labels {
				if l == pick {
					st.Settings.Bell = keys[i]
				}
			}
		}
	})
	st.settingsNote(c, "The font, its size and the colors of the terminal: the open ones change at once, and the next ones start this way.")
}

// settingsLogging is the folder sessions are kept in, and whether they are.
func (st *State) settingsLogging(c *myui.Context) {
	myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
		myui.Text(c, T("Log folder")).Width(90)
		myui.TextInput(c.Key("settings-log-dir"), &st.Settings.LogDir).
			Placeholder(T("The app's logs folder")).Width(320)
	})
	myui.Checkbox(c, &st.Settings.Log, T("Keep what each session shows in a file"))
	st.settingsNote(c, "One file per session, named after it and the time it started. A local shell has no pipe to read, so it is not kept.")
}

// settingsPanelSection is where the panel sits and what it lists.
func (st *State) settingsPanelSection(c *myui.Context) {
	labels := make([]string, len(panelDocks))
	now := 0
	for i, d := range panelDocks {
		labels[i] = T(d.label)
		if d.key == st.DockOf(st.PanelView) {
			now = i
		}
	}
	st.settingsCard(c, "Place", func() {
		pick := labels[now]
		if myui.Select(c, &pick, labels).Changed() {
			for i, l := range labels {
				if l == pick {
					st.putPanel(panelDocks[i].key, st.PanelView)
					st.Act.Do(st.rememberChrome)
				}
			}
		}
		st.settingsNote(c, "Which edge the panel takes. The left and the right can both show one.")
	})
}

// settingsSecurity is what protects the saved passwords.
func (st *State) settingsSecurity(c *myui.Context) {
	st.settingsCard(c, "Passwords", func() {
		myui.Checkbox(c, &st.Settings.SavePasswords, T("Remember passwords"))
		st.settingsNote(c, st.passwordNote())
	})
	st.settingsCard(c, "Master password", func() {
		myui.Checkbox(c, &st.Vault, T("Protect passwords with a master password"))
		st.settingsNote(c, "A password of its own seals the saved ones, so that another account cannot read them; it is asked for once a run, and never saved.")
		myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
			myui.TextInput(c.Key("settings-vault"), &st.VaultPassword).Password().
				Placeholder(T("The master password")).Width(260)
			if st.Act.VaultLocked() {
				myui.Button(c, T("Unlock")).OnClick(func() {
					st.Act.Do(func() { st.Act.UnlockVault(st.VaultPassword) })
				})
			}
		})
	})
}

// settingsAdvanced is where the shells come from and where the files are, and
// how to start over: the probe, the two folders, and the button that deletes
// settings.json and starts the window again. Nothing here is saved — the page
// has no field, only actions.
func (st *State) settingsAdvanced(c *myui.Context) {
	st.settingsCard(c, "Shells", func() {
		note := "A shell this machine has is asked once, when hosts.json is written. Probing again adds the ones installed since and keeps the rows in step with the machine: the ones that moved, the ones that are gone. Names, groups, arguments and folders stay as they are, and so does the local terminal, which is not a shell the machine names."
		if st.ProbeNote != "" {
			note = st.ProbeNote
		}
		st.settingsAction(c, "Probe the shells again", note, "Probe", st.probe)
		if gone := goneShells(st.Hosts); len(gone) > 0 {
			myui.Divider(c)
			st.settingsAction(c,
				fmt.Sprintf(T("%d shells are gone from this machine"), len(gone)),
				fmt.Sprintf(T("Probing hid the rows of %s instead of deleting them: reinstall a shell and probing brings its row back. Deleting the rows is what this button does."), strings.Join(gone, ", ")),
				"Delete the rows", st.forgetGone)
		}
	})
	st.settingsCard(c, "Directories", func() {
		st.settingsFolder(c, "Settings folder", st.SettingsDir,
			"Where settings.json lives. The file itself opens in whatever editor the desktop points .json at, so the window opens the folder.",
			func() { st.Act.Do(st.Act.OpenSettingsFolder) })
		myui.Divider(c)
		st.settingsFolder(c, "Program folder", st.ProgramDir,
			"Where the program is.",
			func() { st.Act.Do(st.Act.OpenProgramFolder) })
	})
	st.settingsCard(c, "Reset", func() {
		myui.Row(c).FillWidth().Gap(12).AlignItems(myui.Center).Children(func() {
			myui.Column(c).Grow(1).Gap(2).Shrink(0).Children(func() {
				myui.Text(c, T("Delete settings.json")).FontSize(13).Bold()
				if st.ResetAsk {
					// The file goes before there is any way back, so the page
					// asks once: the same button one more time does it.
					myui.Text(c, T("Delete settings.json and start again? The hosts, the snippets and the rest stay.")).
						FontSize(12).TextColor(c.Theme().Danger)
					return
				}
				st.settingsNote(c, "Deletes the file and starts the window again: it writes the defaults, as the first run did. The hosts, the snippets and the rest stay.")
			})
			if st.ResetAsk {
				myui.Button(c, T("Cancel")).OnClick(func() { st.Act.Do(func() { st.ResetAsk = false }) })
			}
			myui.Button(c, T("Delete and restart")).TextColor(c.Theme().Danger).
				OnClick(func() {
					if st.ResetAsk {
						st.Act.Do(st.Act.ResetSettings)
						return
					}
					st.Act.Do(func() { st.ResetAsk = true })
				})
		})
	})
}
