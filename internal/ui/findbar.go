package ui

// findbar.go: the find bar the terminal hides and shows.
// It is the one strip that belongs to a single session rather than to the window:
// findBar draws the query box and the counts, closeFind puts the bar away and
// hands the keyboard back to the terminal.
// Only pane.go opens it (Ctrl+F, and the palette's "Find in terminal"). Keeping it
// apart means the terminal's own frame stays one screenful long.

import (
	"strconv"

	"github.com/egoist/mygo/plugins/terminal"
	myui "github.com/egoist/mygo/ui"
)

// findBar is the terminal's search, over it: the text, how many matches it
// has, the arrows that walk them and the cross that ends it. The terminal
// itself highlights the matches and scrolls the selected one into view, so
// this bar only says what to look for.
func (st *State) findBar(c *myui.Context, term *terminal.Terminal) {
	t := c.Theme()
	if st.FindQuery != st.FindText {
		st.FindText = st.FindQuery
		term.Search(st.FindQuery)
	}
	status := term.SearchStatus()
	myui.Row(c).Height(30).Shrink(0).FillWidth().Padding(0, 8).Gap(6).
		AlignItems(myui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		box := myui.SearchField(c, &st.FindQuery).
			Placeholder(T("Search this terminal…")).Width(240)
		box.Bind(&st.SearchField)
		st.HasSearchField = true
		count := ""
		switch {
		case status.Searching:
			count = strconv.Itoa(status.Total) + "…"
		case status.Total > 0 && status.Selected == 0:
			count = strconv.Itoa(status.Total)
		case status.Total > 0:
			count = strconv.Itoa(status.Selected) + " / " + strconv.Itoa(status.Total)
		case status.Text != "":
			count = T("No match")
		}
		myui.Text(c, count).FontSize(11).TextColor(t.TextMuted).Shrink(0)
		step := func(icon *icon, label string, fn func()) {
			b := myui.Box(c).Size(22, 22).Shrink(0).Radius(RadiusControl).Cursor(myui.CursorPointer).
				AlignItems(myui.Center).Justify(myui.Center).Label(T(label)).Tooltip(T(label))
			if b.Hovered() {
				b.Background(t.SurfaceHover)
			}
			b.Children(func() { myui.Icon(c, icon.svg).Size(14, 14).TextColor(t.TextMuted) })
			if b.Clicked() {
				fn()
				st.Act.Invalidate()
			}
		}
		step(iconUp, "Previous match", term.SearchPrevious)
		step(iconDown, "Next match", term.SearchNext)
		myui.Box(c).Grow(1)
		step(iconClose, "Close the search", func() { st.closeFind(term) })
	})
}

// closeFind ends the search, its highlights with it, and puts the bar away.
func (st *State) closeFind(term *terminal.Terminal) {
	st.FindOpen, st.FindQuery, st.FindText = false, "", ""
	term.EndSearch()
}
