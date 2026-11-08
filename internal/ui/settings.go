// settings.go is the settings, as a page of the window: the sections down
// the left, the cards on the right, and the three buttons that keep the
// changes or drop them.
package ui

import (
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// settingsSections are the sections of the settings page, in the order the
// list on its left shows them.
var settingsSections = []string{"General", "Panel", "Security", "About"}

// SettingsSectionOf is the section a name means, for the tools and the
// tests: a name it does not know is the first one, as the page opens.
func SettingsSectionOf(name string) int {
	for i, s := range settingsSections {
		if strings.EqualFold(s, name) {
			return i
		}
	}
	return 0
}

// settingsIcons is the picture beside each section of that list.
var settingsIcons = []*icon{iconSettings, iconSplitSide, iconLock, iconBooklet}

// settingsPage is the settings as a page of the window rather than a card in
// the middle of one: the sections down the left, the one picked as cards on
// the right, and the three buttons that keep them or drop them under that.
func (st *State) settingsPage(c *myui.Context) {
	if st.SettingsSection < 0 || st.SettingsSection >= len(settingsSections) {
		st.SettingsSection = 0
	}
	myui.Row(c).Fill().FillHeight().AlignItems(myui.Stretch).Children(func() {
		st.settingsNav(c)
		myui.Column(c).Fill().FillHeight().Children(func() {
			st.settingsHead(c)
			st.settingsBody(c)
			st.settingsFoot(c)
		})
	})
}

// settingsNav is the column of sections on the left.
func (st *State) settingsNav(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Width(210).Shrink(0).FillHeight().Gap(2).Padding(10).
		Background(t.Surface).BorderWidth(0, 0, 0, 1).Children(func() {
		myui.Text(c, T("Settings")).FontSize(15).Bold().Padding(8, 8)
		for i, name := range settingsSections {
			i, name := i, name
			row := listRow(c, "settings:"+strconv.Itoa(i), 36, i == st.SettingsSection, func() {
				myui.Icon(c, settingsIcons[i].svg).Size(16, 16).TextColor(t.TextMuted)
				myui.Text(c, T(name)).FontSize(13)
			})
			if row.Clicked() {
				st.SettingsSection = i
			}
		}
	})
}

// settingsHead is the section's name on the right, and the way out.
func (st *State) settingsHead(c *myui.Context) {
	myui.Row(c).FillWidth().Shrink(0).Gap(10).Padding(14, 24).AlignItems(myui.Center).
		Children(func() {
			myui.Text(c, T(settingsSections[st.SettingsSection])).FontSize(20).Bold()
			myui.Spacer(c)
			myui.Button(c, T("Close")).OnClick(func() { st.CloseSettings(true) })
		})
}

// settingsBody is the cards of the section on show.
func (st *State) settingsBody(c *myui.Context) {
	myui.Scroll(c).Grow(1).FillHeight().Children(func() {
		myui.Column(c).FillWidth().Gap(12).Padding(0, 24).Children(func() {
			switch st.SettingsSection {
			case 0:
				st.settingsGeneral(c)
			case 1:
				st.settingsPanelSection(c)
			case 2:
				st.settingsSecurity(c)
			default:
				st.settingsAbout(c)
			}
			myui.Spacer(c).Height(12)
		})
	})
}

// settingsFoot is cancel, apply and OK, at the bottom of the page.
func (st *State) settingsFoot(c *myui.Context) {
	myui.Row(c).FillWidth().Shrink(0).Gap(8).Padding(14, 24).Justify(myui.End).
		Children(func() {
			myui.Button(c, T("Cancel")).OnClick(func() { st.CloseSettings(false) })
			myui.Button(c, T("Apply")).OnClick(func() {
				st.Act.SaveSettings()
				st.SettingsBefore = st.Settings
			})
			myui.PrimaryButton(c, T("OK")).OnClick(func() { st.CloseSettings(true) })
		})
}

// CloseSettings leaves the page, keeping what was changed or putting the copy
// of the settings back. The page writes into the settings as it is used, so
// dropping is a restore, not a save.
func (st *State) CloseSettings(keep bool) {
	st.SettingsOpen = false
	if keep {
		st.Act.SaveSettings()
		return
	}
	was := st.SettingsBefore
	st.Settings = was
	st.Vault = was.Vault
	st.VaultPassword = ""
	st.Reconnect = was.ReconnectOn()
	if st.LangOf(st.LangLabel) != was.Lang {
		st.LangLabel = st.LabelOf(was.Lang)
		st.Act.SetLang(was.Lang)
	}
	st.Act.Invalidate()
}

// settingsTab is the settings' tab in the strip the sessions are in: the
// settings are a tab of the window, closed by its own ✕, and clicking a
// session's tab puts that one in front again (view.go's tab does that).
func (st *State) settingsTab(c *myui.Context) {
	t := c.Theme()
	tab := myui.Row(c).Key("settings-tab").Height(34).Shrink(0).Padding(0, 12).Gap(6).
		AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(T("Settings")).
		Background(t.Background).BorderWidth(2, 0, 0, 0).BorderColor(t.Accent)
	tab.Children(func() {
		myui.Icon(c, iconGearOn.svg).Size(12, 12).TextColor(t.TextMuted)
		myui.Text(c, T("Settings")).FontSize(12).SingleLine().TextColor(t.Text)
		x := myui.Box(c).Size(16, 16).Shrink(0).Radius(4).Cursor(myui.CursorPointer).
			AlignItems(myui.Center).Justify(myui.Center).Label(T("Close")).Tooltip(T("Close"))
		if x.Hovered() {
			x.Background(t.SurfacePressed)
		}
		x.Children(func() {
			myui.Icon(c, iconClose.svg).Size(10, 10).TextColor(t.TextMuted)
		})
		if x.Clicked() {
			st.CloseSettings(true)
		}
	})
}

// settingsCard is one boxed group of settings, the title above its fields.
func (st *State) settingsCard(c *myui.Context, title string, body func()) {
	t := c.Theme()
	myui.Column(c).FillWidth().Shrink(0).Gap(10).Padding(18).Radius(10).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		if title != "" {
			myui.Column(c).FillWidth().Gap(10).Shrink(0).Children(func() {
				myui.Text(c, T(title)).FontSize(13).Bold()
				myui.Divider(c)
			})
		}
		body()
	})
}

