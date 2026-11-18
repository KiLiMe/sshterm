// triggers.go is the panel's trigger view: what the output is matched
// against, and what is typed back when it matches. It holds nothing of how
// a trigger fires, so the app can run them without the view.
package ui

import (
	"strconv"

	myui "github.com/egoist/mygo/ui"
)

// triggersView lists the triggers, one row each: the pattern the output must
// hold, and what is sent when a line does. A delete in the row's menu is all
// the editing the panel does; the rest is the app's.
func (st *State) triggersView(c *myui.Context) {
	t := c.Theme()
	st.listPanel(c, "No triggers yet.", len(st.Triggers), func(i int) {
		tr := st.Triggers[i]
		row := listRow(c, "trigger:"+strconv.Itoa(i), 34, false, func() {
			myui.Icon(c, iconTrigger.svg).Size(14, 14).TextColor(t.TextMuted)
			myui.Column(c).Gap(1).Grow(1).MinWidth(0).Children(func() {
				myui.Text(c, tr.Name).FontSize(12).TextColor(t.Text).SingleLine()
				myui.Text(c, tr.Pattern+" → "+oneLine(tr.Send)).FontSize(10).
					TextColor(t.TextMuted).SingleLine()
			})
		})
		row.ContextMenu(func(m *myui.Menu) {
			if m.Item(T("Delete")).Chosen() {
				st.Act.Do(func() { st.Act.DeleteTrigger(i) })
			}
		})
	})
}
