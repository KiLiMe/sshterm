// rows.go is the one way a list row looks: the files, the snippets, the
// triggers, the history lines and the sections of the settings all pick
// with the same row, so a selection and the pointer mean one thing. A panel
// that is nothing but such rows is a listPanel, so its frame is one too.
package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// listRow draws a row that can be picked: key names it across passes,
// selected lights it and hovering anything else says it can be clicked.
func listRow(c *myui.Context, key string, height float32, selected bool, children func()) myui.Element {
	t := c.Theme()
	row := myui.Row(c).Key(key).Height(height).Shrink(0).Padding(0, 8).Gap(6).
		Radius(6).AlignItems(myui.Center).Cursor(myui.CursorPointer)
	switch {
	case selected:
		row.Background(t.Selection)
	case row.Hovered():
		row.Background(t.SurfaceHover)
	}
	row.Children(children)
	return row
}

// listPanel is a panel view that is nothing but a column of rows: the
// snippets and the triggers are these. empty is the note it shows when there
// is nothing to list, and row draws one of the n.
func (st *State) listPanel(c *myui.Context, empty string, n int, row func(i int)) {
	if n == 0 {
		st.panelNote(c, T(empty))
		return
	}
	myui.Scroll(c).Grow(1).Children(func() {
		myui.Column(c).Gap(1).Padding(0, 8, 8, 10).Children(func() {
			for i := 0; i < n; i++ {
				row(i)
			}
		})
	})
}
