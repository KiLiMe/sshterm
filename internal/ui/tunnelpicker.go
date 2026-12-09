// tunnelpicker.go is the left half of the tunnel window: the tunnels of
// every saved host, grouped by host, with the buttons that make, copy, move
// and forget one. It is here rather than in tunnelsdialog.go because it reads
// the state and calls Act; the box beside it only draws the form.
package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// tunnelPicker is the left side: the tunnels, and the buttons that make one,
// copy the one in front, move it in its host's run, and forget it. A row picks
// what the form edits, and a click on one that is already picked keeps what is
// typed in it.
func (st *State) tunnelPicker(c *myui.Context) {
	t := c.Theme()
	from := st.TunnelFrom
	carrier := st.hasTunnelCarrier()
	myui.Column(c).Width(tunnelPickWide).Shrink(0).FillHeight().Gap(6).Children(func() {
		myui.Column(c).Grow(1).Shrink(1).MaxHeight(st.tunnelPickRoom(c)).
			BorderWidth(1).BorderColor(t.Border).Radius(RadiusCard).Clip().Children(func() {
			st.tunnelPickList(c)
		})
		myui.Row(c).Gap(6).Shrink(0).Children(func() {
			// One button, two ways to make a tunnel: a new one, or a copy of the
			// one in front, which is the one the user already got right. Both
			// put a row in the list at once, and the form edits that row. With
			// no host to carry a tunnel there is nothing either item could do,
			// so the button is out of reach and says why: a menu whose items
			// only report an error is a menu that wasted the press.
			add := myui.Button(c, "+")
			if !carrier {
				add.Disabled(true).Tooltip(T("Save a host first: a tunnel is carried by one."))
			} else {
				add.Menu(func(m *myui.Menu) {
					if m.Item(T("New tunnel")).Chosen() {
						st.Act.Do(func() { st.Act.NewTunnel() })
					}
					if m.Item(T("Duplicate the tunnel in front")).Disabled(from == nil).Chosen() {
						st.Act.Do(func() { st.Act.DuplicateTunnel() })
					}
				})
			}
			if from != nil {
				// Forgetting is the one press in the window that cannot be
				// undone, and the row it acts on is picked with one press. The
				// button asks first: the same button, the second time.
				key := from.Host + "\x00" + from.Listen
				if st.TunnelDel == key {
					myui.Button(c, T("Forget?")).Tooltip(T("Press again to forget the tunnel in front")).OnClick(func() {
						st.Act.Do(func() {
							st.TunnelDel = ""
							st.Act.DeleteTunnel(from.Host, from.Listen)
						})
					})
				} else {
					myui.Button(c, "-").Tooltip(T("Forget the tunnel in front")).OnClick(func() {
						st.Act.Do(func() { st.TunnelDel = key })
					})
				}
				// The order is the one the host opens them in, so it is the
				// user's to set: the arrows move the tunnel in the run.
				tn, picked := st.pickedTunnel()
				at, count := st.tunnelPlace(tn)
				for _, a := range []struct {
					glyph, label string
					delta        int
				}{{"↑", "Move it up", -1}, {"↓", "Move it down", 1}} {
					b := myui.Button(c, a.glyph).Tooltip(T(a.label))
					if !picked || at+a.delta < 0 || at+a.delta >= count {
						b.Disabled(true)
					} else {
						delta := a.delta
						b.OnClick(func() {
							st.Act.Do(func() { st.Act.MoveTunnel(from.Host, from.Listen, delta) })
						})
					}
				}
			} else {
				// Nothing picked is nothing to forget or to move.
				myui.Button(c, "-").Disabled(true)
				myui.Button(c, "↑").Disabled(true)
				myui.Button(c, "↓").Disabled(true)
			}
		})
	})
}

// tunnelFields is the right side: what the tunnel in front of the form is. It
// scrolls in a window too short to hold it all, which keeps the buttons below
// the window where the eye looks for them.

// tunnelPickRoom is the list's own room: the form's, less the row of buttons
// under it and the gap between them.
func (st *State) tunnelPickRoom(c *myui.Context) float32 {
	if room := st.tunnelFieldsRoom(c) - tunnelPickBarH - 6; room > 60 {
		return room
	}
	return 60
}

// tunnelBoxWidth is how wide the window may be: its own tunnelBoxWide, in a
// window wide enough to hold it, and what the window leaves once the modal's
// margin and the card's padding are paid for in one that is not. A window wider
// than that is not narrowed by the card: it runs past its right edge.

// pickCard is one choice of a small set, as a card the whole of which picks
// it: the label names the choice and the note says what picking it means. The
// three kinds need exactly this. A card that cannot be picked is drawn as it is
// and takes no press.
func (st *State) pickCard(c *myui.Context, value *string, pick, label, note string, locked bool) {
	t := c.Theme()
	on := *value == pick
	card := myui.Column(c).Grow(1).Gap(1).Padding(4, 8).Radius(RadiusControl).FillWidth().
		BorderWidth(1).BorderColor(t.Border)
	if on {
		card.BorderColor(t.Accent).Background(t.Selection)
	}
	if locked {
		card.Cursor(myui.CursorDefault)
	} else {
		card.Cursor(myui.CursorPointer).OnClick(func() { st.Act.Do(func() { *value = pick }) })
	}
	card.Children(func() {
		myui.Radio(c, value, pick, T(label)).FontSize(11).Disabled(locked)
		myui.Text(c, T(note)).FontSize(9).TextColor(t.TextMuted)
	})
}

// pickChip is pickCard on one line: the choice, and the address it stands for
// as its note. The two listen addresses differ in exactly that, so the line
// says both and the form keeps a row of its height for a field.

// pickChip is pickCard on one line: the choice, and the address it stands for
// as its note. The two listen addresses differ in exactly that, so the line
// says both and the form keeps a row of its height for a field.
func (st *State) pickChip(c *myui.Context, value *string, pick, label, note string, locked bool) {
	t := c.Theme()
	on := *value == pick
	card := myui.Row(c).Grow(1).Gap(6).AlignItems(myui.Center).Padding(3, 8).Radius(RadiusControl).FillWidth().
		BorderWidth(1).BorderColor(t.Border)
	if on {
		card.BorderColor(t.Accent).Background(t.Selection)
	}
	if locked {
		card.Cursor(myui.CursorDefault)
	} else {
		card.Cursor(myui.CursorPointer).OnClick(func() { st.Act.Do(func() { *value = pick }) })
	}
	card.Children(func() {
		myui.Radio(c, value, pick, T(label)).FontSize(11).Disabled(locked)
		myui.Text(c, note).FontSize(10).TextColor(t.TextMuted).SingleLine()
	})
}

// tunnelPreview is what the form says the tunnel will be, in the words the
// list will show it in: a port not typed yet is a "?", and 0 a port the system
// picks.
