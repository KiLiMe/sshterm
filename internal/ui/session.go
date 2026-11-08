package ui

import (
	"strconv"
	"strings"

	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// sessionTab is the session settings' tab of the strip, drawn whether they
// are in front or not: their ✕ puts them away without keeping the edit.
func (st *State) sessionTab(c *myui.Context) {
	t := c.Theme()
	sel := st.SessionOpen
	n := 1
	if p := st.PaneAt(st.Tabs.Focus); p != nil {
		n = len(p.Tabs) + 1
		if st.SettingsOpen {
			n++
		}
	}
	tab := myui.Row(c).Key("session-tab").Height(34).Shrink(0).Padding(0, 12).Gap(6).
		AlignItems(myui.Center).Cursor(myui.CursorPointer).Tooltip(T("Session settings")).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border)
	if sel {
		tab.Background(t.Background).BorderWidth(2, 0, 0, 0).BorderColor(t.Accent)
	} else if tab.Hovered() {
		tab.Background(t.SurfaceHover)
	}
	tab.Children(func() {
		myui.Text(c, strconv.Itoa(n)).FontSize(10).TextColor(t.TextMuted)
		myui.Icon(c, pick(sel, iconTermOn, iconTerminal).svg).Size(12, 12).TextColor(t.TextMuted)
		ink := t.TextMuted
		if sel {
			ink = t.Text
		}
		myui.Text(c, T("Session settings")).FontSize(12).SingleLine().TextColor(ink)
		if !sel && !tab.Hovered() {
			return
		}
		x := myui.Box(c).Size(16, 16).Shrink(0).Radius(4).Cursor(myui.CursorPointer).
			AlignItems(myui.Center).Justify(myui.Center).Label(T("Close")).Tooltip(T("Close"))
		if x.Hovered() {
			x.Background(t.SurfacePressed)
		}
		x.Children(func() {
			myui.Icon(c, iconClose.svg).Size(10, 10).TextColor(t.TextMuted)
		})
		if x.Clicked() {
			st.Act.Do(func() { st.SessionOpen = false })
		}
	})
	if tab.Clicked() {
		st.Act.Do(func() {
			st.SettingsOpen = false
			st.SessionOpen = true
		})
	}
}

// sessionPage is 会话 → 首选项 → 会话设置: the terminal the window opens for
// a local shell — its program, the arguments, the folder it starts in and
// the tags that name it. There is no choice of shell on purpose: the path
// says which one it is, and empty means the system's.
func (st *State) sessionPage(c *myui.Context) {
	t := c.Theme()
	myui.Scroll(c).Grow(1).FillHeight().Children(func() {
		myui.Column(c).Gap(12).Padding(24).Width(520).Children(func() {
			myui.Text(c, T("Session settings")).FontSize(16).Bold()
			myui.Text(c, T("What the new local shell and Startup → shell open: the program, its arguments, where it starts and its tags.")).
				FontSize(12).TextColor(t.TextMuted)
			myui.Field(c, T("Terminal path"), func() {
				myui.TextInput(c.Key("session-program"), &st.SessionForm.Program).
					Placeholder(T("Empty for the system's own shell."))
			})
			myui.Field(c, T("Terminal arguments"), func() {
				myui.TextInput(c.Key("session-args"), &st.SessionForm.Args).
					Placeholder(T("For example, --login -i"))
			})
			myui.Field(c, T("Working directory"), func() {
				myui.TextInput(c.Key("session-dir"), &st.SessionForm.Dir).
					Placeholder(T("Empty for the home folder."))
			})
			myui.Field(c, T("Tags"), func() {
				myui.Column(c).Gap(6).Children(func() {
					if len(st.SessionForm.Tags) > 0 {
						myui.Row(c).Gap(6).Children(func() {
							for i := range st.SessionForm.Tags {
								i := i
								chip := myui.Row(c).Key("session-tag-"+st.SessionForm.Tags[i]).Gap(4).
									Padding(2, 7).Radius(10).Background(t.SurfaceHover).
									AlignItems(myui.Center).Cursor(myui.CursorPointer)
								chip.Children(func() {
									myui.Text(c, st.SessionForm.Tags[i]).FontSize(11).TextColor(t.Text)
									myui.Text(c, "×").FontSize(11).TextColor(t.TextMuted)
								})
								if chip.Clicked() {
									st.SessionForm.Tags = append(st.SessionForm.Tags[:i:i], st.SessionForm.Tags[i+1:]...)
								}
							}
						})
					}
					myui.TextInput(c.Key("session-tag"), &st.SessionTagDraft).
						Placeholder(T("Type a tag and press Enter")).OnSubmit(st.addSessionTag)
				})
			})
			myui.Row(c).Justify(myui.End).Gap(8).Children(func() {
				myui.Button(c, T("Cancel")).OnClick(func() {
					st.Act.Do(func() { st.SessionOpen = false })
				})
				myui.PrimaryButton(c, T("OK")).OnClick(func() {
					s := st.SessionForm
					st.Act.Do(func() {
						st.SessionOpen = false
						st.Act.SaveSession(s)
					})
				})
			})
		})
	})
}

// addSessionTag keeps the tag being typed, unless it is empty or already
// there.
func (st *State) addSessionTag() {
	tag := strings.TrimSpace(st.SessionTagDraft)
	st.SessionTagDraft = ""
	if tag == "" {
		return
	}
	for _, had := range st.SessionForm.Tags {
		if strings.EqualFold(had, tag) {
			return
		}
	}
	st.SessionForm.Tags = append(st.SessionForm.Tags, tag)
}

// SessionOf asks the settings for the session dialog's first state.
func (st *State) SessionOf() store.Session {
	if st.Settings.Session == nil {
		return store.Session{}
	}
	return *st.Settings.Session
}
