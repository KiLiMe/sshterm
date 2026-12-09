package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// editorCard is what the file view opens a file into: its path, whether the
// text has changed since it was read, save and close, and the text itself.
// The file is the server's when the file view is, which the app decides;
// the card only shows.
func (st *State) editorCard(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().Background(t.Background).Children(func() {
		myui.Row(c).Height(36).Shrink(0).Padding(0, 12).Gap(8).AlignItems(myui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			myui.Icon(c, iconFile.svg).Size(14, 14).TextColor(t.TextMuted)
			myui.Text(c, st.EditorPath).FontSize(12).TextColor(t.Text).Grow(1).
				SingleLine().Tooltip(st.EditorPath)
			if st.EditorText != st.EditorSaved {
				myui.Text(c, T("Unsaved")).FontSize(11).TextColor(t.Warning).Shrink(0)
			}
			if b := myui.Button(c, T("Save")); b.Clicked() {
				st.Act.Do(st.Act.SaveEditor)
			}
			x := myui.Box(c).Size(22, 22).Shrink(0).Radius(RadiusControl).Cursor(myui.CursorPointer).
				AlignItems(myui.Center).Justify(myui.Center).
				Label(T("Close")).Tooltip(T("Close"))
			if x.Hovered() {
				x.Background(t.SurfaceHover)
			}
			x.Children(func() { myui.Icon(c, iconClose.svg).Size(12, 12).TextColor(t.TextMuted) })
			if x.Clicked() {
				st.Act.Do(st.Act.CloseEditor)
			}
		})
		if st.EditorErr != "" {
			myui.Text(c, st.EditorErr).FontSize(12).TextColor(t.Danger).Padding(12, 6)
		}
		myui.TextArea(c, &st.EditorText).Grow(1).FillWidth().FontSize(12)
	})
}
