package app

// tunnelstart.go: starting and stopping one tunnel.
// StartTunnel borrows a link of the host's own when it has no tab open, StopTunnel
// gives the address back, freeListen finds the next address that is not taken, and
// readyForward says whether a tunnel has what it takes to listen. Nothing here
// starts a tunnel that was merely saved: that was the "open now" switch ADR-54
// deleted, and starting is only ever a button (ADR-82).
// tunnelrun.go is what a running tunnel is (the forwarder and what it holds
// open); this file is the pair of buttons that begin and end one.

import (
	"fmt"
	"log"
	"strings"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// freeListen is an address the host does not keep yet, as close as it can be to
// the one asked for: a copy is made to be changed, but it has to be a tunnel
// the moment it is saved.
func (a *App) freeListen(i int, bind string, port int) string {
	taken := make(map[string]bool, len(a.Hosts[i].Forwards))
	for _, f := range a.Hosts[i].Forwards {
		taken[f.Listen] = true
	}
	if port < 1 {
		port = 1024
	}
	for n := 0; n < 65536; n++ {
		addr := fmt.Sprintf("%s:%d", bind, (port-1+n)%65536+1)
		if !taken[addr] {
			return addr
		}
	}
	return fmt.Sprintf("%s:%d", bind, port)
}

// readyForward says whether a tunnel has what it takes to listen: an address to
// listen on and, unless it is a proxy, a place to reach. A tunnel that is not
// ready is kept all the same — the list holds one that is still being made, and
// starting it would only bind an address it does not have yet.
func readyForward(f store.Forward) bool { return missingForward(f) == "" }

// missingForward is what a tunnel still lacks before it can listen, in the words
// the list and the form say it in: empty when it lacks nothing. The form checks
// its own text before this, so what is left here is the half-made tunnel that was
// kept on purpose.
func missingForward(f store.Forward) string {
	if _, port := splitAddr(f.Listen); strings.TrimSpace(port) == "" {
		return i18n.T("Needs a listen port")
	}
	if f.SOCKS {
		return ""
	}
	host, port := splitAddr(f.To)
	if strings.TrimSpace(host) == "" {
		return i18n.T("Needs a target address")
	}
	if strings.TrimSpace(port) == "" {
		return i18n.T("Needs a target port")
	}
	return ""
}

// StartTunnel opens a tunnel the host keeps but which does not run now, on the
// link its own tunnels borrow: a host with no tab open gets one made for it,
// which is what lets a tunnel be opened without a terminal.
func (a *App) StartTunnel(host, listen string) {
	i, err := a.hostAt(host)
	if err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	want := a.forwardAt(i, listen)
	if want == nil {
		return
	}
	if !readyForward(*want) {
		a.TunnelErr = i18n.T("Fill in where it listens and where it goes before starting it.")
		a.Invalidate()
		return
	}
	a.startTunnelOn(host, *want, tunnelAsk{asked: true})
	a.Invalidate()
}

// StartTunnelWith opens a tunnel with the password just typed into the card
// that asked for one: a host with no key and no kept password cannot dial, and
// the tunnel is the one thing that asks without a tab (ADR-66). The password
// is used for this dial only; keeping it is the card's own checkbox.
func (a *App) StartTunnelWith(host, listen, password string) {
	i, err := a.hostAt(host)
	if err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	want := a.forwardAt(i, listen)
	if want == nil {
		return
	}
	if !readyForward(*want) {
		a.TunnelErr = i18n.T("Fill in where it listens and where it goes before starting it.")
		a.Invalidate()
		return
	}
	a.startTunnelOn(host, *want, tunnelAsk{asked: true, secret: password})
	a.Invalidate()
}

// askTunnelPassword asks for the password a tunnel's link needs, in the card a
// tab would ask it in: the answer starts that tunnel instead of opening a tab.
func (a *App) askTunnelPassword(host, listen string) {
	i, err := a.hostAt(host)
	if err != nil {
		return
	}
	h := a.Hosts[i]
	a.Ask = &ui.Ask{
		Host:         h,
		Addr:         sshConfig(sshConfigOf(h, "", a.Insecure)).addr(),
		TunnelListen: listen,
	}
	a.Invalidate()
}

// StopTunnel closes a tunnel that runs now and keeps it on its host, so it can
// be started again without being made again. The link goes with the last tunnel
// that borrows it.
func (a *App) StopTunnel(host, listen string) {
	a.stopTunnelOn(host, listen)
	a.Invalidate()
}

// StartAllTunnels starts every tunnel of every saved host that has what it
// takes to listen, and leaves the rest alone: a tunnel that is still being made
// has no address to take. It asks no question — a host with nothing to log in
// with says so on its rows, and its own Start is where the password is asked
// (ADR-66/83).
func (a *App) StartAllTunnels() {
	for i := range a.Hosts {
		id := a.Hosts[i].ID()
		for _, spec := range a.Hosts[i].Forwards {
			if !readyForward(spec) {
				continue
			}
			a.startTunnelOn(id, spec, tunnelAsk{})
		}
	}
	a.Invalidate()
}

// StopAllTunnels stops every tunnel that listens or waits for its link, and
// gives each host's link back with its last tunnel (ADR-83).
func (a *App) StopAllTunnels() {
	for host := range a.runs {
		r := a.runOfOrNil(host)
		if r == nil {
			continue
		}
		listen := make([]string, 0, len(r.forwards)+len(r.wanted))
		for _, f := range r.forwards {
			listen = append(listen, f.spec.Listen)
		}
		for _, spec := range r.wanted {
			listen = append(listen, spec.Listen)
		}
		for _, l := range listen {
			a.stopTunnelOn(host, l)
		}
	}
	a.Invalidate()
}

// forwardAt is the tunnel a host keeps on an address, which is how the list and
// the app name one: the pointer is into the host's own list, so writing to it
// changes what is saved.
func (a *App) forwardAt(i int, listen string) *store.Forward {
	for j := range a.Hosts[i].Forwards {
		if a.Hosts[i].Forwards[j].Listen == listen {
			return &a.Hosts[i].Forwards[j]
		}
	}
	return nil
}

// dropForward is the tunnels a host keeps without the one on that address: the
// address is how a tunnel is named, so it is how one is taken out.
func dropForward(list []store.Forward, listen string) []store.Forward {
	kept := make([]store.Forward, 0, len(list))
	for _, f := range list {
		if f.Listen != listen {
			kept = append(kept, f)
		}
	}
	return kept
}
