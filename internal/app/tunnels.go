// tunnels.go is the tunnels' side of the app: the tunnels of every saved host
// as one list, and the buttons that make one, open it, close it and forget it.
// The tunnels themselves live on the hosts; what runs them borrows a link of
// their own (link.go, tunnelrun.go), so that a tunnel outlives the tab it was
// made from.
// The form that makes one is tunnelform.go, and the pair of buttons that start
// and stop one is tunnelstart.go; this file is the list and what is done to a
// row of it.
package app

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"sshterm/internal/i18n"
	"sshterm/internal/ui"
)

// syncTunnels fills the tunnel list: every tunnel of every saved host, with
// whether it listens now. It runs once a frame, because what listens is the
// app's to know and the interface only draws it.
func (a *App) syncTunnels() {
	// A link's failure is about the attempt, and its words are for the box
	// that shows them: with that box closed the tunnel is only stopped again,
	// not red until the next try (ADR-66).
	if !a.TunnelsOpen {
		for _, l := range a.links {
			l.why, l.code = nil, ""
		}
	}
	list := make([]ui.Tunnel, 0, len(a.Hosts))
	for _, h := range a.Hosts {
		if len(h.Forwards) == 0 {
			continue
		}
		l := a.linkOf(h.ID())
		r := a.runOfOrNil(h.ID())
		for _, spec := range h.Forwards {
			tn := ui.Tunnel{
				Host:     h.ID(),
				HostName: h.Label(),
				Linked:   l != nil && l.client != nil,
				Spec:     spec,
				Missing:  missingForward(spec),
			}
			tn.Ready = tn.Missing == ""
			// A host whose tunnels were never started runs none: there is no
			// forwarder to find, and nothing to say about it.
			f := r.forwardOn(spec.Listen)
			if f != nil {
				tn.Running = f.ln != nil && f.err == nil
				if tn.Running {
					// The port it asked for may have been 0, which the system
					// answered with one nobody chose: the row says which.
					tn.At = f.ln.Addr().String()
				}
				tn.Code = f.code
				tn.Failed = f.failed.Load()
				if f.err != nil {
					tn.Err = f.err.Error()
				}
			} else if l != nil && l.why != nil {
				// The link could not be made: that is why the tunnel does
				// not listen, and the row says so in those words. The code
				// says which failure it was: a host with nothing to log in
				// with is not the same as one that cannot be reached.
				tn.Code = l.code
				if tn.Code == "" {
					tn.Code = codeLinkFailed
				}
				tn.Err = l.why.Error()
			}
			list = append(list, tn)
		}
	}
	a.Tunnels = list
	running := false
	for _, tn := range list {
		if tn.Running {
			running = true
			break
		}
	}
	a.TunnelsRunning = running
}

// OpenTunnels raises the window's tunnel card, as the title bar's button does:
// the tunnels belong to the window, not to the tab in front (ADR-34).
func (a *App) OpenTunnels() {
	if !a.TunnelsOpen && a.TunnelFrom == nil {
		// Nothing picked: the form says nothing, rather than whatever the
		// last tunnel left in it.
		a.TunnelForm, a.TunnelErr = ui.TunnelForm{}, ""
	}
	a.showTunnels()
}

// tunnelPortBase is the first port a new tunnel offers: a web server's, which
// is the one a hand-made tunnel is nearly always about.
const tunnelPortBase = 8080

// tunnelHost is the host a new tunnel is made on: the one the form names, else
// the connection in front when it is one that can carry a tunnel, else the
// first host that can.
func (a *App) tunnelHost() (string, bool) {
	if a.TunnelForm.Host != "" {
		return a.TunnelForm.Host, true
	}
	if s := a.Active(); s != nil && s.Host.IsSSH() {
		return s.Host.ID(), true
	}
	for _, h := range a.Hosts {
		if h.IsSSH() {
			return h.ID(), true
		}
	}
	return "", false
}

// DuplicateTunnel puts a copy of the tunnel in front on its host, and picks it:
// a host keeps one tunnel per address, and the address of the tunnel that was
// copied is its own, so the copy takes the next one that is free.
func (a *App) DuplicateTunnel() {
	if a.tunnelBusy() {
		return
	}
	from := a.TunnelFrom
	if from == nil {
		return
	}
	i, err := a.hostAt(from.Host)
	if err != nil {
		log.Printf("tunnel %s: %v", from.Listen, err)
		return
	}
	want := a.forwardAt(i, from.Listen)
	if want == nil {
		return
	}
	f := formOf(*want)
	f.Host = from.Host
	// A tunnel that has no name shows its address in the list (ADR-61), so a
	// copy of one stays unnamed instead of being called " copy".
	if name := strings.TrimSpace(f.Name); name != "" {
		f.Name = fmt.Sprintf(i18n.T("%s copy"), name)
	}
	port, _ := strconv.Atoi(strings.TrimSpace(f.Port))
	_, f.Port = splitAddr(a.freeListen(i, f.Bind, port))
	a.keepTunnel(f)
}

// MoveTunnel puts a tunnel one place up or down among its host's own. The order
// is the one the host opens them in when it connects, so the arrows under the
// list are worth having.
func (a *App) MoveTunnel(host, listen string, delta int) {
	i, err := a.hostAt(host)
	if err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	list := a.Hosts[i].Forwards
	at := -1
	for j := range list {
		if list[j].Listen == listen {
			at = j
			break
		}
	}
	to := at + delta
	if at < 0 || to < 0 || to >= len(list) {
		return
	}
	list[at], list[to] = list[to], list[at]
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		list[at], list[to] = list[to], list[at]
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	a.Invalidate()
}

// SetTunnelAuto says whether a tunnel opens along with its host's session. The
// switch on its row turns it on and off, and it takes effect at once: on opens
// the tunnel on the connection the host has, off closes it. A tunnel that is
// closed this way stays on the host, to be started by hand later.
func (a *App) SetTunnelAuto(host, listen string, auto bool) {
	i, err := a.hostAt(host)
	if err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	want := a.forwardAt(i, listen)
	if want == nil {
		return
	}
	want.Auto = &auto
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	if auto {
		a.StartTunnel(host, listen)
	} else {
		a.StopTunnel(host, listen)
	}
	a.Invalidate()
}

// DeleteTunnel forgets a tunnel of a host, and closes it when it runs. The
// window stays open: the "-" under the list forgets the tunnel in front of the
// form, and the form then shows a new one.
func (a *App) DeleteTunnel(host, listen string) {
	// Forgetting the tunnel the form is on, with something typed into it that
	// nothing has written, is the one delete that throws work away: it waits
	// for the buttons, like picking another row does (ADR-62).
	if from := a.TunnelFrom; from != nil && from.Host == host && from.Listen == listen && a.tunnelBusy() {
		return
	}
	i, err := a.hostAt(host)
	if err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	a.StopTunnel(host, listen)
	a.Hosts[i].Forwards = dropForward(a.Hosts[i].Forwards, listen)
	if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
		log.Printf("tunnel %s: %v", listen, err)
		return
	}
	if from := a.TunnelFrom; from != nil && from.Host == host && from.Listen == listen {
		// The row the form was on is gone: the form says nothing until another
		// is picked, rather than echoing a tunnel that no longer exists.
		a.TunnelForm, a.TunnelFrom, a.TunnelErr = ui.TunnelForm{}, nil, ""
	}
	a.Invalidate()
}
