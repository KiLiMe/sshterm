package app

// tunnelform.go: the form that makes and edits a tunnel.
// OpenTunnelForm, NewTunnel, EditTunnel and the window's one button —
// CloseTunnelForm — are its doors, and saveTunnel is what writes it; formOf
// turns a stored tunnel into its fields, tunnelSpec turns the fields back with
// the ports read as numbers, and splitAddr, port, listenPort and portFrom are
// those reads.
// Save only writes the store: starting a tunnel is the buttons' doing
// (tunnelstart.go), and a tunnel that opens by itself does so when the program
// starts (openAutoTunnels, ADR-34/54/82).

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// OpenTunnelForm shows the window that keeps the tunnels with nothing picked:
// the title bar's button, the menu and Ctrl+T. A tunnel is made with "+" and it
// exists from the moment it is made (ADR-56), so this does not make one.
func (a *App) OpenTunnelForm() {
	// A window that is already up keeps what is typed in it: the button that
	// raises it is not a way to throw that away (ADR-53).
	if a.TunnelsOpen {
		a.Invalidate()
		return
	}
	a.TunnelForm, a.TunnelFrom, a.TunnelErr = ui.TunnelForm{}, nil, ""
	a.showTunnels()
}

// NewTunnel puts a tunnel on its host, and picks it: a new tunnel is one the
// list shows and the form edits, not one that lives in the form until it is
// closed — that one was invisible, and vanishing with the window was the only
// thing it could do.
func (a *App) NewTunnel() {
	// The form in front goes to the store before another one takes its place:
	// one button closes the window, so a row switch is where a change is kept
	// (ADR-84).
	if err := a.saveTunnelIfChanged(); err != nil {
		a.TunnelErr = err.Error()
		a.showTunnels()
		return
	}
	host, ok := a.tunnelHost()
	if !ok {
		a.showTunnelErr(i18n.T("Save a host first: a tunnel is carried by one."))
		return
	}
	i, err := a.hostAt(host)
	if err != nil {
		a.showTunnelErr(err.Error())
		return
	}
	a.keepTunnel(a.blankTunnel(i))
}

// blankTunnel is a tunnel nothing has been typed into: it exists so the form has
// something to fill in, and it is kept as it is, since a tunnel can be made
// before it is finished. Only the address is chosen for it — the first free
// port on this machine — because the address is how a host tells its tunnels
// apart, and two blank rows on one address would be one row.
func (a *App) blankTunnel(i int) ui.TunnelForm {
	f := ui.TunnelForm{Host: a.Hosts[i].ID(), Kind: "local", Bind: "127.0.0.1"}
	_, f.Port = splitAddr(a.freeListen(i, f.Bind, tunnelPortBase))
	return f
}

// keepTunnel writes a tunnel the window just made, and puts the form on it: the
// row the user sees is the tunnel the form edits. Nothing is opened, since a
// tunnel that nobody asked to open is stopped.
func (a *App) keepTunnel(f ui.TunnelForm) {
	host, spec, err := tunnelSpec(f)
	if err != nil {
		a.showTunnelErr(err.Error())
		return
	}
	i, err := a.hostAt(host)
	if err != nil {
		a.showTunnelErr(err.Error())
		return
	}
	before := a.Hosts[i].Forwards
	a.Hosts[i].Forwards = append(append([]store.Forward{}, before...), spec)
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		a.Hosts[i].Forwards = before
		a.showTunnelErr(fmt.Sprintf("%v", err))
		return
	}
	a.TunnelForm, a.TunnelErr = formOf(spec), ""
	a.TunnelForm.Host = host
	a.TunnelFrom = &ui.TunnelOrig{Host: host, Listen: spec.Listen}
	a.showTunnels()
}

// showTunnelErr says why in the window, and raises it if it was not up: a "+"
// that cannot do its work says so where the work was asked for.
func (a *App) showTunnelErr(msg string) {
	a.TunnelErr = msg
	a.showTunnels()
}

