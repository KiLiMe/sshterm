// api_tunnel.go is the tools of the port forwards: list, add, delete.
package app

import (
	"errors"
	"fmt"
	"sshterm/internal/store"
)

var apiTunnel = []tool{
	{
		name:   "forwards.list",
		desc:   "Answers the tunnels that run now, and the ones the hosts ask for.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			running := []map[string]any{}
			for s, fs := range a.forwards {
				for _, f := range fs {
					running = append(running, map[string]any{
						"session": s.Key(), "listen": f.spec.Listen, "to": f.spec.To,
						"socks": f.spec.SOCKS, "label": f.spec.Label(),
					})
				}
			}
			saved := []map[string]any{}
			for _, h := range a.Hosts {
				for _, f := range h.Forwards {
					saved = append(saved, map[string]any{
						"host": h.ID(), "listen": f.Listen, "to": f.To,
						"socks": f.SOCKS, "label": f.Label(),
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
			"listen": prop("string", "The address on this machine, as \"127.0.0.1:8080\"."),
			"to":     prop("string", "The address reached through the server, as \"localhost:80\". Left out for a SOCKS proxy."),
			"socks":  prop("boolean", "Make the listen address a SOCKS5 proxy instead of one tunnel to one place."),
		}, "host", "listen"),
		fn: func(a *App, args map[string]any) (any, error) {
			host, listen, to := argStr(args, "host"), argStr(args, "listen"), argStr(args, "to")
			socks := argBool(args, "socks")
			if listen == "" || (to == "" && !socks) {
				return nil, errors.New("forwards: a tunnel needs a listen address and one to reach, or a SOCKS proxy")
			}
			i := -1
			for j := range a.Hosts {
				if a.Hosts[j].ID() == host {
					i = j
					break
				}
			}
			if i < 0 {
				return nil, fmt.Errorf("forwards: no host %q", host)
			}
			a.Hosts[i].Forwards = append(a.Hosts[i].Forwards, store.Forward{Listen: listen, To: to, SOCKS: socks})
			if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
				return nil, fmt.Errorf("forwards: %v", err)
			}
			for _, s := range a.Tabs.All() {
				if s.Host.ID() == host {
					s.Host.Forwards = a.Hosts[i].Forwards
					a.openForwards(s)
					break
				}
			}
			a.Invalidate()
			return map[string]any{"host": host, "listen": listen, "to": to, "socks": socks}, nil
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
			for i := range a.Hosts {
				if a.Hosts[i].ID() != host {
					continue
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
				for _, s := range a.Tabs.All() {
					if s.Host.ID() == host {
						s.Host.Forwards = a.Hosts[i].Forwards
						a.openForwards(s)
						break
					}
				}
				a.Invalidate()
				return map[string]any{"host": host, "listen": listen}, nil
			}
			return nil, fmt.Errorf("forwards: no host %q", host)
		},
	},
}
