// tunnelsdialog.go is the window that keeps the tunnels: the card itself, and
// the right half of it — the form of the tunnel being made or changed, the line
// above the form that says whether that tunnel listens and the one button that
// starts or stops it, and the sentence above Close that says what closing will
// do. The left half is tunnelpicker.go, what the form's words mean is
// tunneldraft.go, and the row itself is tunnels.go (ADR-61).
//
// The window used to be two cards — a list that only showed state, and a box
// that only edited one tunnel — which made the user pick between two places to
// look at one thing. The list and the form are one window, as they are in
// WindTerm, and the row's "start" and "stop" became the form's status switch,
// which is the same pair of words for the selection.
package ui

import (
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// The window's own numbers, in DIPs. The room its two sides get is what the
// window leaves once these and the card around them are paid for.
const (
	tunnelPad     = 16
	tunnelGap     = 8
	tunnelFooterH = 28
	// tunnelHintH is the line above the buttons, which says when a change
	// takes effect: the card around the window keeps it too.
	tunnelHintH = 18
	// tunnelPickWide is the list's share of that width.
	tunnelPickWide = 220
	// tunnelPickBarH is the row of "+" and "-" under the list.
	tunnelPickBarH = 26
)

// TunnelsView draws the window the tunnels have (ADR-61, ADR-67): the list on
// the left that picks what the form on the right edits, the line above the
// buttons that says what closing will do, and the buttons that are the only way
// to keep what is typed (ADR-62).
func TunnelsView(c *myui.Context, st *State) {
	// Escape is the window's ✕: a form nobody wrote is a copy, and putting it
	// away drops it (ADR-62).
	st.formWindow(c, func() { st.Act.CancelTunnel() }, func() {
		t := c.Theme()
		myui.Column(c).Gap(tunnelGap).Padding(tunnelPad).Grow(1).Shrink(1).FillWidth().Children(func() {
			myui.Row(c).Gap(12).Grow(1).Shrink(1).AlignItems(myui.Stretch).Children(func() {
				st.tunnelPicker(c)
				myui.Column(c).Width(1).FillHeight().Shrink(0).Background(t.Border)
				st.tunnelFields(c)
			})
			// Three ways out of the form: keep what is typed and stay, keep it and
			// go, or go without it. Nothing else writes the form, so the line
			// above says what there is to keep (ADR-62).
			hint, dirty := st.tunnelFooterHint()
			color := t.TextMuted
			if dirty {
				color = t.Accent
			}
			myui.Text(c, hint).FontSize(10).TextColor(color).Shrink(0)
			tn, picked := st.pickedTunnel()
			locked := picked && tn.Running
			// The window's own switch, on the far side from the form's three
			// buttons: every tunnel at once, where Start and Stop are one
			// tunnel's (ADR-83).
			running, startable := st.tunnelsAll()
			myui.Row(c).Gap(8).Shrink(0).AlignItems(myui.Center).Children(func() {
				if running {
					myui.Button(c, T("Stop all")).OnClick(func() {
						st.Act.Do(func() { st.Act.StopAllTunnels() })
					})
				} else {
					all := myui.Button(c, T("Start all"))
					if !startable {
						all.Disabled(true).Tooltip(T("No tunnel has what it takes to listen yet."))
					} else {
						all.OnClick(func() {
							st.Act.Do(func() { st.Act.StartAllTunnels() })
						})
					}
				}
				myui.Row(c).Grow(1)
				apply := myui.Button(c, T("Apply"))
				apply.OnClick(func() { st.Act.Do(func() { st.Act.ApplyTunnel() }) })
				// Nothing to keep, or nothing that may be written while it
				// listens: the button says that by being out of reach.
				if !picked || locked || !dirty {
					apply.Disabled(true)
				}
				myui.Button(c, T("Cancel")).OnClick(func() {
					st.Act.Do(func() { st.Act.CancelTunnel() })
				})
				myui.PrimaryButton(c, T("OK")).OnClick(func() {
					st.Act.Do(func() { st.Act.CloseTunnelForm() })
				})
			})
		})
	})
}

// tunnelsAll is what the window's own switch works with: whether any tunnel
// listens now, and whether any that does not has what it takes to. Stopping
// wins when both are true, since stopping is the smaller loss (ADR-83).
func (st *State) tunnelsAll() (running, startable bool) {
	for _, tn := range st.Tunnels {
		switch {
		case tn.Running:
			running = true
		case tn.Ready:
			startable = true
		}
	}
	return running, startable
}

func (st *State) tunnelFields(c *myui.Context) {
	f := &st.TunnelForm
	t := c.Theme()
	// A tunnel that listens cannot be changed: the port it holds is the one
	// the form would have to take away from it first, and taking it away
	// stops what it carries. The status line above the form stops it.
	tn, picked := st.pickedTunnel()
	locked := picked && tn.Running
	// A SOCKS5 proxy carries wherever the client asks: there is no one
	// address to fill in.
	carries := f.Kind != "socks"
	myui.Column(c).Grow(1).Shrink(1).Gap(6).Children(func() {
		// The line above the form is the window's one place for saying why the
		// form cannot be saved: the error, in the words of the app that tried.
		// It sits outside the scroll, since a sentence under the last field is
		// a sentence the user has to scroll to find.
		if st.TunnelErr != "" {
			myui.Text(c, st.TunnelErr).FontSize(11).TextColor(t.Danger).Shrink(0)
		}
		// Nothing picked is a room with nothing in it: a form nobody can type
		// into says less than one sentence and a button, so that is what the
		// box holds until the list has something (ADR-56).
		if !picked {
			myui.Column(c).Grow(1).Shrink(1).Center().Gap(10).Padding(16).Children(func() {
				myui.Text(c, tunnelFormHint(st.hasTunnelCarrier())).
					FontSize(11).TextColor(t.TextMuted)
				add := myui.PrimaryButton(c, T("New tunnel"))
				if st.hasTunnelCarrier() {
					add.OnClick(func() { st.Act.Do(func() { st.Act.NewTunnel() }) })
				} else {
					add.Disabled(true).Tooltip(T("Save a host first: a tunnel is carried by one."))
				}
			})
			return
		}
		// Whether it listens, where, and the button that starts or stops it:
		// outside the dimmed form, since stopping is what makes the form
		// writable again.
		st.tunnelStatus(c, tn, locked)
		myui.Scroll(c).Grow(1).Shrink(1).FillWidth().MaxHeight(st.tunnelFieldsRoom(c)).Children(func() {
			myui.Column(c).Gap(tunnelGap).FillWidth().Disabled(locked).Children(func() {
				// The name and the host sit on one line: both are one line of text,
				// and the form has to fit a window 620 tall.
				myui.Row(c).Gap(10).Children(func() {
					myui.Field(c, T("Name"), func() {
						myui.TextInput(c.Key("tunnel-name"), &f.Name).
							Placeholder(T("For example: the local port of a web server")).
							ReadOnly(locked)
					}).Grow(1)
					myui.Field(c, T("Host"), func() { st.tunnelHostField(c, f) }).Width(190)
				})
				myui.Field(c, T("Kind"), func() {
					// The three kinds as three cards, each saying which side
					// listens: the words alone name the side and nothing else.
					myui.Row(c).Gap(8).Children(func() {
						for _, k := range tunnelKinds {
							st.pickCard(c, &f.Kind, k.kind, k.label, k.note, locked)
						}
					})
				})
				// The addresses of a tunnel that carries somewhere sit on one
				// line too: the two ports and the machine they reach.
				myui.Row(c).Gap(10).Children(func() {
					myui.Field(c, T("Listen port"), func() {
						myui.TextInput(c.Key("tunnel-port"), &f.Port).
							Placeholder(T("8080, or 0 for any")).ReadOnly(locked)
						fieldNote(c, st.tunnelListenIssue(f))
					}).Grow(1)
					if carries {
						// No example in the places nothing has been typed into: a
						// grey 80 reads as a port already chosen, and a tunnel is
						// made before it is filled in (ADR-57).
						myui.Field(c, T("Target port"), func() {
							myui.TextInput(c.Key("tunnel-to-port"), &f.ToPort).ReadOnly(locked)
							fieldNote(c, st.tunnelTargetIssue(f))
						}).Width(92)
						myui.Field(c, T("Target address"), func() {
							myui.TextInput(c.Key("tunnel-to"), &f.ToHost).ReadOnly(locked)
						}).Grow(1)
					}
				})
				// What the tunnel still needs, in the words it will be kept
				// in: a tunnel is made before it is finished, and half of one
				// is not a form with an error but a form with a next step.
				if carries && (strings.TrimSpace(f.ToHost) == "" || strings.TrimSpace(f.ToPort) == "") {
					myui.Text(c, T("A tunnel needs a target address and port before it can start.")).
						FontSize(10).TextColor(t.TextMuted).Shrink(0)
				}
				myui.Field(c, T("Listen on"), func() {
					myui.Row(c).Gap(8).Children(func() {
						// One line each: the address is the whole difference
						// between them, and it is what the note says.
						st.pickChip(c, &f.Bind, "127.0.0.1", "This machine only", "127.0.0.1", locked)
						st.pickChip(c, &f.Bind, "0.0.0.0", "Every interface", "0.0.0.0", locked)
					})
				})
				if f.Bind == "0.0.0.0" {
					myui.Text(c, T("Every interface: anything on this network can reach the port.")).
						FontSize(10).TextColor(t.Danger).Shrink(0)
				}
				// Opening is the status line's own button: a tunnel is made
				// stopped, and that button starts it. What is left here is
				// whether it comes up along with the program, and nothing else
				// — saving writes the choice without taking a port (ADR-82).
				myui.Checkbox(c, &f.Auto, T("Open it when sshterm starts")).Disabled(locked)
				myui.Text(c, T("Saving only records this: Start opens it now.")).
					FontSize(9).TextColor(t.TextMuted).Shrink(0)
				// One line, so the form still fits the switches above it on a
				// short window: the preview is the last thing read anyway.
				myui.Row(c).Gap(8).AlignItems(myui.Center).Padding(6, 8).Radius(RadiusControl).
					FillWidth().Background(t.Surface).Children(func() {
					myui.Text(c, T("Preview")).FontSize(10).TextColor(t.TextMuted)
					myui.Text(c, tunnelPreview(*f)).FontSize(11).SingleLine()
				})
			})
		})
	})
}

// tunnelStatus is the line above the form: whether the tunnel in front listens,
// where, and the button that starts or stops it. It stays live while the form
// is read-only, since stopping is the way to make the form writable.
func (st *State) tunnelStatus(c *myui.Context, tn Tunnel, locked bool) {
	t := c.Theme()
	note, bad := tunnelNote(tn)
	line := note
	if tn.Running && tn.At != "" {
		line = note + " " + tn.At
	}
	color := t.Text
	switch {
	case bad:
		color = t.Danger
	case !tn.Running:
		color = t.TextMuted
	}
	host, listen := tn.Host, tn.Spec.Listen
	myui.Column(c).Gap(2).Shrink(0).Children(func() {
		myui.Row(c).Gap(8).AlignItems(myui.Center).Shrink(0).Children(func() {
			myui.Text(c, "●").FontSize(10).TextColor(color)
			myui.Text(c, line).FontSize(11).TextColor(color).Grow(1).MinWidth(0).
				SingleLine().Tooltip(tunnelStatusTip(tn, note, locked))
			if tn.Running {
				myui.Button(c, T("Stop")).OnClick(func() {
					st.Act.Do(func() { st.Act.StopTunnel(host, listen) })
				})
				return
			}
			start := myui.Button(c, T("Start"))
			if !tn.Ready {
				start.Disabled(true).Tooltip(T("Fill in where it listens and where it goes before starting it."))
			} else {
				start.OnClick(func() {
					st.Act.Do(func() { st.Act.StartTunnel(host, listen) })
				})
			}
		})
		// What went wrong, in the words the app gave, under the line that says
		// something did: a tooltip is not where a failure belongs when it is
		// the reason the button has to be pressed again (ADR-66).
		if bad && tn.Err != "" {
			myui.Text(c, clip(strings.SplitN(tn.Err, "\n", 2)[0], tunnelErrChars)).
				FontSize(10).TextColor(t.TextMuted).Shrink(0).SingleLine().
				Tooltip(tn.Err)
		}
	})
}

// tunnelErrChars is how much of a failure the line under the status keeps: the
// tooltip has it whole.
const tunnelErrChars = 72

// tunnelStatusTip is what the line above the form says when the pointer rests
// on it: the error itself, or why the form is closed for changes.
func tunnelStatusTip(tn Tunnel, note string, locked bool) string {
	if tn.Err != "" {
		return tn.Err
	}
	if locked {
		return T("It is listening: stop it before you change it.")
	}
	return note
}

// tunnelFooterHint is what the form has that the buttons would write, in the
// one line above them: the buttons themselves are the answer.
func (st *State) tunnelFooterHint() (string, bool) {
	tn, picked := st.pickedTunnel()
	if !picked {
		return T("Nothing picked: OK or Cancel closes this box, and + makes a tunnel."), false
	}
	if tn.Running {
		return T("It is listening: stop it before you change it."), false
	}
	if !tn.Spec.Same(ForwardOf(st.TunnelForm)) {
		return T("Changed: Apply keeps it, OK keeps it and closes, Cancel drops it."), true
	}
	return T("Nothing changed yet."), false
}

// tunnelFormHint is the line above the form with no tunnel picked: how one is
// made, or — when no host can carry one — that none can, which is the whole of
// why the "+" beside the list is out of reach.
func tunnelFormHint(carrier bool) string {
	if !carrier {
		return T("Save a host first: a tunnel is carried by one.")
	}
	return T("Press + to make a tunnel: it goes in the list, and this form edits it.")
}

// tunnelFieldsRoom is how tall each side of the window may grow, in the window
// the frame is drawn in — the tunnel window's own height, not the session's:
// the strip between the sides and what is under them are paid for here (the
// title bar is the desktop's and takes nothing from the page, ADR-73).
func (st *State) tunnelFieldsRoom(c *myui.Context) float32 {
	_, h := c.Size()
	chrome := float32(2*tunnelPad + 3*tunnelGap + tunnelHintH + tunnelFooterH)
	if room := h - chrome; room > 120 {
		return room
	}
	return 120
}

// hasTunnelCarrier is whether any host in the window can carry a tunnel. With
// none, "+" has nothing to put a tunnel on, and the form says so rather than
// taking a press that could only end in an error.
func (st *State) hasTunnelCarrier() bool {
	for _, h := range st.Hosts {
		if h.IsSSH() {
			return true
		}
	}
	return false
}

// tunnelHostField is the pick of the host that carries the tunnel: only the
// ones that can, since a tunnel runs inside an SSH connection.
func (st *State) tunnelHostField(c *myui.Context, f *TunnelForm) {
	t := c.Theme()
	labels, ids := []string{}, []string{}
	sel := ""
	for _, h := range st.Hosts {
		if !h.IsSSH() {
			continue
		}
		labels = append(labels, h.Label())
		ids = append(ids, h.ID())
		if h.ID() == f.Host {
			sel = h.Label()
		}
	}
	if len(labels) == 0 {
		myui.Text(c, T("Save a host first: a tunnel is carried by one.")).FontSize(11).TextColor(t.TextMuted)
		return
	}
	if sel == "" {
		// Nothing chosen yet: the first host is the one it will be, which is
		// what the select shows.
		sel, f.Host = labels[0], ids[0]
	}
	if myui.Select(c, &sel, labels).Grow(1).Changed() {
		for i, label := range labels {
			if label == sel {
				f.Host = ids[i]
			}
		}
	}
}
