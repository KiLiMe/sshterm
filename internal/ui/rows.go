// rows.go is the one way a list row looks: the files, the snippets, the
// triggers, the history lines and the sections of the settings all pick
// with the same row, so a selection and the pointer mean one thing.
package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// listRow draws a row that can be picked: key names it across passes,
// selected lights it and edges it in the accent so the pick is told apart from
// the card it sits in, and hovering anything else says it can be clicked.
func listRow(c *myui.Context, key string, height float32, selected bool, children func()) myui.Element {
	t := c.Theme()
	row := myui.Row(c).Key(key).Height(height).Shrink(0).Padding(0, 8).Gap(6).
		Radius(RadiusControl).AlignItems(myui.Center).Cursor(myui.CursorPointer)
	switch {
	case selected:
		row.Background(t.Selection).BorderWidth(1).BorderColor(t.Accent)
	case row.Hovered():
		row.Background(t.SurfaceHover)
	}
	row.Children(children)
	return row
}
