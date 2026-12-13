// api_tunnel.go is the tools of the port forwards: what a host asks for, what
// runs now, and how each one is doing.
package app

import (
	"errors"
	"fmt"
	"time"

	"sshterm/internal/store"
)

// forwardState is one running tunnel as a tool answers with it: the request,
// and the fact of it, which is not the same thing. A tunnel runs on the link of
// its host, which is what it is named by: a session of that host is no longer
// what carries it.
func forwardState(host string, f *forwarder) map[string]any {
	out := map[string]any{
		"host":   host,
		"name":   f.spec.Name,
		"listen": f.spec.Listen,
		// at is the same address once it listens, except that a port asked
		// for as 0 is the one the system picked.
		"at":     f.at(),
		"to":     f.spec.To,
		"socks":  f.spec.SOCKS,
		"remote": f.spec.Remote,
		"label":  f.spec.Label(),
		"state":  "active",
		"failed": f.failed.Load(),
		"since":  f.since.UTC().Format(time.RFC3339),
	}
	if f.code != "" {
		out["state"] = "error"
		out["code"] = f.code
		out["error"] = f.err.Error()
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

var apiTunnel = []tool{
	{
		name:   "forwards.list",
		desc:   "Answers the tunnels that run now, how each is doing, and the ones the hosts ask for.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			running := []map[string]any{}
			for host, r := range a.runs {
				for _, f := range r.forwards {
					running = append(running, forwardState(host, f))
				}
			}
			saved := []map[string]any{}
			for _, h := range a.Hosts {
				for _, f := range h.Forwards {
					saved = append(saved, map[string]any{
						"host": h.ID(), "name": f.Name, "listen": f.Listen, "to": f.To,
						"socks": f.SOCKS, "remote": f.Remote, "auto": f.Opens(), "label": f.Label(),
					})
				}
			}
			return map[string]any{"running": running, "saved": saved}, nil
		},
	},
	{
		name: "forwards.add",
		desc: "Saves a tunnel on a host, and opens it now only when it is one that opens by itself.",
		schema: obj(map[string]any{
			"host":   prop("string", "The host id, as hosts.list gives it."),
			"name":   prop("string", "What the tunnel is called in the network view."),
			"listen": prop("string", "The address listened on, as \"127.0.0.1:8080\"; the server's for a remote tunnel."),
			"to":     prop("string", "The address the connection is carried to. Left out for a SOCKS proxy."),
			"socks":  prop("boolean", "Make the listen address a SOCKS5 proxy instead of one tunnel to one place."),
			"remote": prop("boolean", "Have the server listen, and carry each connection back to this machine."),
			"auto":   prop("boolean", "Open it when the program starts; false when left out."),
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
			spec := store.Forward{Name: argStr(args, "name"), Listen: listen, To: to, SOCKS: socks, Remote: remote}
			auto := argBool(args, "auto")
			spec.Auto = &auto
			a.Hosts[i].Forwards = append(a.Hosts[i].Forwards, spec)
			if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
				return nil, fmt.Errorf("forwards: %v", err)
			}
			// A tool asks for a tunnel to be kept, not for it to listen now:
			// the auto switch it may carry is read when the program starts
			// (ADR-82), and forwards.start is how one listens before that.
			a.Invalidate()
			return map[string]any{
				"host": host, "name": spec.Name, "listen": listen, "to": to, "socks": socks, "remote": remote,
				"auto": spec.Opens(),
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
			a.StopTunnel(host, listen)
			a.Hosts[i].Forwards = kept
			if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
				return nil, fmt.Errorf("forwards: %v", err)
			}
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
			if a.runOfOrNil(host).forwardOn(listen) != nil {
				stopped = a.stopTunnelOn(host, listen)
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
			want := a.forwardAt(i, listen)
			if want == nil {
				return nil, fmt.Errorf("forwards: host %q asks for no tunnel on %q", host, listen)
			}
			if !readyForward(*want) {
				return nil, fmt.Errorf("forwards: %q is not filled in: it needs an address to listen on and a place to reach", listen)
			}
			// Not StartTunnel: that one asks for a password when the host
			// keeps none, and a card over the window is not an answer a
			// script can give (ADR-66).
			a.startTunnelOn(host, *want, tunnelAsk{})
			if f := a.runOfOrNil(host).forwardOn(listen); f != nil {
				return forwardState(host, f), nil
			}
			// The link is being made: the tunnel is asked for, and the
			// answer says so rather than pretending it listens.
			return map[string]any{"host": host, "listen": listen, "state": "dialing"}, nil
		},
	},
	{
		name: "forwards.auto",
		desc: "Says whether a tunnel opens when the program starts. It does not start or stop it now.",
		schema: obj(map[string]any{
			"host":   prop("string", "The host id."),
			"listen": prop("string", "The listen address of the tunnel, as forwards.add saved it."),
			"auto":   prop("boolean", "Open it when the program starts: forwards.start opens it now, forwards.stop closes it."),
		}, "host", "listen", "auto"),
		fn: func(a *App, args map[string]any) (any, error) {
			host, listen, auto := argStr(args, "host"), argStr(args, "listen"), argBool(args, "auto")
			i, err := a.hostAt(host)
			if err != nil {
				return nil, err
			}
			if a.forwardAt(i, listen) == nil {
				return nil, fmt.Errorf("forwards: host %q asks for no tunnel on %q", host, listen)
			}
			a.SetTunnelAuto(host, listen, auto)
			return map[string]any{"host": host, "listen": listen, "auto": auto}, nil
		},
	},
}
