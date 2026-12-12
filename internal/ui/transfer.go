package ui

import (
	"fmt"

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
	Local bool
	// Done is how much has gone and Total how much there is: a size the
	// server could not name leaves Total at zero, and the row counts bytes
	// without a bar.
	Done  int64
	Total int64
	// Speed is bytes a second, measured over the last moments of the copy;
	// it stays zero for the ones that are done, paused or failed.
	Speed     int64
	Paused    bool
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

// transferStatus gives every workspace a way to see and manage running copies.
func (st *State) transferStatus(c *myui.Context) {
	if len(st.Transfers) == 0 {
		return
	}
	if barButton(c, transferSummary(st.Transfers), false).Clicked() {
		st.Act.Do(func() {
			st.FocusMode = false
			if side, pane, tab := st.findView(ViewTransfers); side != "" {
				st.showFront(side, pane, tab)
				return
			}
			st.opensView(ViewTransfers)
		})
	}
}

func transferSummary(list []*Transfer) string {
	label := T("Transfers")
	var active, paused int
	var unknownTotal bool
	var done, total float64
	for _, tr := range list {
		if tr.Ended {
			continue
		}
		if tr.Paused {
			paused++
		} else {
			active++
		}
		done += float64(tr.Done)
		if tr.Total <= 0 {
			unknownTotal = true
		} else {
			total += float64(tr.Total)
		}
	}
	if active+paused == 0 {
		return label
	}
	if active > 0 {
		label += " · " + fmt.Sprintf(T("%d active"), active)
	}
	if paused > 0 {
		label += " · " + fmt.Sprintf(T("%d paused"), paused)
	}
	if unknownTotal {
		return label + " · " + humanSize(int64(done))
	}
	return label + fmt.Sprintf(" · %d%%", int(min(100, done/total*100)))
}

// transferView is the dock's transfers view: every copy the app remembers,
// newest first, each with how far it has come and the buttons to hold it or
// to stop it.
func (st *State) transferView(c *myui.Context) {
	t := c.Theme()
	if len(st.Transfers) == 0 {
		myui.Column(c).FillWidth().Grow(1).Center().Gap(4).Children(func() {
			myui.Text(c, T("No transfers yet")).FontSize(12).TextColor(t.TextMuted)
			myui.Text(c, T("Copy a file from the file view.")).FontSize(11).TextColor(t.TextMuted)
		})
		return
	}
	myui.Scroll(c).Grow(1).FillWidth().Children(func() {
		for i := len(st.Transfers) - 1; i >= 0; i-- {
			st.transferRow(c, st.Transfers[i])
		}
	})
}

// transferRow is one copy: which way it goes, its name and how far it is,
// and the buttons that hold it or stop it while it is still going.
func (st *State) transferRow(c *myui.Context, tr *Transfer) {
	t := c.Theme()
	arrow := "↑"
	if tr.Local {
		arrow = "↓"
	}
	color := t.Text
	switch {
	case tr.Err != "":
		color = t.Danger
	case tr.Cancelled, tr.Ended:
		color = t.TextMuted
	}
	myui.Column(c).Shrink(0).Gap(4).Padding(6, 12, 6, 12).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
			myui.Text(c, arrow).FontSize(11).TextColor(color)
			myui.Text(c, tr.Name).FontSize(12).TextColor(color).Grow(1).MinWidth(0).SingleLine().Tooltip(tr.Name)
			if !tr.Ended {
				label := T("Pause")
				if tr.Paused {
					label = T("Resume")
				}
				barButton(c, label, false).OnClick(func() {
					id, paused := tr.ID, tr.Paused
					st.Act.Do(func() {
						if paused {
							st.Act.ResumeTransfer(id)
							return
						}
						st.Act.PauseTransfer(id)
					})
				})
				iconButton(c, iconClose, T("Cancel transfer"), false).OnClick(func() {
					st.Act.Do(func() { st.Act.CancelTransfer(tr.ID) })
				})
			}
		})
		meta := transferMeta(tr)
		myui.Text(c, meta).FontSize(11).TextColor(color).SingleLine().Tooltip(meta)
		st.transferProgress(c, tr, color)
	})
}

// transferProgress is the thin bar under a copy: the part done in the copy's
// colour, the rest in the line colour. A size nobody could name leaves no
// bar to fill, so the row keeps its height and says nothing about a share.
func (st *State) transferProgress(c *myui.Context, tr *Transfer, color myui.Color) {
	t := c.Theme()
	share := tr.Percent()
	bar := myui.Row(c).Height(3).FillWidth().Radius(2).Background(t.Border)
	if tr.Total <= 0 {
		return
	}
	bar.Children(func() {
		if share >= 100 {
			myui.Box(c).Grow(1).Height(3).Radius(2).Background(color)
			return
		}
		filled := share
		if filled < 1 {
			filled = 1
		}
		myui.Box(c).Grow(float32(filled)).Height(3).Radius(2).Background(color)
		myui.Box(c).Grow(float32(100 - filled)).Height(3).Background(t.Border)
	})
}

// transferMeta is the line beside a copy's name: how fast it goes and how
// much is left, or what became of it.
func transferMeta(tr *Transfer) string {
	switch {
	case tr.Err != "":
		return tr.Err
	case tr.Cancelled:
		return T("cancelled")
	case tr.Ended:
		return T("done") + " · " + humanSize(tr.Done)
	}
	out := humanSize(tr.Done)
	if tr.Total > 0 {
		out += " / " + humanSize(tr.Total)
	}
	if tr.Paused {
		return T("Paused") + " · " + out
	}
	if tr.Speed > 0 {
		out = humanSize(tr.Speed) + "/s · " + out
		if left := transferETA(tr); left != "" {
			out += " · " + left
		}
	}
	return out
}

// transferSpeed is the byte rate of everything in flight, for the footer of
// the transfers view: empty while nothing is moving.
func transferSpeed(list []*Transfer) string {
	var sum int64
	for _, tr := range list {
		if !tr.Ended && !tr.Paused {
			sum += tr.Speed
		}
	}
	if sum <= 0 {
		return ""
	}
	return " · " + humanSize(sum) + "/s"
}

// transferETA is how long the copy has left at the speed it is going, empty
// while it is going nowhere.
func transferETA(tr *Transfer) string {
	if tr.Speed <= 0 || tr.Total <= 0 {
		return ""
	}
	left := tr.Total - tr.Done
	if left <= 0 {
		return ""
	}
	secs := left / tr.Speed
	return fmt.Sprintf(T("%d:%02d left"), secs/60, secs%60)
}
