package ui

import (
	"strings"
	"unicode/utf8"

	myui "github.com/egoist/mygo/ui"
)

// editorCard is what the file view opens a file into: its path, whether the
// text has changed since it was read, save and close, and the text itself.
// The file is the server's when the file view is, which the app decides;
// the card only shows.
func (st *State) editorCard(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().MinHeight(0).Background(t.Background).Children(func() {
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
			iconButton(c, iconClose, T("Close"), false).
				OnClick(func() { st.Act.Do(st.Act.CloseEditor) })
		})
		if st.EditorErr != "" {
			myui.Text(c, st.EditorErr).FontSize(12).TextColor(t.Danger).Padding(12, 6)
		}
		area := myui.TextArea(c, &st.EditorText).Grow(1).Shrink(1).MinHeight(0).FillWidth().FontSize(12)
		if line := st.EditorJumpLine; line > 0 {
			st.EditorJumpLine = 0
			at := lineStart(st.EditorText, line)
			area.SetTextSelection(at, at).Focus()
		}
	})
}

// lineStart returns the rune offset at the start of line, or the end of
// the document if the file shrank after the search.
func lineStart(text string, line int) int {
	offset := 0
	for line > 1 {
		before, rest, found := strings.Cut(text, "\n")
		offset += utf8.RuneCountInString(before)
		if !found {
			return offset
		}
		offset++
		text = rest
		line--
	}
	return offset
}
