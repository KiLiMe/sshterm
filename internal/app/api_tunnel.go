// api_tunnel.go is the tools of the port forwards: what a host asks for, what
// runs now, and how each one is doing.
package app

import (
	"errors"
	"fmt"
	"time"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// forwardState is one running tunnel as a tool answers with it: the request,
// and the fact of it, which is not the same thing.
func forwardState(s *session.Session, f *forwarder) map[string]any {
	out := map[string]any{
		"session": s.Key(),
		"listen":  f.spec.Listen,
		"to":      f.spec.To,
		"socks":   f.spec.SOCKS,
		"remote":  f.spec.Remote,
		"label":   f.spec.Label(),
		"state":   "active",
		"failed":  f.failed.Load(),
		"since":   f.since.UTC().Format(time.RFC3339),
	}
	if f.code != "" {
		out["state"] = "error"
		out["code"] = f.code
		out["error"] = f.err.Error()
	}
	return out
}

// hostSessions is the sessions of one host, which is where its tunnels run.
func (a *App) hostSessions(host string) []*session.Session {
	var out []*session.Session
	for _, s := range a.Tabs.All() {
		if s.Host.ID() == host {
			out = append(out, s)
		}
	}
	return out
}

// hostAt is the host a tool names, with the error to answer when there is
// none: config is saved on it, running is not.
func (a *App) hostAt(id string) (int, error) {
	for i := range a.Hosts {
		if a.Hosts[i].ID() == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("forwards: no host %q", id)
}

// resyncForwards gives the sessions of a host the tunnels it now asks for,
// which is how a saved tunnel takes effect on a connection already up.
func (a *App) resyncForwards(id string, forwards []store.Forward) {
	for _, s := range a.hostSessions(id) {
		s.Host.Forwards = forwards
		a.openForwards(s)
	}
}

var apiTunnel = []tool{
	{
		name:   "forwards.list",
		desc:   "Answers the tunnels that run now, how each is doing, and the ones the hosts ask for.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			running := []map[string]any{}
			for s, fs := range a.forwards {
				for _, f := range fs {
					running = append(running, forwardState(s, f))
				}
			}
			saved := []map[string]any{}
			for _, h := range a.Hosts {
				for _, f := range h.Forwards {
					saved = append(saved, map[string]any{
						"host": h.ID(), "listen": f.Listen, "to": f.To,
						"socks": f.SOCKS, "remote": f.Remote, "label": f.Label(),
					})
				}
			}
			return map[string]any{"running": running, "saved": saved}, nil
		},
	},
	{
		name: "forwards.add",
		desc: "Saves a tunnel on a host, and opens it now when that host is connected.",
		schema: obj(map[string]any{
			"host":   prop("string", "The host id, as hosts.list gives it."),
			"listen": prop("string", "The address listened on, as \"127.0.0.1:8080\"; the server's for a remote tunnel."),
			"to":     prop("string", "The address the connection is carried to. Left out for a SOCKS proxy."),
			"socks":  prop("boolean", "Make the listen address a SOCKS5 proxy instead of one tunnel to one place."),
			"remote": prop("boolean", "Have the server listen, and carry each connection back to this machine."),
		}, "host", "listen"),
		fn: func(a *App, args map[string]any) (any, error) {
			host, listen, to := argStr(args, "host"), argStr(args, "listen"), argStr(args, "to")
			socks, remote := argBool(args, "socks"), argBool(args, "remote")
			if listen == "" || (to == "" && !socks) {
				return nil, errors.New("forwards: a tunnel needs a listen address and one to reach, or a SOCKS proxy")
			}
			if socks && remote {
				return nil, errors.New("forwards: a SOCKS proxy listens on this machine, so it cannot be remote")
			}
			i, err := a.hostAt(host)
			if err != nil {
				return nil, err
			}
			spec := store.Forward{Listen: listen, To: to, SOCKS: socks, Remote: remote}
			a.Hosts[i].Forwards = append(a.Hosts[i].Forwards, spec)
			if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
				return nil, fmt.Errorf("forwards: %v", err)
			}
			a.resyncForwards(host, a.Hosts[i].Forwards)
			a.Invalidate()
			return map[string]any{
				"host": host, "listen": listen, "to": to, "socks": socks, "remote": remote,
			}, nil
		},
	},
	{
		name: "forwards.delete",
		desc: "Forgets a host's tunnel, and closes it when it runs.",
		schema: obj(map[string]any{
			"host":   prop("string", "The host id."),
			"listen": prop("string", "The listen address of the tunnel to forget."),
		}, "host", "listen"),
		fn: func(a *App, args map[string]any) (any, error) {
			host, listen := argStr(args, "host"), argStr(args, "listen")
			i, err := a.hostAt(host)
			if err != nil {
				return nil, err
			}
			kept := a.Hosts[i].Forwards[:0]
			for _, f := range a.Hosts[i].Forwards {
				if f.Listen != listen {
					kept = append(kept, f)
				}
			}
			a.Hosts[i].Forwards = kept
			if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
				return nil, fmt.Errorf("forwards: %v", err)
			}
			a.resyncForwards(host, a.Hosts[i].Forwards)
			a.Invalidate()
			return map[string]any{"host": host, "listen": listen}, nil
		},
	},
	{
		name: "forwards.stop",
		desc: "Closes a tunnel that runs now and keeps it on the host: starting again is forwards.start.",
		schema: obj(map[string]any{
			"host":   prop("string", "The host id."),
			"listen": prop("string", "The listen address of the tunnel to close."),
		}, "host", "listen"),
		fn: func(a *App, args map[string]any) (any, error) {
			host, listen := argStr(args, "host"), argStr(args, "listen")
			if _, err := a.hostAt(host); err != nil {
				return nil, err
			}
			stopped := false
			for _, s := range a.hostSessions(host) {
				if a.stopForward(s, listen) {
					stopped = true
				}
			}
			if !stopped {
				return nil, fmt.Errorf("forwards: nothing listens on %q for %q", listen, host)
			}
			a.Invalidate()
			return map[string]any{"host": host, "listen": listen, "stopped": true}, nil
		},
	},
	{
		name: "forwards.start",
		desc: "Opens a tunnel the host asks for but which does not run now, on the connection it has.",
		schema: obj(map[string]any{
			"host":   prop("string", "The host id."),
			"listen": prop("string", "The listen address of the tunnel, as forwards.add saved it."),
		}, "host", "listen"),
		fn: func(a *App, args map[string]any) (any, error) {
			host, listen := argStr(args, "host"), argStr(args, "listen")
			i, err := a.hostAt(host)
			if err != nil {
				return nil, err
			}
			var want *store.Forward
			for j := range a.Hosts[i].Forwards {
				if a.Hosts[i].Forwards[j].Listen == listen {
					want = &a.Hosts[i].Forwards[j]
					break
				}
			}
			if want == nil {
				return nil, fmt.Errorf("forwards: host %q asks for no tunnel on %q", host, listen)
			}
			sessions := a.hostSessions(host)
			if len(sessions) == 0 {
				return nil, fmt.Errorf("forwards: %q is not connected", host)
			}
			var out map[string]any
			for _, s := range sessions {
				for _, f := range a.forwards[s] {
					if f.spec.Listen == listen {
						out = forwardState(s, f)
						break
					}
				}
				if out != nil {
					break
				}
				s.Host.Forwards = a.Hosts[i].Forwards
				if f := a.startForward(s, *want); f != nil {
					out = forwardState(s, f)
					break
				}
			}
			if out == nil {
				return nil, fmt.Errorf("forwards: %q has no connection to open %q on", host, listen)
			}
			a.Invalidate()
			return out, nil
		},
	},
}