// settingsNote is the line under a card that says what it is for.
func (st *State) settingsNote(c *myui.Context, text string) {
	myui.Text(c, T(text)).FontSize(12).TextColor(c.Theme().TextMuted)
}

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
		if d.key == st.PanelDock || (d.key == "right" && st.PanelDock == "") {
			now = i
		}
	}
	st.settingsCard(c, "Place", func() {
		pick := labels[now]
		if myui.Select(c, &pick, labels).Changed() {
			for i, l := range labels {
				if l == pick {
					st.PanelDock = panelDocks[i].key
					st.Act.Do(st.rememberChrome)
				}
			}
		}
		st.settingsNote(c, "Which side the panel takes: the whole height of one, or half of one.")
	})
	st.settingsCard(c, "Views", func() {
		st.settingsNote(c, "The panel keeps its place and the view it was left on; the tabs of every view are on the rail.")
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

func (st *State) settingsAbout(c *myui.Context) {
	st.settingsCard(c, "", func() {
		myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
			myui.Icon(c, iconTerminal.svg).Size(28, 28).TextColor(c.Theme().Accent)
			myui.Text(c, "sshterm").FontSize(18).Bold()
		})
		st.settingsNote(c, "A terminal and an SSH client, on mygo.")
		myui.Text(c, "github.com/KiLiMe/sshterm").FontSize(12).TextColor(c.Theme().TextMuted)
	})
}
