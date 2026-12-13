// tunnelrun.go is the tunnels' side of the connections they borrow: which
// tunnels of a host run now, which were asked for while its link was being
// made, and what closing them leaves behind.
//
// A tunnel does not own a connection: it borrows the link of its host while it
// needs one (link.go) and gives it back when it stops. That is what lets a
// tunnel be opened on a host with no tab, and outlive the tab it was made from.
package app

import (
	"log"
	"time"

	"sshterm/internal/store"
)

// running is the tunnels of one host as they run now: the map that keeps them
// is keyed by the host's id, which is how they are asked for.
type running struct {
	// forwards are the tunnels that took their port, by the address each
	// listens on: one tunnel per address, as the host's own list keeps them.
	forwards []*forwarder
	// wanted are the tunnels asked for while the link was being made, which
	// open as soon as it is up.
	wanted []store.Forward
}

// forwardOn is the tunnel that runs on an address, or nil when none does. The
// tunnel list asks it of hosts that run nothing as well, hence the nil.
func (r *running) forwardOn(listen string) *forwarder {
	if r == nil {
		return nil
	}
	for _, f := range r.forwards {
		if f.spec.Listen == listen {
			return f
		}
	}
	return nil
}

// runOf is the tunnels of a host, made empty when it had none. UI thread only.
func (a *App) runOf(id string) *running {
	if a.runs == nil {
		a.runs = map[string]*running{}
	}
	if r := a.runs[id]; r != nil {
		return r
	}
	r := &running{}
	a.runs[id] = r
	return r
}

// runOfOrNil is the tunnels of a host, or nil when it runs none: the tunnel
// list asks this of every host every frame.
func (a *App) runOfOrNil(id string) *running { return a.runs[id] }

// tunnelAsk is how a tunnel was asked for: by its own button or a question
// (asked), and with a password just given to dial with, when one was.
type tunnelAsk struct {
	asked  bool
	secret string
}

// startTunnelOn opens a tunnel on the link its host's tunnels borrow, dialing
// that link when it is not up. The forwarder it returns says why when the port
// could not be taken; while the dial is in flight the tunnel is only asked for,
// and it opens when the client arrives.
//
// A tunnel that failed to take its port left a forwarder with no listener: it
// is not one that runs, so it is dropped and the try happens again — the row's
// Start and the window's Start all both mean "try now", not "try once".
func (a *App) startTunnelOn(id string, spec store.Forward, ask tunnelAsk) *forwarder {
	r := a.runOf(id)
	if f := r.forwardOn(spec.Listen); f != nil {
		if f.ln != nil {
			return f
		}
		r.forwards = dropForwarder(r.forwards, spec.Listen)
	}
	if l := a.linkOf(id); l != nil && l.client != nil {
		return a.openOn(r, l, spec)
	}
	if !containsForward(r.wanted, spec.Listen) {
		r.wanted = append(r.wanted, spec)
	}
	a.borrowLinkWith(id, ask.secret, func(l *link, err error) {
		if a.runs[id] != r {
			// The host stopped running tunnels while the link was being made:
			// nothing is waiting for it any more.
			return
		}
		a.answeredTunnel(id, spec.Listen)
		if err != nil {
			// The link could not be made: what waited for it stays asked for,
			// and the list says why on the row of each.
			r.wanted = nil
			if ask.asked && linkCode(err) == codeNoCreds {
				// The host has nothing to log in with, which is the one
				// failure a question can mend: a password typed here opens
				// the tunnel (ADR-66).
				a.askTunnelPassword(id, spec.Listen)
			}
			return
		}
		a.openWanted(r, l)
	})
	return nil
}

// openWanted opens the tunnels that waited for a link, in the order they were
// asked for.
func (a *App) openWanted(r *running, l *link) {
	wanted := r.wanted
	r.wanted = nil
	for _, spec := range wanted {
		a.openOn(r, l, spec)
	}
}

// openOn starts a tunnel on a link that is up, and reports the one it made.
func (a *App) openOn(r *running, l *link, spec store.Forward) *forwarder {
	if f := r.forwardOn(spec.Listen); f != nil {
		if f.ln != nil {
			return f
		}
		r.forwards = dropForwarder(r.forwards, spec.Listen)
	}
	f := &forwarder{spec: spec, since: time.Now()}
	r.forwards = append(r.forwards, f)
	ln, err := openForward(l.client, spec)
	if err != nil {
		f.code = listenCode(err)
		log.Printf("tunnel %s: %v", spec.Listen, err)
		return f
	}
	f.ln = ln
	go f.serve(l.client)
	return f
}

// stopTunnelOn closes one tunnel of a host, and lets the link go when nothing
// borrows it any more: a connection kept open for no tunnel is a session the
// server counts and nothing uses.
func (a *App) stopTunnelOn(host, listen string) bool {
	r := a.runOfOrNil(host)
	if r == nil {
		return false
	}
	stopped := false
	kept := make([]*forwarder, 0, len(r.forwards))
	for _, f := range r.forwards {
		if f.spec.Listen == listen {
			f.close()
			stopped = true
			continue
		}
		kept = append(kept, f)
	}
	r.forwards = kept
	r.wanted = dropForward(r.wanted, listen)
	if len(r.forwards) == 0 && len(r.wanted) == 0 {
		delete(a.runs, host)
		if l := a.linkOf(host); l != nil {
			a.closeLink(l)
		}
	}
	return stopped
}

// closeTunnels stops every tunnel of a host, for when the host goes: its link
// is the host's own, and the caller lets that go.
func (a *App) closeTunnels(host string) {
	r := a.runOfOrNil(host)
	if r == nil {
		return
	}
	for _, f := range r.forwards {
		f.close()
	}
	delete(a.runs, host)
}

// closeRuns stops every tunnel of every host and forgets them.
func (a *App) closeRuns() {
	for host := range a.runs {
		a.closeTunnels(host)
	}
	a.runs = nil
}

// openAutoTunnels starts the tunnels whose hosts ask for them at startup: it
// is the one thing that makes a tunnel outlive the run that made it, and what
// a runtime that keeps its forwards is for.
func (a *App) openAutoTunnels() {
	for i := range a.Hosts {
		id := a.Hosts[i].ID()
		for _, spec := range a.Hosts[i].Forwards {
			if !spec.Opens() || !usableForward(spec) {
				continue
			}
			a.startTunnelOn(id, spec, tunnelAsk{})
		}
	}
}

// usableForward says whether a saved tunnel can be started at all: a listen
// address and something to reach, or the proxy that reaches whatever asks.
func usableForward(spec store.Forward) bool {
	return spec.Listen != "" && (spec.SOCKS || spec.To != "")
}

// dropForwarder is the tunnels that run without the one on an address: a
// tunnel that failed to take its port is not one that runs, and the next try
// starts from nothing rather than from its failure.
func dropForwarder(list []*forwarder, listen string) []*forwarder {
	kept := make([]*forwarder, 0, len(list))
	for _, f := range list {
		if f.spec.Listen != listen {
			kept = append(kept, f)
		}
	}
	return kept
}

// containsForward says whether a listen address is among the tunnels waiting
// for a link.
func containsForward(wanted []store.Forward, listen string) bool {
	for _, spec := range wanted {
		if spec.Listen == listen {
			return true
		}
	}
	return false
}
