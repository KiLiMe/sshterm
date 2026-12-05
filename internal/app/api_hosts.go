// api_hosts.go is the tools that keep the saved hosts: list, add, delete
// and move.
package app

import (
	"errors"
	"fmt"
	"strings"
)

var apiHosts = []tool{
	{
		name:   "hosts.list",
		desc:   "The saved hosts, with the group each shows in and whether it is open.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			out := make([]any, 0, len(a.Hosts))
			for _, h := range a.Hosts {
				out = append(out, a.hostView(h))
			}
			return map[string]any{"hosts": out}, nil
		},
	},
	{
		name: "hosts.add",
		desc: "Saves a host and answers it. Nothing is dialed: sessions.open opens it.",
		schema: obj(map[string]any{
			"name":        prop("string", "The name the tab and the panel show; the address when empty."),
			"host":        prop("string", "Host name or address, in the forms ssh takes: host, user@host, host:port or user@host:port; or an alias of ~/.ssh/config."),
			"port":        prop("integer", "Port; 22 when empty."),
			"user":        prop("string", "User; the current one when empty."),
			"key":         prop("string", "Private key file; the usual ones under ~/.ssh when empty."),
			"password":    prop("string", "Password, kept only with the Remember passwords setting on."),
			"group":       prop("string", "The panel group it shows in; ungrouped when empty."),
			"color":       prop("string", "The tab colour."),
			"terminal":    prop("string", "The TERM; xterm-256color when empty."),
			"system":      prop("string", "The system; linux when empty."),
			"charset":     prop("string", "The charset; UTF-8 when empty."),
			"kex":         prop("string", "The key exchanges an SSH session may use, comma separated; all when empty."),
			"mac":         prop("string", "The MACs an SSH session may use, comma separated; all when empty."),
			"cipher":      prop("string", "The ciphers an SSH session may use, comma separated; all when empty."),
			"host_key":    prop("string", "The host key algorithms the server may prove itself with, comma separated; all when empty."),
			"description": prop("string", "A note about the host."),
			"sftp":        prop("boolean", "Whether the host wants a file browser."),
			"protocol":    prop("string", "\"ssh\" (the default), \"telnet\", \"tcp\", \"serial\" or \"shell\"."),
			"serial":      prop("string", "The device of a serial host, as COM3."),
			"baud":        prop("number", "The speed of a serial host; 115200 when empty."),
			"command":     prop("string", "The program of a shell host, as pwsh.exe or a full path."),
			"args":        prop("string", "What the program of a shell host is started with, as one line."),
			"dir":         prop("string", "The directory a shell host starts in."),
			"tags":        prop("array", "Words the panel's filter matches besides the name."),
		}, "host"),
		fn: func(a *App, args map[string]any) (any, error) {
			h := host{
				Name:        strings.TrimSpace(argStr(args, "name")),
				Host:        strings.TrimSpace(argStr(args, "host")),
				User:        strings.TrimSpace(argStr(args, "user")),
				Key:         strings.TrimSpace(argStr(args, "key")),
				Group:       strings.TrimSpace(argStr(args, "group")),
				Color:       argStr(args, "color"),
				Terminal:    strings.TrimSpace(argStr(args, "terminal")),
				System:      strings.TrimSpace(argStr(args, "system")),
				Charset:     strings.TrimSpace(argStr(args, "charset")),
				Kex:         strings.TrimSpace(argStr(args, "kex")),
				Mac:         strings.TrimSpace(argStr(args, "mac")),
				Cipher:      strings.TrimSpace(argStr(args, "cipher")),
				HostKey:     strings.TrimSpace(argStr(args, "host_key")),
				Description: strings.TrimSpace(argStr(args, "description")),
				SFTP:        argBoolDefault(args, "sftp", false),
				Protocol:    strings.TrimSpace(argStr(args, "protocol")),
				Serial:      strings.TrimSpace(argStr(args, "serial")),
				Baud:        argInt(args, "baud"),
				Command:     strings.TrimSpace(argStr(args, "command")),
				Args:        strings.TrimSpace(argStr(args, "args")),
				Dir:         strings.TrimSpace(argStr(args, "dir")),
				Tags:        argStrings(args, "tags"),
			}
			h.Port = argInt(args, "port")
			switch {
			case h.Protocol == "serial":
				if h.Serial == "" {
					return nil, errors.New("host: a serial host needs a device")
				}
			case h.Protocol == "shell":
				// A shell host names no address: an empty program is the
				// usual shell, and still a host.
			default:
				// The address takes the forms the dialog's box takes, so a
				// pasted user@host:port saves as the three parts it names.
				addr, err := parseAddress(h.Host)
				if err != nil {
					return nil, fmt.Errorf("host: %v", err)
				}
				if addr.User != "" && !h.IsSSH() {
					return nil, fmt.Errorf("host: %s has no user", h.Protocol)
				}
				merged, err := mergeAddress(addr, h.User, h.Port)
				if err != nil {
					return nil, fmt.Errorf("host: %v", err)
				}
				h.Host, h.User, h.Port = merged.Host, merged.User, merged.Port
			}
			if i := a.HostIndex(h.ID()); i >= 0 {
				return nil, fmt.Errorf("hosts: %s is saved already", h.ID())
			}
			if pw := argStr(args, "password"); pw != "" && a.Settings.SavePasswords {
				secret, err := a.sealSecret(pw)
				if err != nil {
					return nil, fmt.Errorf("password: %v", err)
				}
				h.Secret = secret
			}
			a.Hosts = append(a.Hosts, h)
			if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
				return nil, fmt.Errorf("hosts: %v", err)
			}
			a.Invalidate()
			return a.hostView(h), nil
		},
	},
	{
		name:   "hosts.delete",
		desc:   "Forgets a saved host, and closes its tab when it has one.",
		schema: obj(map[string]any{"id": prop("string", "The host's id, as hosts.list gives it.")}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			i := a.HostIndex(id)
			if i < 0 {
				return nil, fmt.Errorf("hosts: no host %q", id)
			}
			a.CloseID(id)
			a.Hosts = append(a.Hosts[:i], a.Hosts[i+1:]...)
			if err := saveHosts(hostsFile{Hosts: a.Hosts}); err != nil {
				return nil, fmt.Errorf("hosts: %v", err)
			}
			a.Invalidate()
			return map[string]any{"deleted": id}, nil
		},
	},
	{
		name: "hosts.move",
		desc: "Puts a saved host in another group, which nests with a >, or nowhere when it is empty.",
		schema: obj(map[string]any{
			"id":    prop("string", "The host's id, as hosts.list gives it."),
			"group": prop("string", "The group, prod>web for a level inside prod; empty to ungroup."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if !a.MoveHost(id, argStr(args, "group")) {
				return nil, fmt.Errorf("hosts: no host %q", id)
			}
			return map[string]any{"id": id, "group": a.Hosts[a.HostIndex(id)].Group}, nil
		},
	},
	{
		name:   "hosts.import",
		desc:   "Adds the hosts ~/.ssh/config names that hosts.json does not have yet, and answers which ones came in. Opens no window: the Tools menu's import reports the same in one (ADR-74).",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			run := a.importSSH()
			if run.Save != nil {
				return nil, run.Save
			}
			if len(run.Adds) == 0 {
				return map[string]any{"added": 0}, nil
			}
			a.Invalidate()
			names := make([]string, 0, len(run.Adds))
			for _, h := range run.Adds {
				names = append(names, h.Name)
			}
			return map[string]any{"added": len(run.Adds), "names": names}, nil
		},
	},
}
