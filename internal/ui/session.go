package ui

import (
	"strings"

	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// SessionView draws 会话 → 首选项 → 会话设置 in a window of its own (ADR-68):
// the bar it is dragged by, the card, and the two buttons it ends with. It used
// to be one more tab of the strip, which made a page of settings look like a
// session: it closed with ✕ like a session, and the last session's tab lost the
// accent while it was up.
func SessionView(c *myui.Context, st *State) {
	st.formWindow(c, T("Session settings"), func() { st.Act.CloseSurface(SurfaceSession) }, func() {
		st.sessionPage(c)
	})
}

// sessionPage is 会话 → 首选项 → 会话设置: the terminal the window opens for
// a local shell — its program, the arguments, the folder it starts in and
// the tags that name it. There is no choice of shell on purpose: the path
// says which one it is, and empty means the system's.
func (st *State) sessionPage(c *myui.Context) {
	t := c.Theme()
	myui.Scroll(c).Grow(1).Shrink(1).FillWidth().Children(func() {
		myui.Column(c).Gap(12).Padding(20, 16).Children(func() {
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
			cardFooter(c, "Cancel", func() { st.Act.CloseSurface(SurfaceSession) },
				"OK", func() {
					s := st.SessionForm
					st.Act.Do(func() { st.Act.SaveSession(s) })
					st.Act.CloseSurface(SurfaceSession)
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
