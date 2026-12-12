// focus.go is focus mode (专注模式): the page and nothing else. The menus, the
// docks and the status bar go away, which is what a person wants when the
// window is one terminal wide; the tab strips stay, because switching
// session is still the page's own business. A 24-high strip keeps the way
// out in sight and names the key that does the same.
package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// focusStripHeight is the row the mode leaves at the top: 24, as tall as the
// status bar it replaces at the other end.
const focusStripHeight = 24

// focusStrip is the whole chrome of focus mode: the session's name in the
// middle, the way out at the right.
func (st *State) focusStrip(c *myui.Context) {
	t := c.Theme()
	myui.Row(c).Key("focusstrip").Height(focusStripHeight).Shrink(0).FillWidth().
		Padding(0, 8).Gap(8).AlignItems(myui.Center).
		Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		myui.Text(c, T("Focus mode")).FontSize(11).TextColor(t.TextMuted)
		myui.Row(c).Grow(1)
		st.transferStatus(c)
		myui.Text(c, scFocus.label).FontSize(11).TextColor(t.TextMuted)
		if barButton(c, T("Exit focus mode"), false).Clicked() {
			st.Act.Do(func() { st.FocusMode = false })
		}
	})
}

// barButton is a small button of text, on the rows the window draws above and
// below its page: the height of the row, no chrome until the pointer is on
// it, the label the same size as the menu labels beside it.
func barButton(c *myui.Context, label string, on bool) myui.Element {
	t := c.Theme()
	b := myui.Row(c).Height(20).Shrink(0).Padding(0, 8).Radius(RadiusControl).
		AlignItems(myui.Center).Cursor(myui.CursorPointer).Label(label).Tooltip(label)
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered(), on:
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		myui.Text(c, label).FontSize(12).TextColor(t.Text)
	})
	return b
}
