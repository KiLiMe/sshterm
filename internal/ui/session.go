package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// sessionTab is the session settings' tab of the strip: the settings are
// one more card open beside the sessions, and their ✕ puts them away
// without keeping the edit.
func (st *State) sessionTab(c *myui.Context) {
	st.tabWithClose(c, "session-tab", "Session settings", iconTermOn, func() {
		st.Act.Do(func() { st.SessionOpen = false })
	})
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
				st.tagField(c, "session", &st.SessionForm.Tags, &st.SessionTagDraft)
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
