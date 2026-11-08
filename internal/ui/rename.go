package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// renameDialog asks what one tab should be called. It is a box of its own
// rather than an edit in the tab, because the strip is 34 DIP tall and a
// field in it would be a field in the way.
func (st *State) renameDialog(c *myui.Context) {
	t := c.Theme()
	open := st.RenameOpen
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(12).Padding(20).Width(360).Children(func() {
			myui.Text(c, T("Rename tab")).FontSize(15).FontWeight(600).TextColor(t.Text)
			myui.Text(c, T("Empty puts back the name the program and the host give it.")).
				FontSize(12).TextColor(t.TextMuted)
			field := myui.TextInput(c.Key("rename-text"), &st.RenameText).
				Placeholder(T("Tab name")).OnSubmit(func() { st.Act.Do(st.Act.SaveRename) })
			field.AutoFocus()
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.Button(c, T("Cancel")).OnClick(func() {
					st.Act.Do(st.Act.CloseRename)
				})
				myui.PrimaryButton(c, T("Save")).OnClick(func() {
					st.Act.Do(st.Act.SaveRename)
				})
			})
		})
	})
	if !open {
		st.RenameOpen = false
	}
}