// EditTunnel fills the window's form with a tunnel the host already keeps, so a
// tunnel made once can be made again with one field changed. A tunnel that
// listens is shown as it is and cannot be written back: the form is read-only
// while it runs, since the port it holds is its own until it is stopped.
func (a *App) EditTunnel(host, listen string) {
	// Another row is another tunnel to edit, and what the form says is written
	// first: the window has one button, so the row switch is where a change is
	// kept, not a press that throws it away (ADR-84).
	if err := a.saveTunnelIfChanged(); err != nil {
		a.TunnelErr = err.Error()
		a.showTunnels()
		return
	}
	i, err := a.hostAt(host)
	if err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	for _, spec := range a.Hosts[i].Forwards {
		if spec.Listen != listen {
			continue
		}
		a.TunnelForm = formOf(spec)
		a.TunnelForm.Host = host
		a.TunnelFrom = &ui.TunnelOrig{Host: host, Listen: listen}
		a.TunnelErr = ""
		a.showTunnels()
		return
	}
}

// CloseTunnelForm is the window's one button: it keeps what the form says, then
// puts the window away, since the form only ever holds a tunnel the list has.
//
// A tunnel that is listening cannot be written — the port it holds is its own
// until it stops — and one that cannot be written keeps the window open on the
// reason, so a change is never lost without a word (ADR-84).
func (a *App) CloseTunnelForm() {
	if err := a.saveTunnelIfChanged(); err != nil {
		// The window is raised as well as kept: the close may have come from a
		// menu or a button that shut it already.
		a.TunnelErr = err.Error()
		a.showTunnels()
		return
	}
	a.hideTunnels()
}

// saveTunnelIfChanged writes what the form says when it says something the
// store does not, and reports why it could not. A row switch, a copy, a delete
// and the window's one button all ask it first: the form is written, not
// thrown away (ADR-84).
func (a *App) saveTunnelIfChanged() error {
	if !a.tunnelFormChanged() {
		return nil
	}
	return a.saveTunnel()
}

// saveTunnel keeps what the form says on the host it names. It does not open
// anything: the switch at the end of the form is read when the program starts,
// and Start is what takes a port now (ADR-82). It says why it could not, in the
// words the window shows under the form.
func (a *App) saveTunnel() error {
	host, spec, err := tunnelSpec(a.TunnelForm)
	if err != nil {
		return err
	}
	i, err := a.hostAt(host)
	if err != nil {
		return err
	}
	from := a.TunnelFrom
	if from != nil {
		// The form is read-only while a tunnel listens, so this can only
		// be a window left open across a start from the list: what it says
		// is the tunnel that is running, and it is right.
		if f := a.runOfOrNil(from.Host).forwardOn(from.Listen); f != nil && f.ln != nil && f.err == nil {
			return errors.New(i18n.T("Stop the tunnel before changing it."))
		}
	}
	for _, f := range a.Hosts[i].Forwards {
		if f.Listen == spec.Listen && (from == nil || from.Host != host || from.Listen != spec.Listen) {
			return errors.New(i18n.T("This host already has a tunnel on that address."))
		}
	}
	// What the hosts keep is written down before it is changed: a write that
	// fails puts it back, or saving again would append the tunnel a second
	// time beside the one the first attempt left in memory.
	saved := a.forwardsOfAll()
	// An edited tunnel that stays on its host is written where it stands, so
	// the order the host opens its tunnels in does not change under the user.
	// One that moved is written on the host it moved to, and the row it came
	// from goes.
	written := false
	if from != nil && from.Host == host {
		for j := range a.Hosts[i].Forwards {
			if a.Hosts[i].Forwards[j].Listen == from.Listen {
				a.Hosts[i].Forwards[j] = spec
				written = true
				break
			}
		}
	}
	if !written {
		if from != nil {
			j, err := a.hostAt(from.Host)
			if err != nil {
				return err
			}
			a.Hosts[j].Forwards = dropForward(a.Hosts[j].Forwards, from.Listen)
		}
		a.Hosts[i].Forwards = append(a.Hosts[i].Forwards, spec)
	}
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		a.restoreForwards(saved)
		return fmt.Errorf("%v", err)
	}
	// The form now edits the tunnel it just wrote, wherever that is: a save
	// before picking another row leaves the window naming the row it changed.
	// Nothing is started here: taking a port is a button's doing (ADR-82).
	a.TunnelFrom = &ui.TunnelOrig{Host: host, Listen: spec.Listen}
	return nil
}

