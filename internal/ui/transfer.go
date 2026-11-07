package ui

import (
	"strconv"

	myui "github.com/egoist/mygo/ui"
)

// Transfer is one file on its way between this machine and a server, or off
// it, as the panel shows it.
type Transfer struct {
	Name string
	// Local says which way it goes: from the server to this machine, or the
	// other way.
	Local bool
	Done  int64
	Total int64
	Err   string
	Ended bool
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

// transferBar is the line under the file view's path: the transfer in
// flight, or how the last one ended.
func (st *State) transferBar(c *myui.Context) {
	tr := st.Transfer
	if tr == nil {
		return
	}
	t := c.Theme()
	arrow := "↑"
	if tr.Local {
		arrow = "↓"
	}
	text, color := tr.Name, t.TextMuted
	switch {
	case tr.Err != "":
		text, color = tr.Name+" — "+tr.Err, t.Danger
	case tr.Ended:
		text = tr.Name + " — " + T("done")
	default:
		text = tr.Name + " " + strconv.Itoa(tr.Percent()) + "%"
		if tr.Total > 0 {
			text += "  " + humanSize(tr.Done) + " / " + humanSize(tr.Total)
		}
	}
	myui.Row(c).Padding(0, 10, 6, 12).Gap(6).Shrink(0).AlignItems(myui.Center).Children(func() {
		myui.Text(c, arrow).FontSize(11).TextColor(color)
		myui.Text(c, text).FontSize(11).TextColor(color).Grow(1).SingleLine().Tooltip(text)
	})
}
