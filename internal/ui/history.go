// history.go is the panel's history view: the lines typed into the session
// in front, newest first, which a double click types again.
package ui

import (
	"strconv"

	myui "github.com/egoist/mygo/ui"
)

// HistoryLine is one line the session was given: Key names the session it
// belongs to, Line is what was typed.
type HistoryLine struct {
	Key  string
	Line string
}

// historyView lists the lines, narrowed by the search field above them.
func (st *State) historyView(c *myui.Context) {
	myui.Row(c).Padding(0, 10, 8, 12).Gap(2).Shrink(0).AlignItems(myui.Center).Children(func() {
		box := myui.SearchField(c, &st.HistoryQuery).
			Placeholder(T("Search the history…")).Grow(1).MinWidth(0)
		if box.Changed() {
			st.Act.Do(st.Act.RefreshHistory)
		}
	})
	myui.Scroll(c).Grow(1).FillHeight().Children(func() {
		myui.Column(c).FillWidth().Gap(1).Children(func() {
			if st.Active() == nil {
				st.panelNote(c, T("History belongs to a session."))
				return
			}
			if len(st.History) == 0 {
				st.panelNote(c, T("Nothing typed yet."))
				return
			}
			for i, h := range st.History {
				i, h := i, h
				row := myui.Row(c).Key("history:"+strconv.Itoa(i)).Height(26).Shrink(0).
					Padding(0, 8).Gap(6).Radius(5).AlignItems(myui.Center).
					Cursor(myui.CursorPointer)
				if st.Selected == "history:"+strconv.Itoa(i) {
					row.Background(c.Theme().Selection)
				}
				row.Children(func() {
					myui.Text(c, h.Line).FontSize(11).SingleLine().
						TextColor(c.Theme().Text)
				})
				if row.Clicked() {
					key := "history:" + strconv.Itoa(i)
					st.Act.Do(func() { st.Selected = key })
				}
				if row.DoubleClicked() {
					line := h.Line
					st.Act.Do(func() { st.Act.SendHistory(line) })
				}
				row.ContextMenu(func(m *myui.Menu) {
					if m.Item(T("Run")).Chosen() {
						st.Act.Do(func() { st.Act.SendHistory(h.Line) })
					}

				})
			}
		})
	})
}