// tunnelFormChanged is whether the form says something the tunnel it edits does
// not: the name, the addresses, the kind, or whether it opens by itself.
func (a *App) tunnelFormChanged() bool {
	from := a.TunnelFrom
	if from == nil {
		return false
	}
	i, err := a.hostAt(from.Host)
	if err != nil {
		return false
	}
	want := ui.ForwardOf(a.TunnelForm)
	for _, spec := range a.Hosts[i].Forwards {
		if spec.Listen == from.Listen {
			return !spec.Same(want)
		}
	}
	return false
}

// forwardsOfAll is every host's tunnels as they stand, for a write that may
// fail: the lists are copied, since a rollback must put back the slices the
// hosts had, not their contents at the time it is asked.
func (a *App) forwardsOfAll() [][]store.Forward {
	all := make([][]store.Forward, len(a.Hosts))
	for i, h := range a.Hosts {
		all[i] = append([]store.Forward(nil), h.Forwards...)
	}
	return all
}

// restoreForwards puts the tunnels back as forwardsOfAll found them.
func (a *App) restoreForwards(all [][]store.Forward) {
	for i := range a.Hosts {
		if i < len(all) {
			a.Hosts[i].Forwards = all[i]
		}
	}
}

// formOf is the box's text for a tunnel the store keeps, so that a tunnel made
// once can be made again with one field changed: the addresses go back to the
// two halves each field takes, and the kind is read off the two flags. The host
// is not the store's to say here, and the caller fills it in.
func formOf(spec store.Forward) ui.TunnelForm {
	bind, lport := splitAddr(spec.Listen)
	toHost, toPort := splitAddr(spec.To)
	f := ui.TunnelForm{
		Name:   spec.Name,
		Kind:   "local",
		Bind:   bind,
		Port:   lport,
		ToHost: toHost,
		ToPort: toPort,
		Auto:   spec.Opens(),
	}
	switch {
	case spec.SOCKS:
		f.Kind, f.ToHost, f.ToPort = "socks", "", ""
	case spec.Remote:
		f.Kind = "remote"
	}
	return f
}

// splitAddr is an address of the store as the two halves a field takes. The
// last colon splits it, because an address with colons of its own, an IPv6 one,
// has them in front of the port.
func splitAddr(addr string) (string, string) {
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return addr, ""
	}
	return addr[:i], addr[i+1:]
}

// tunnelSpec is the host and the tunnel the form describes, once its ports are
// numbers: the box has text, and a port that is not a number is refused here,
// in the words the box shows.
func tunnelSpec(f ui.TunnelForm) (string, store.Forward, error) {
	spec := ui.ForwardOf(f)
	if f.Host == "" {
		return "", spec, errors.New(i18n.T("Pick the host that carries the tunnel."))
	}
	// What nobody has typed yet is kept as it is: a tunnel can be made before
	// it is finished. What was typed and is wrong is refused, since keeping it
	// would only make a tunnel that cannot be what it says.
	if p := strings.TrimSpace(f.Port); p != "" {
		if _, err := listenPort(p); err != nil {
			return "", spec, errors.New(i18n.T("The listen port must be a number from 0 to 65535, 0 for one the system picks."))
		}
	}
	if f.Kind != "socks" {
		if p := strings.TrimSpace(f.ToPort); p != "" {
			if _, err := port(p); err != nil {
				return "", spec, errors.New(i18n.T("The target port must be a number from 1 to 65535."))
			}
			if strings.TrimSpace(f.ToHost) == "" {
				return "", spec, errors.New(i18n.T("The target address is missing."))
			}
		}
	}
	return f.Host, spec, nil
}

// port reads a port the form holds as text: a target one, which is 1 to 65535.
func port(s string) (int, error) { return portFrom(s, 1) }

// listenPort reads the port a tunnel listens on, which may be 0: that asks the
// system for one nobody has, and the tunnel says which it got once it listens.
func listenPort(s string) (int, error) { return portFrom(s, 0) }

func portFrom(s string, low int) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, err
	}
	if n < low || n > 65535 {
		return 0, fmt.Errorf("port %d is out of range", n)
	}
	return n, nil
}
