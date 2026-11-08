package ui

import (
	"fmt"
	"strconv"

	myui "github.com/egoist/mygo/ui"
)

// Transfer is one file on its way between this machine and a server, or off
// it, as the panel shows it.
type Transfer struct {
	// ID is what a cancel names.
	ID   int
	Name string
	// Local says which way it goes: from the server to this machine, or the
	// other way.
	Local     bool
	Done      int64
	Total     int64
	Err       string
	Cancelled bool
	Ended     bool
}

// Percent is how far the transfer has come, between 0 and 100, unknown
// sizes counting as nothing yet.
func (t *Transfer) Percent() int {
	if t.Total <= 0 {
		return 0
	}
	p := int(t.Done * 100 / t.Total)
	if p > 100 {
		p = 100
	}
	return p
}

// transferBar is the lines under the file view's path: the copies in flight
// and the last few that ended, newest first, each with a ✕ while it goes.
func (st *State) transferBar(c *myui.Context) {
	if len(st.Transfers) == 0 {
		return
	}
	t := c.Theme()
	shown := 0
	for i := len(st.Transfers) - 1; i >= 0 && shown < transferRows; i-- {
		tr := st.Transfers[i]
		shown++
		arrow := "↑"
		if tr.Local {
			arrow = "↓"
		}
		text, color := tr.Name, t.TextMuted
		switch {
		case tr.Err != "":
			text, color = tr.Name+" — "+tr.Err, t.Danger
		case tr.Cancelled:
			text, color = tr.Name+" — "+T("cancelled"), t.TextMuted
		case tr.Ended:
			text = tr.Name + " — " + T("done")
		default:
			text = tr.Name + " " + strconv.Itoa(tr.Percent()) + "%"
			if tr.Total > 0 {
				text += "  " + humanSize(tr.Done) + " / " + humanSize(tr.Total)
			}
		}
		myui.Row(c).Padding(0, 10, 2, 12).Gap(6).Shrink(0).AlignItems(myui.Center).Children(func() {
			myui.Text(c, arrow).FontSize(11).TextColor(color)
			myui.Text(c, text).FontSize(11).TextColor(color).Grow(1).SingleLine().Tooltip(text)
			if !tr.Ended {
				myui.Text(c, "✕").FontSize(11).TextColor(t.TextMuted).
					Cursor(myui.CursorPointer).
					OnClick(func() { st.Act.Do(func() { st.Act.CancelTransfer(tr.ID) }) })
			}
		})
	}
	if len(st.Transfers) > transferRows {
		myui.Text(c, fmt.Sprintf(T("%d more"), len(st.Transfers)-transferRows)).
			FontSize(11).TextColor(t.TextMuted).Padding(0, 10, 4, 30)
	}
}

// transferRows is how many transfers the bar shows before it counts the
// rest: the panel is a column, not a list of its own.
const transferRows = 4
