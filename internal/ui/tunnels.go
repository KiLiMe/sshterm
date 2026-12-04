// network.go is the panel's network view: the tunnels the saved hosts keep,
// where each one listens and what it carries a connection to, and whether it
// is open now.
package ui

import (
	"fmt"
	"strings"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// Tunnel is one tunnel as the tunnel list shows it: the spec its host keeps,
// and the fact of it, which is not the same thing. The app fills these in
// every frame, so a tunnel that stopped listening says so on the next one.
type Tunnel struct {
	// Host is the id of the host that carries the tunnel, and HostName what
	// the list groups by. A tunnel runs on a link of its own, made for it.
	Host     string
	HostName string
	// Linked says the host's link is up, which is what a tunnel needs to be
	// started by hand: a tunnel opens a link of its own otherwise.
	Linked bool
	Spec   store.Forward
	// Running says it listens now; Code and Err say why it does not, in the
	// tunnel's own words. Failed counts the connections it could not carry.
	Running bool
	// At is where it listens now, which is the spec's Listen unless the port
	// was 0 and the system picked one: the row shows it, so a tunnel on a port
	// nobody chose says which it got. It is empty when the tunnel is off.
	At     string
	Code   string
	Err    string
	Failed int64
	// Missing is what the tunnel still lacks before it can listen, in the words
	// the row shows it in: empty when it lacks nothing.
	Missing string
	// Ready says the tunnel has what it takes to listen: a port, and a place
	// to reach. One that is still being made is kept all the same, and the
	// row says what it lacks instead of naming addresses it does not have.
	Ready bool
}

// TunnelOrig is the tunnel an open box edits: the host that keeps it and the
// address it listened on, which is how the list and the app name a tunnel. The
// form itself cannot say which one it was, since its own fields may already
// have been changed.
type TunnelOrig struct {
	Host   string
	Listen string
}

// TunnelForm is the box that makes a tunnel, as text: a port is a number only
// once the tunnel is made, and until then the preview says "?" about it.
type TunnelForm struct {
	// Host is the id of the host that carries it, Name what it is called,
	// and Kind "local", "remote" or "socks".
	Host string
	Name string
	Kind string
	// Bind is the address the tunnel listens on: this machine only, or every
	// interface. Port is the port it listens on there.
	Bind string
	Port string
	// ToHost and ToPort are where each connection is carried, for the kinds
	// that carry one somewhere.
	ToHost string
	ToPort string
	// Auto opens it along with its session. A tunnel is made off: taking a
	// port is something the user asks for, not something a connection does.
	Auto bool
}

// kindOption is one kind a tunnel can be: the label the box shows, what the
// form keeps, and the one line that says what the kind does. The words alone
// name the side that listens and nothing else, so each card says it.
type kindOption struct{ label, kind, note string }

// tunnelKinds are the kinds the box offers, in the order it lists them.
var tunnelKinds = []kindOption{
	{"Local port", "local", "Listens here, reaches there"},
	{"Remote port", "remote", "Listens there, reaches here"},
	{"SOCKS5 proxy", "socks", "A proxy here, through there"},
}

// tunnelPickList is the list the window shows on the left: the tunnels of
// every saved host, grouped by the host that carries them. A row picks the
// tunnel the form beside it edits, and the form says what picking it means.
func (st *State) tunnelPickList(c *myui.Context) {
	t := c.Theme()
	if len(st.Tunnels) == 0 {
		myui.Column(c).FillWidth().Grow(1).Center().Gap(6).Padding(16).Children(func() {
			myui.Text(c, T("No tunnels yet.")).FontSize(12).TextColor(t.TextMuted)
			myui.Text(c, T("A tunnel listens on one side and carries each connection to the other.")).
				FontSize(10).TextColor(t.TextMuted)
		})
		return
	}
	myui.Scroll(c).Grow(1).FillWidth().Children(func() {
		myui.Column(c).Gap(1).Padding(6).Children(func() {
			group := ""
			for i := range st.Tunnels {
				tn := st.Tunnels[i]
				if tn.HostName != group {
					group = tn.HostName
					myui.Text(c, strings.ToUpper(group)).FontSize(10).TextColor(t.TextMuted).
						Padding(6, 6, 4, 6).SingleLine()
				}
				st.tunnelPickRow(c, tn)
			}
		})
	})
}

// pickedTunnel is the tunnel the form edits, as the app last said it was. A
// form with nothing picked has none: it is a tunnel that is not made yet.
func (st *State) pickedTunnel() (Tunnel, bool) {
	from := st.TunnelFrom
	if from == nil {
		return Tunnel{}, false
	}
	for _, tn := range st.Tunnels {
		if tn.Host == from.Host && tn.Spec.Listen == from.Listen {
			return tn, true
		}
	}
	return Tunnel{}, false
}

// tunnelPlace is where a tunnel sits among its host's own, and how many that
// host keeps: the arrows under the list move it up and down in that run, which
// is the order the host opens them in when it connects.
func (st *State) tunnelPlace(tn Tunnel) (at, count int) {
	at = -1
	for i := range st.Tunnels {
		if st.Tunnels[i].Host != tn.Host {
			continue
		}
		if st.Tunnels[i].Spec.Listen == tn.Spec.Listen {
			at = count
		}
		count++
	}
	return at, count
}

// tunnelPickRow is one tunnel in the list: what it is called and the device it
// is on, then whether it listens and where, or the reason it did not. The glyph
// on the right is how a tunnel is started and stopped without touching the
// form, which is what has to happen first: a tunnel that listens cannot be
// changed.
func (st *State) tunnelPickRow(c *myui.Context, tn Tunnel) {
	t := c.Theme()
	note, bad := tunnelNote(tn)
	color, detail := t.Text, t.TextMuted
	if bad {
		color, detail = t.Danger, t.Danger
	} else if !tn.Running {
		color = t.TextMuted
	}
	// A tunnel that failed says why in place of where it would listen: the
	// address is not the news, and a row holds one line of it.
	line := note + " · " + tunnelAddress(tn)
	if bad {
		line = note
	}
	// One that is still being made says what it lacks instead: its addresses
	// are the missing part, so writing them would only say nothing twice.
	if !tn.Ready {
		line, detail = tn.Missing, t.TextMuted
	}
	host, listen := tn.Host, tn.Spec.Listen
	picked := st.TunnelFrom != nil && st.TunnelFrom.Host == host && st.TunnelFrom.Listen == listen
	row := listRow(c, "tunnel-pick:"+host+":"+listen, 40, picked, func() {
		ic := iconRoute
		if tn.Running {
			ic = iconRouteOn
		}
		myui.Icon(c, ic.svg).Size(13, 13).TextColor(color)
		myui.Column(c).Gap(1).Grow(1).MinWidth(0).Children(func() {
			// A tunnel nobody has named goes by its address, which is what
			// tells two of them apart: five rows called "New tunnel" do not.
			name := tn.Spec.Name
			if strings.TrimSpace(name) == "" {
				name = tn.Spec.Listen
			}
			myui.Text(c, clip(name, tunnelNameChars)).FontSize(12).
				TextColor(color).SingleLine().Shrink(1).Tooltip(tn.Spec.Title())
			myui.Text(c, line).FontSize(10).TextColor(detail).
				SingleLine().MinWidth(0).Tooltip(tunnelTip(tn, note) + " · " + tunnelKind(tn) + " · " + tunnelWhere(tn))
		})
		glyph, label := "▶", T("Start")
		if tn.Running {
			glyph, label = "■", T("Stop")
		}
		// The glyph is a control, not a mark: it carries padding so that the
		// whole of a finger's width starts or stops the tunnel.
		start := myui.Text(c, glyph).FontSize(12).Padding(6, 8).TextColor(t.TextMuted).Tooltip(label)
		if !tn.Ready && !tn.Running {
			// Nothing to start: half a tunnel binds an address it does not
			// have, so the glyph says what it wants before it is pressed.
			start.Disabled(true).Tooltip(T("Fill in where it listens and where it goes before starting it."))
		} else {
			start.Cursor(myui.CursorPointer).OnClick(func() {
				st.Act.Do(func() {
					if tn.Running {
						st.Act.StopTunnel(host, listen)
						return
					}
					st.Act.StartTunnel(host, listen)
				})
			})
		}
	})
	// Picking a tunnel that is already picked keeps what is typed in it: the
	// list is a switch between tunnels, not a reset of the one in front.
	if row.Clicked() && !picked {
		st.Act.Do(func() { st.Act.EditTunnel(host, listen) })
	}
	row.ContextMenu(func(m *myui.Menu) {
		if m.Item(T("Copy address")).Chosen() {
			c.WriteClipboard(tn.Spec.Listen)
		}
	})
}

// tunnelAddress is what a row says under the name: the addresses it carries
// between, cut to the room a row has — a row cannot wrap, and a long host name
// would otherwise push them off it. What kind of tunnel it is lives in the
// tooltip beside the whole pair: the addresses are what tells two apart.
func tunnelAddress(tn Tunnel) string { return clip(tunnelWhere(tn), tunnelLineChars) }

// tunnelWhere is those addresses whole: where it listens now when it listens,
// since a port the system picked is only known then, and what it asks for when
// it does not, with 0 written as the word the row can show.
func tunnelWhere(tn Tunnel) string {
	spec := tn.Spec
	switch {
	case tn.Running && tn.At != "":
		spec.Listen = tn.At
	case strings.HasSuffix(spec.Listen, ":0"):
		spec.Listen = strings.TrimSuffix(spec.Listen, ":0") + ":" + T("any")
	}
	if spec.To == "" && !spec.SOCKS {
		// Nowhere yet: the address it listens on is all there is to say, and
		// an arrow pointing at nothing says less.
		return spec.Listen
	}
	return spec.Label()
}

// tunnelKind is the kind of tunnel, as the box that made it names it.
func tunnelKind(tn Tunnel) string {
	switch {
	case tn.Spec.SOCKS:
		return T("SOCKS5 proxy")
	case tn.Spec.Remote:
		return T("Remote port")
	}
	return T("Local port")
}

// tunnelLineChars is how much of the addresses a row shows: about a 320 DIP
// dock's worth at 10pt, which is what the panel gives a row.
const tunnelLineChars = 40

// tunnelNameChars is how much of a tunnel's name a row shows before it is cut:
// the state and the tag beside it need the rest of the line.
const tunnelNameChars = 22

// clip cuts s to n characters, ending it with an ellipsis when it had to, so
// that what a row draws fits the room it has.
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// tunnelTip is what a row says when the pointer rests on its state: the error
// itself, which the row has no room for.
func tunnelTip(tn Tunnel, note string) string {
	if tn.Err != "" {
		return tn.Err
	}
	if tn.Failed > 0 {
		return fmt.Sprintf(T("%d connections could not be carried"), int(tn.Failed))
	}
	return note
}

// tunnelNote is what a row says about its tunnel, and whether that is a
// failure: the words of the code when the app gave one.
func tunnelNote(tn Tunnel) (string, bool) {
	switch {
	case tn.Code != "":
		return tunnelCode(tn.Code), true
	case tn.Running:
		return T("Listening"), false
	}
	return T("Stopped"), false
}

// tunnelCode says what a failure of a tunnel means, in the row's words: the
// code is the app's, and the error itself is the tooltip.
func tunnelCode(code string) string {
	switch code {
	case "E_PORT_IN_USE":
		return T("Port already taken")
	case "E_LISTEN_DENIED":
		return T("The port could not be opened")
	case "E_FORWARD_DENIED":
		return T("The server refused it")
	case "E_TARGET_UNREACHABLE":
		return T("The other side is not reachable")
	case "E_NO_LINK":
		return T("No connection to the host")
	case "E_NO_CREDS":
		return T("No key or password for this host")
	}
	return code
}
