// snippets.go is the panel's snippet view: the lines kept to be typed into a
// terminal, run with a double click, which is one command on every server
// when the window broadcasts.
package ui

import (
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// snippetsView is the list of snippets, each with the start of what it
// types, since a name alone says little.
func (st *State) snippetsView(c *myui.Context) {
	t := c.Theme()
	st.listPanel(c, "No snippets yet.", len(st.Snippets), func(i int) {
		sn := st.Snippets[i]
		row := listRow(c, "snippet:"+strconv.Itoa(i), 34, false, func() {
			myui.Icon(c, iconBooklet.svg).Size(14, 14).TextColor(t.TextMuted)
			myui.Column(c).Gap(1).Grow(1).Children(func() {
				myui.Text(c, sn.Name).FontSize(12).TextColor(t.Text).SingleLine()
				myui.Text(c, oneLine(sn.Text)).FontSize(10).TextColor(t.TextMuted).SingleLine()
			})
		})
		if row.DoubleClicked() {
			st.Act.Do(func() { st.Act.RunSnippet(i) })
		}
		row.ContextMenu(func(m *myui.Menu) {
			if m.Item(T("Run")).Chosen() {
				st.Act.Do(func() { st.Act.RunSnippet(i) })
			}
			m.Separator()
			if m.Item(T("Delete")).Chosen() {
				st.Act.Do(func() { st.Act.DeleteSnippet(i) })
			}
		})
	})
}

// oneLine is what a snippet shows under its name: its text with the line
// breaks turned to spaces.
func oneLine(text string) string {
	s := strings.ReplaceAll(text, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	if len(s) > 120 {
		s = s[:120] + "…"
	}
	return s
}
