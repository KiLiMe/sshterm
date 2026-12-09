// settings.go is the settings, in a window of their own (ADR-67): the bar it is
// dragged by, the sections down the left, the cards on the right, and the three
// buttons that keep the changes or drop them.
// What each section holds is settingspages.go, and the two buttons that go out
// to this machine (the shells it has, the folder it starts in) are
// settingsmachine.go.
package ui

import (
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// settingsSections are the sections of the settings page, in the order the
// list on its left shows them.
var settingsSections = []string{"General", "Panel", "Security", "Advanced"}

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
var settingsIcons = []*icon{iconSettings, iconSplitSide, iconLock, iconCode}

// SettingsView draws the settings in a window of their own (ADR-67): the
// sections down the left, the one picked as cards on the right, and the three
// buttons that keep them or drop them under that.
func SettingsView(c *myui.Context, st *State) {
	// Escape drops what the page changed, as Cancel does: the page writes into a
	// copy, and the copy is the settings as they were (ADR-62).
	st.formWindow(c, func() { st.CloseSettings(false) }, func() {
		myui.Column(c).Grow(1).Shrink(1).FillWidth().Children(func() { st.settingsPage(c) })
	})
}

// settingsPage is what the window holds: the sections down the left, the one
// picked as cards on the right, and the three buttons under that.
func (st *State) settingsPage(c *myui.Context) {
	if st.SettingsSection < 0 || st.SettingsSection >= len(settingsSections) {
		st.SettingsSection = 0
	}
	myui.Row(c).Fill().FillHeight().AlignItems(myui.Stretch).Children(func() {
		st.settingsNav(c)
		myui.Column(c).Fill().FillHeight().Children(func() {
			st.settingsBody(c)
			st.settingsFoot(c)
		})
	})
}

// settingsNav is the column of sections on the left. It carries no heading of
// its own: the window's bar already says what the window is, and two 设置 on one
// screen say it twice.
func (st *State) settingsNav(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Width(210).Shrink(0).FillHeight().Gap(2).Padding(10).
		Background(t.Surface).BorderWidth(0, 0, 0, 1).Children(func() {
		for i, name := range settingsSections {
			i, name := i, name
			row := listRow(c, "settings:"+strconv.Itoa(i), 36, i == st.SettingsSection, func() {
				myui.Icon(c, settingsIcons[i].svg).Size(16, 16).TextColor(t.TextMuted)
				myui.Text(c, T(name)).FontSize(13)
			})
			if row.Clicked() {
				st.SettingsSection = i
				// A question left unanswered does not follow the pointer to
				// another section and wait there.
				st.ResetAsk = false
			}
		}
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
				st.settingsAdvanced(c)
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

// CloseSettings closes the window, keeping what was changed or putting the copy
// of the settings back. The page writes into the settings as it is used, so
// dropping is a restore, not a save. The window is the app's to close, so this
// asks for it: the state is put right first, the window second (ADR-67).
func (st *State) CloseSettings(keep bool) {
	st.settleSettings(keep)
	st.Act.Do(func() { st.Act.CloseSurface(SurfaceSettings) })
}

// RestoreSettings puts the copy of the settings back when the window goes
// without a press of its own buttons: its ✕ is the desktop's now (ADR-73), and
// a close that is not OK is a Cancel. A kept close has already moved the copy
// on, so there is nothing left to put back.
func (st *State) RestoreSettings() { st.settleSettings(false) }

// settleSettings writes what was changed, or puts the copy back, and makes that
// the copy: that is what leaves a second call with nothing to undo.
func (st *State) settleSettings(keep bool) {
	st.ResetAsk = false
	st.ProbeNote = ""
	if keep {
		st.Act.SaveSettings()
	} else {
		was := st.SettingsBefore
		st.Settings = was
		st.Vault = was.Vault
		st.VaultPassword = ""
		st.Reconnect = was.ReconnectOn()
		if st.LangOf(st.LangLabel) != was.Lang {
			st.LangLabel = st.LabelOf(was.Lang)
			st.Act.SetLang(was.Lang)
		}
	}
	st.SettingsBefore = st.Settings
	st.Act.Invalidate()
}

// settingsCard is one boxed group of settings, the title above its fields.
func (st *State) settingsCard(c *myui.Context, title string, body func()) {
	t := c.Theme()
	myui.Column(c).FillWidth().Shrink(0).Gap(10).Padding(18).Radius(RadiusCard).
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

// settingsAction is one row of a card: what the action is for on the left, the
// button that does it on the right, and the state of the last press under the
// title when there is one.
func (st *State) settingsAction(c *myui.Context, title, note, button string, onClick func()) {
	myui.Row(c).FillWidth().Gap(12).AlignItems(myui.Center).Children(func() {
		myui.Column(c).Grow(1).Gap(2).Shrink(0).Children(func() {
			myui.Text(c, T(title)).FontSize(13).Bold()
			st.settingsNote(c, note)
		})
		myui.Button(c, T(button)).OnClick(onClick)
	})
}
