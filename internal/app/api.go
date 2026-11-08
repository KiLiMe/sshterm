// api.go is the control interface: the tools a script or an AI calls to
// drive the window, and what they answer. A call runs on the window's
// thread, as a click does, and reports what it changed or found.
package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sshterm/internal/layout"
	"sshterm/internal/session"
	"sshterm/internal/store"

	"sshterm/internal/ui"
)

// tool is one call of the control interface: what it is called, what it
// takes, and what it does.
type tool struct {
	name   string
	desc   string
	schema map[string]any
	// offThread runs the call off the window's thread, for the ones that
	// wait on that thread, as a screenshot does.
	offThread bool
	fn        func(a *App, args map[string]any) (any, error)
}

// tools is everything the interface offers, in the order it lists them.
var tools = []tool{
	{
		name:   "ui.state",
		desc:   "What the window shows: the panes and their tabs, the panel, and the dialog open, if any.",
		schema: obj(nil),
		fn:     func(a *App, _ map[string]any) (any, error) { return a.uiState(), nil },
	},
	{
		name: "ui.capture",
		desc: "Saves a PNG of the window, and answers where it went.",
		schema: obj(map[string]any{
			"path":   prop("string", "Where to write the PNG; the temp directory when empty."),
			"window": prop("string", `Which window: "main" (the default) or "dialog".`),
		}),
		offThread: true,
		fn: func(a *App, args map[string]any) (any, error) {
			if a.Win == nil {
				return nil, errors.New("the window is not open")
			}
			win := a.Win
			if argStr(args, "window") == "dialog" {
				if a.dialog == nil {
					return nil, errors.New("the dialog is not open")
				}
				win = a.dialog
			}
			path := argStr(args, "path")
			if path == "" {
				path = filepath.Join(os.TempDir(), "sshterm.png")
			}
			path, err := filepath.Abs(path)
			if err != nil {
				return nil, err
			}
			png, err := win.CapturePage()
			if err != nil {
				return nil, err
			}
			if err := os.WriteFile(path, png, 0o644); err != nil {
				return nil, err
			}
			return map[string]any{"path": path, "bytes": len(png)}, nil
		},
	},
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
			"host":        prop("string", "Host name or address, or an alias of ~/.ssh/config."),
			"port":        prop("integer", "Port; 22 when empty."),
			"user":        prop("string", "User; the current one when empty."),
			"key":         prop("string", "Private key file; the usual ones under ~/.ssh when empty."),
			"password":    prop("string", "Password, kept only with the Remember passwords setting on."),
			"group":       prop("string", "The panel group it shows in; ungrouped when empty."),
			"color":       prop("string", "The tab colour."),
			"terminal":    prop("string", "The TERM; xterm-256color when empty."),
			"system":      prop("string", "The system; linux when empty."),
			"charset":     prop("string", "The charset; UTF-8 when empty."),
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
			switch {
			case h.Protocol == "serial":
				if h.Serial == "" {
					return nil, errors.New("host: a serial host needs a device")
				}
			case h.Protocol == "shell":
				// A shell host names no address: an empty program is the
				// usual shell, and still a host.
			case h.Host == "":
				return nil, errors.New("host: the address is empty")
			}
			h.Port = argInt(args, "port")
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
		name:   "sessions.list",
		desc:   "The tabs open, pane by pane, with what each is doing.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			out := make([]any, 0, len(a.all()))
			for i, p := range a.Tabs.Panes {
				for j, s := range p.Tabs {
					cols, rows := 0, 0
					if s.Term != nil {
						cols, rows = s.Term.Size()
					}
					out = append(out, map[string]any{
						"id": s.Key(), "profile": s.ID(), "title": s.TabLabel(), "addr": s.Addr(),
						"state": s.State(), "pane": i, "tab": j,
						"active": j == p.Current && i == a.Tabs.Focus,
						"cols":   cols, "rows": rows,
					})
				}
			}
			return map[string]any{"sessions": out}, nil
		},
	},
	{
		name: "sessions.open",
		desc: "Opens a saved host, or the local shell, in the focused pane.",
		schema: obj(map[string]any{
			"id":  prop("string", "The host's id, \"local\" for the local shell, or \"shell:cmd\"/\"shell:powershell\" for a named one."),
			"new": prop("boolean", "Open another tab even when one is open."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if id == "" {
				id = localID
			}
			if shell, ok := strings.CutPrefix(id, "shell:"); ok && strings.HasPrefix(shell, "admin:") {
				return nil, fmt.Errorf("sessions: %q runs elevated, which is not built yet", id)
			}
			if id != localID && !strings.HasPrefix(id, "shell:") && a.HostIndex(id) < 0 {
				return nil, fmt.Errorf("sessions: no host %q", id)
			}
			if argBool(args, "new") {
				a.OpenNew(id)
			} else {
				a.Open(id)
			}
			return map[string]any{"opening": id}, nil
		},
	},
	{
		name:   "sessions.close",
		desc:   "Closes a tab.",
		schema: obj(map[string]any{"id": prop("string", "The session's id, as sessions.list gives it.")}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if !a.closeKeyOrID(id) {
				return nil, fmt.Errorf("sessions: no open session %q", id)
			}
			a.Invalidate()
			return map[string]any{"closed": id}, nil
		},
	},
	{
		name:   "sessions.focus",
		desc:   "Puts a tab in front, and its pane with it.",
		schema: obj(map[string]any{"id": prop("string", "The session's id.")}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if !a.ShowKey(id) && !a.Show(id) {
				return nil, fmt.Errorf("sessions: no open session %q", id)
			}
			a.Invalidate()
			return map[string]any{"focused": id}, nil
		},
	},
	{
		name: "sessions.input",
		desc: "Types into a terminal, as the keyboard would.",
		schema: obj(map[string]any{
			"id":    prop("string", "The session's id; the one in front when empty."),
			"text":  prop("string", "What to type."),
			"enter": prop("boolean", "Press Enter after the text."),
		}, "text"),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionByID(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if s.Term == nil {
				return nil, errors.New("sessions: the terminal is not open yet")
			}
			text := argStr(args, "text")
			if argBool(args, "enter") {
				text += "\r"
			}
			s.Term.Send([]byte(text))
			return map[string]any{"sent": len(text), "id": s.Key()}, nil
		},
	},
	{
		name:   "sessions.read",
		desc:   "The text on a terminal's screen, as it shows.",
		schema: obj(map[string]any{"id": prop("string", "The session's id; the one in front when empty.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionByID(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if s.Term == nil {
				return nil, errors.New("sessions: the terminal is not open yet")
			}
			return map[string]any{"id": s.Key(), "text": s.Term.Text()}, nil
		},
	},
	{
		name:   "sessions.clear",
		desc:   "Wipes a terminal's screen.",
		schema: obj(map[string]any{"id": prop("string", "The session's id; the one in front when empty.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionByID(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if s.Term == nil {
				return nil, errors.New("sessions: the terminal is not open yet")
			}
			s.Term.ClearScreen()
			return map[string]any{"cleared": s.Key()}, nil
		},
	},
	{
		name: "layout.split",
		desc: "Splits a pane in two, stacked or side by side; the new pane opens another tab of the same session and takes the keyboard.",
		schema: obj(map[string]any{
			"side": prop("string", "\"down\" (the default) or \"right\"."),
			"pane": prop("string", "The pane to split, by id or index; the focused one when empty."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			side := argStr(args, "side") == "right"
			id := a.paneArg(args, "pane")
			if id == "" {
				a.Split(side)
			} else if !a.SplitOf(id, side) {
				return nil, fmt.Errorf("layout: pane %q cannot be split", id)
			}
			a.Invalidate()
			return map[string]any{"split": a.splitName(), "layout": a.Tabs.Layout, "pane": a.Tabs.Focused().ID}, nil
		},
	},
	{
		name: "layout.unsplit",
		desc: "Closes a pane, giving its tabs to the pane that takes its place; the last pane stays.",
		schema: obj(map[string]any{
			"pane": prop("string", "The pane to close, by id or index; the focused one when empty."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			if id := a.paneArg(args, "pane"); id != "" {
				a.Tabs.ClosePane(a.Tabs.PaneIndex(id))
			} else {
				a.Unsplit()
			}
			a.Invalidate()
			return map[string]any{"split": a.splitName(), "layout": a.Tabs.Layout}, nil
		},
	},
	{
		name:   "workspace.save",
		desc:   "Saves the shape of the window and the entries of its tabs, which a workspace restore reads back.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			if err := a.SaveWorkspace(); err != nil {
				return nil, fmt.Errorf("workspace: %w", err)
			}
			return map[string]any{"saved": true, "layout": a.Tabs.Layout}, nil
		},
	},
	{
		name:   "workspace.restore",
		desc:   "Opens the panes and tabs of the saved workspace, as a new window does.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			if !a.RestoreWorkspace() {
				return nil, errors.New("workspace: nothing saved to restore")
			}
			return map[string]any{"layout": a.Tabs.Layout, "split": a.splitName()}, nil
		},
	},
	{
		name: "panel.show",
		desc: "Shows the panel, on the hosts, the sessions or the files, or hides it.",
		schema: obj(map[string]any{
			"view": prop("string", "\"hosts\" (the default), \"sessions\", \"files\", \"snippets\" or \"triggers\"."),
			"open": prop("boolean", "Whether the panel shows; true when empty."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			switch argStr(args, "view") {
			case "sessions":
				a.PanelView = ui.ViewSessions
			case "files":
				a.PanelView = ui.ViewFiles
			case "snippets":
				a.PanelView = ui.ViewSnippets
			case "triggers":
				a.PanelView = ui.ViewTriggers
			case "history":
				a.PanelView = ui.ViewHistory
				a.RefreshHistory()
			default:
				a.PanelView = ui.ViewHosts
			}
			a.PanelOpen = argBoolDefault(args, "open", true)
			a.Invalidate()
			return a.uiState()["panel"], nil
		},
	},
	{
		name: "panel.dock",
		desc: "Puts the panel on a side of the window, the whole height or half of it.",
		schema: obj(map[string]any{
			"dock": prop("string", "left (the default), left-top, left-bottom, right, right-top or right-bottom."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			dock := ui.DockName(argStr(args, "dock"))
			if argStr(args, "dock") != "" && dock == "" {
				return nil, fmt.Errorf("panel: no dock %q", argStr(args, "dock"))
			}
			a.PanelDock = dock
			a.PanelOpen = true
			a.Invalidate()
			return map[string]any{"dock": a.PanelDock}, nil
		},
	},
	{
		name: "files.open",
		desc: "Lists a directory of the session in front in the panel's file view: local disk for a local shell, SFTP for an SSH session.",
		// The listing comes off the window thread, so the answer comes here,
		// not in the frame.
		offThread: true,
		schema: obj(map[string]any{
			"path": prop("string", "The directory; empty lists the session's home."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			path := argStr(args, "path")
			done := make(chan ui.Files, 1)
			a.Do(func() {
				a.PanelOpen, a.PanelView = true, ui.ViewFiles
				a.filesChan = done
				a.OpenPath(path)
			})
			select {
			case f := <-done:
				return filesState(f), nil
			case <-time.After(10 * time.Second):
				return nil, errors.New("files: no listing in ten seconds")
			}
		},
	},
	{
		name:      "files.search",
		desc:      "Walks the directory the file view lists and shows what matches; an empty query lists the directory again.",
		offThread: true,
		schema: obj(map[string]any{
			"query": prop("string", "What the names must contain; empty asks for the directory."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			a.Do(func() {
				a.PanelOpen, a.PanelView = true, ui.ViewFiles
				a.SearchFiles(argStr(args, "query"))
			})
			deadline := time.Now().Add(30 * time.Second)
			for time.Now().Before(deadline) {
				time.Sleep(100 * time.Millisecond)
				st := a.filesNow()
				if !st.Searching {
					return filesState(st), nil
				}
			}
			return nil, errors.New("files: the search did not end in thirty seconds")
		},
	},
	{
		name:      "files.download",
		desc:      "Copies a file of the session in front to this machine, without asking where.",
		offThread: true,
		schema: obj(map[string]any{
			"path": prop("string", "The file on the server."),
			"to":   prop("string", "The path on this machine to write it to."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionOnUI(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if err := a.copyFile(s, argStr(args, "path"), argStr(args, "to"), true); err != nil {
				return nil, err
			}
			return map[string]any{"ok": true, "path": argStr(args, "to")}, nil
		},
	},
	{
		name: "files.cancel",
		desc: "Stops a transfer the panel shows, by the id ui.state gives it.",
		schema: obj(map[string]any{
			"id": prop("number", "The transfer's id."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			a.CancelTransfer(argInt(args, "id"))
			return map[string]any{"ok": true}, nil
		},
	},
	{
		name:      "files.upload",
		desc:      "Copies a file of this machine to the server of the session in front, without asking which.",
		offThread: true,
		schema: obj(map[string]any{
			"path": prop("string", "The file on this machine."),
			"to":   prop("string", "The path on the server to write it to."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionOnUI(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if err := a.copyFile(s, argStr(args, "path"), argStr(args, "to"), false); err != nil {
				return nil, err
			}
			return map[string]any{"ok": true, "path": argStr(args, "to")}, nil
		},
	},
	{
		name:   "sessions.broadcast",
		desc:   "Sends what is typed in one terminal to the servers in the others, as a batch of hosts needs, or stops doing it.",
		schema: obj(map[string]any{"on": prop("boolean", "On to broadcast, off to stop; the state answers either way.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			if _, ok := args["on"]; ok {
				a.Broadcast = argBool(args, "on")
			}
			a.Invalidate()
			return map[string]any{"broadcast": a.Broadcast}, nil
		},
	},
	{
		name: "sessions.colour",
		desc: "Paints the tab of a host with a colour of the palette, empty for the colour of the theme.",
		schema: obj(map[string]any{
			"id":    prop("string", "The host."),
			"color": prop("string", "\"blue\", \"green\", \"orange\", \"red\", \"purple\", \"gray\" or empty."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			a.TabColor(argStr(args, "id"), argStr(args, "color"))
			return map[string]any{"id": argStr(args, "id"), "color": argStr(args, "color")}, nil
		},
	},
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
					})
				}
			}
			saved := []map[string]any{}
			for _, h := range a.Hosts {
				for _, f := range h.Forwards {
					saved = append(saved, map[string]any{"host": h.ID(), "listen": f.Listen, "to": f.To})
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
			"to":     prop("string", "The address reached through the server, as \"localhost:80\"."),
		}, "host", "listen", "to"),
		fn: func(a *App, args map[string]any) (any, error) {
			host, listen, to := argStr(args, "host"), argStr(args, "listen"), argStr(args, "to")
			if listen == "" || to == "" {
				return nil, errors.New("forwards: a tunnel needs a listen address and one to reach")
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
			a.Hosts[i].Forwards = append(a.Hosts[i].Forwards, store.Forward{Listen: listen, To: to})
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
			return map[string]any{"host": host, "listen": listen, "to": to}, nil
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
	{
		name:   "snippets.list",
		desc:   "Answers the snippets kept, in the order the panel shows them.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			return map[string]any{"snippets": a.snippetState()}, nil
		},
	},
	{
		name: "snippets.add",
		desc: "Keeps a snippet, or replaces the text of one with the same name.",
		schema: obj(map[string]any{
			"name": prop("string", "What the panel calls it."),
			"text": prop("string", "What it types, as a command or a script."),
		}, "name", "text"),
		fn: func(a *App, args map[string]any) (any, error) {
			i := a.AddSnippet(argStr(args, "name"), argStr(args, "text"))
			if i < 0 {
				return nil, errors.New("snippets: a snippet needs a name and a text")
			}
			return map[string]any{"index": i, "snippets": a.snippetState()}, nil
		},
	},
	{
		name:   "triggers.list",
		desc:   "Answers the triggers kept: what the output is matched against, and what is typed when it matches.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			return map[string]any{"triggers": a.triggerState()}, nil
		},
	},
	{
		name: "triggers.add",
		desc: "Keeps a trigger, or replaces one with the same name: a pattern in the output, and the line typed back when it shows.",
		schema: obj(map[string]any{
			"name":    prop("string", "What the window calls it."),
			"pattern": prop("string", "What a line of output must contain."),
			"send":    prop("string", "What is typed into the session when a line holds the pattern."),
			"once":    prop("boolean", "Whether it fires only the first time in a session."),
		}, "name", "pattern", "send"),
		fn: func(a *App, args map[string]any) (any, error) {
			i := a.AddTrigger(store.Trigger{
				Name: argStr(args, "name"), Pattern: argStr(args, "pattern"),
				Send: argStr(args, "send"), Once: argBool(args, "once"),
			})
			if i < 0 {
				return nil, errors.New("triggers: a trigger needs a name, a pattern and something to send")
			}
			return map[string]any{"index": i, "triggers": a.triggerState()}, nil
		},
	},
	{
		name: "triggers.delete",
		desc: "Forgets a trigger, by name or by index.",
		schema: obj(map[string]any{
			"name":  prop("string", "The trigger's name."),
			"index": prop("integer", "Its place in the list, when the name does not name it."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			i := -1
			triggers := a.triggerState()
			if name := argStr(args, "name"); name != "" {
				for j, t := range triggers {
					if t["name"] == name {
						i = j
						break
					}
				}
			} else if n, ok := args["index"].(float64); ok {
				i = int(n)
			}
			if i < 0 || i >= len(triggers) {
				return nil, fmt.Errorf("triggers: no trigger %q", argStr(args, "name"))
			}
			a.DeleteTrigger(i)
			return map[string]any{"triggers": a.triggerState()}, nil
		},
	},
	{
		name:   "vault.status",
		desc:   "Answers whether a master password seals the saved passwords, whether this run has it, and how many passwords it protects.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
	{
		name: "vault.set",
		desc: "Turns the master password on or off: on seals every saved password with it, off seals them with this Windows account again.",
		schema: obj(map[string]any{
			"password": prop("string", "The master password; needed when turning it on."),
			"on":       prop("boolean", "Whether passwords are sealed with a master password."),
		}, "on"),
		fn: func(a *App, args map[string]any) (any, error) {
			if err := a.SetVault(argStr(args, "password"), argBool(args, "on")); err != nil {
				return nil, err
			}
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
	{
		name:   "vault.unlock",
		desc:   "Gives this run the master password, checked against a password it sealed.",
		schema: obj(map[string]any{"password": prop("string", "The master password.")}, "password"),
		fn: func(a *App, args map[string]any) (any, error) {
			if err := a.UnlockVault(argStr(args, "password")); err != nil {
				return nil, err
			}
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
	{
		name:   "vault.lock",
		desc:   "Forgets the master password until it is given again.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			a.LockVault()
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
	{
		name:   "history.list",
		desc:   "Answers the lines typed into the session in front, newest first, narrowed by a query.",
		schema: obj(map[string]any{"query": prop("string", "What the lines must hold; everything when empty.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			return map[string]any{"lines": historyState(a.HistoryView(argStr(args, "query")))}, nil
		},
	},
	{
		name:   "history.send",
		desc:   "Types a line into the session in front, as if it had been typed and entered.",
		schema: obj(map[string]any{"line": prop("string", "The line to type.")}, "line"),
		fn: func(a *App, args map[string]any) (any, error) {
			line := argStr(args, "line")
			if line == "" {
				return nil, errors.New("history: the line is empty")
			}
			a.SendHistory(line)
			return map[string]any{"sent": line}, nil
		},
	},
	{
		name:   "history.clear",
		desc:   "Forgets the lines of the session in front.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			a.ClearHistory()
			return map[string]any{"lines": historyState(a.HistoryView(""))}, nil
		},
	},
	{
		name: "snippets.delete",
		desc: "Forgets a snippet, by name or by index.",
		schema: obj(map[string]any{
			"name":  prop("string", "The snippet's name."),
			"index": prop("integer", "Its place in the list, when the name does not name it."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			i := -1
			if name := argStr(args, "name"); name != "" {
				for j, sn := range a.Snippets {
					if sn.Name == name {
						i = j
						break
					}
				}
			} else if n, ok := args["index"].(float64); ok {
				i = int(n)
			}
			if i < 0 || i >= len(a.Snippets) {
				return nil, fmt.Errorf("snippets: no snippet %q", argStr(args, "name"))
			}
			a.DeleteSnippet(i)
			return map[string]any{"snippets": a.snippetState()}, nil
		},
	},
	{
		name: "snippets.run",
		desc: "Types a snippet into the session in front, as a command, on every server the panes show when broadcasting.",
		schema: obj(map[string]any{
			"name":  prop("string", "The snippet's name."),
			"index": prop("integer", "Its place in the list, when the name does not name it."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			i := -1
			if name := argStr(args, "name"); name != "" {
				for j, sn := range a.Snippets {
					if sn.Name == name {
						i = j
						break
					}
				}
			} else if n, ok := args["index"].(float64); ok {
				i = int(n)
			}
			if i < 0 || i >= len(a.Snippets) {
				return nil, fmt.Errorf("snippets: no snippet %q", argStr(args, "name"))
			}
			a.RunSnippet(i)
			return map[string]any{"ran": a.Snippets[i].Name, "broadcast": a.Broadcast}, nil
		},
	},
	{
		name:   "panel.query",
		desc:   "Filters the panel's hosts.",
		schema: obj(map[string]any{"text": prop("string", "What to match; empty lists every host.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			a.Query = argStr(args, "text")
			a.Invalidate()
			return map[string]any{"query": a.Query, "shown": len(a.HostsIn())}, nil
		},
	},
	{
		name:   "menu.open",
		desc:   "Opens a menu of the title band, as a click does, or closes the one that shows.",
		schema: obj(map[string]any{"name": prop("string", "\"Session\", \"View\" or \"Help\"; empty closes the menu.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			i := -1
			switch strings.ToLower(argStr(args, "name")) {
			case "session", "file":
				i = 0
			case "view":
				i = 1
			case "help":
				i = 2
			case "":
				a.CloseMenu()
				a.Invalidate()
				return map[string]any{"menu": a.MenuName()}, nil
			default:
				return nil, fmt.Errorf("menu: no menu named %q", argStr(args, "name"))
			}
			if a.MenuOpen != i {
				a.SetMenu(i)
			}
			return map[string]any{"menu": a.MenuName()}, nil
		},
	},
	{
		name:   "panel.sort",
		desc:   "Orders the panel's hosts.",
		schema: obj(map[string]any{"by": prop("string", "\"name\" (the default) or \"address\".")}, "by"),
		fn: func(a *App, args map[string]any) (any, error) {
			by := argStr(args, "by")
			if by != "name" && by != "address" {
				return nil, fmt.Errorf("panel: sort by name or address, not %q", by)
			}
			a.SortBy = by
			a.Invalidate()
			return map[string]any{"sort": a.SortBy}, nil
		},
	},
	{
		name:   "settings.get",
		desc:   "The settings the app keeps, and where it keeps them.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			path, _ := configPath()
			return map[string]any{
				"lang": a.Settings.Lang, "remember": a.Settings.SavePasswords,
				"startup": a.Settings.StartupMode(), "last": a.lastSessions(),
				"font": a.Settings.Font, "font_size": a.Settings.FontSize,
				"line_height": a.Settings.LineHeight, "theme": a.Settings.TermTheme,
				"hosts": path,
			}, nil
		},
	},
	{
		name: "settings.set",
		desc: "Changes a setting.",
		schema: obj(map[string]any{
			"lang":        prop("string", "\"en\" or \"zh\"."),
			"remember":    prop("boolean", "Whether passwords are kept."),
			"startup":     prop("string", "\"none\", \"last\" or \"shell\"."),
			"font":        prop("string", "Family of the terminal's text: monospace when empty."),
			"font_size":   prop("number", "Size of that text in DIPs, 9 to 28."),
			"line_height": prop("number", "Rows as a multiple of the font's line height, 0.8 to 2."),
			"theme":       prop("string", "\"light\", \"dark\", or empty to follow the window."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			if l := argStr(args, "lang"); l != "" {
				if l != "en" && l != "zh" {
					return nil, fmt.Errorf("settings: the language is en or zh, not %q", l)
				}
				a.SetLang(l)
			}
			if _, ok := args["remember"]; ok {
				a.Settings.SavePasswords = argBool(args, "remember")
				a.Remember = a.Settings.SavePasswords
			}
			if s := argStr(args, "startup"); s != "" {
				switch s {
				case store.StartupNone, store.StartupLast, store.StartupShell:
					a.Settings.Startup = s
				default:
					return nil, fmt.Errorf("settings: the startup is none, last or shell, not %q", s)
				}
			}
			if _, ok := args["font"]; ok {
				a.Settings.Font = argStr(args, "font")
			}
			if _, ok := args["font_size"]; ok {
				n := argNumber(args["font_size"])
				if n < 9 || n > 28 {
					return nil, fmt.Errorf("settings: the font size is 9 to 28 DIPs, not %v", n)
				}
				a.Settings.FontSize = n
			}
			if _, ok := args["line_height"]; ok {
				n := argNumber(args["line_height"])
				if n < 0.8 || n > 2 {
					return nil, fmt.Errorf("settings: the line height is 0.8 to 2, not %v", n)
				}
				a.Settings.LineHeight = n
			}
			if t, ok := args["theme"]; ok {
				s, _ := t.(string)
				switch s {
				case "", "light", "dark":
					a.Settings.TermTheme = s
				default:
					return nil, fmt.Errorf("settings: the theme is light, dark or empty, not %q", s)
				}
			}
			a.SaveSettings()
			a.Invalidate()
			return map[string]any{"lang": a.Settings.Lang, "remember": a.Settings.SavePasswords, "startup": a.Settings.StartupMode(),
				"font": a.Settings.Font, "font_size": a.Settings.FontSize,
				"line_height": a.Settings.LineHeight, "theme": a.Settings.TermTheme}, nil
		},
	},
	{
		name: "dialog.open",
		desc: "Opens a dialog, as its menu item does.",
		schema: obj(map[string]any{
			"name":    prop("string", "\"connection\", \"manage\", \"settings\" or \"about\"."),
			"tab":     prop("string", "Of the connection dialog, the kind of session to show: \"shell\", \"ssh\", \"telnet\", \"tcp\", \"serial\"."),
			"section": prop("string", "Of the settings, the section to show: \"general\", \"panel\", \"security\" or \"about\"."),
		}, "name"),
		fn: func(a *App, args map[string]any) (any, error) {
			switch name := argStr(args, "name"); name {
			case "connection":
				a.OpenForm()
				switch argStr(args, "tab") {
				case "shell":
					a.NewTab = ui.TabShell
				case "ssh":
					a.NewTab = ui.TabSSH
				case "telnet":
					a.NewTab = ui.TabTelnet
				case "serial":
					a.NewTab = ui.TabSerial
				case "tcp":
					a.NewTab = ui.TabTCP
				}
			case "manage":
				a.OpenManage()
			case "settings":
				a.OpenSettings()
				switch argStr(args, "section") {
				case "general":
					a.SettingsSection = 0
				case "panel":
					a.SettingsSection = 1
				case "security":
					a.SettingsSection = 2
				case "about":
					a.SettingsSection = 3
				}
			case "about":
				a.OpenAbout()
			default:
				return nil, fmt.Errorf("dialog: no dialog %q", name)
			}
			a.Invalidate()
			return map[string]any{"dialog": a.DialogName()}, nil
		},
	},
	{
		name:   "dialog.close",
		desc:   "Closes the dialog open, if any.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			was := a.DialogName()
			a.CloseForm()
			a.Managing, a.About, a.Ask = false, false, nil
			if a.SettingsOpen {
				a.CloseSettings(false)
			}
			a.Invalidate()
			return map[string]any{"closed": was}, nil
		},
	},
	{
		name: "form.fill",
		desc: "Fills the connection form's fields, as typing into it does.",
		schema: obj(map[string]any{
			"name": prop("string", "The name."), "host": prop("string", "The address."),
			"port": prop("integer", "The port."), "user": prop("string", "The user."),
			"key": prop("string", "The key file."), "password": prop("string", "The password."),
			"group": prop("string", "The group."), "color": prop("string", "The tab colour."),
			"terminal": prop("string", "The TERM."), "system": prop("string", "The system."),
			"charset": prop("string", "The charset."), "description": prop("string", "The note."),
			"sftp":      prop("boolean", "Whether the host wants a file browser."),
			"forwards":  prop("array", "The tunnels, as [{\"listen\":\"127.0.0.1:8080\",\"to\":\"localhost:80\"}]."),
			"command":   prop("string", "The program of a shell session."),
			"args":      prop("string", "What that program is started with."),
			"dir":       prop("string", "The directory a shell session starts in."),
			"tags":      prop("array", "The words the filter matches besides the name."),
			"serial":    prop("string", "The device of a serial session, as COM3."),
			"baud":      prop("integer", "Its speed, 115200 when absent."),
			"data_bits": prop("integer", "The bits in a character, 5 to 8."),
			"parity":    prop("string", "None, Even, Odd, Mark or Space."),
			"stop_bits": prop("string", "1, 1.5 or 2."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			for key, field := range map[string]*string{
				"name": &a.Form.Name, "host": &a.Form.Host, "user": &a.Form.User,
				"key": &a.Form.Key, "password": &a.Form.Password, "group": &a.Form.Group,
				"color": &a.Form.Color, "terminal": &a.Form.Terminal,
				"system": &a.Form.System, "charset": &a.Form.Charset,
				"description": &a.Form.Description, "command": &a.Form.Command,
				"args": &a.Form.Args, "dir": &a.Form.Dir,
			} {
				if v, ok := args[key]; ok {
					*field, _ = v.(string)
				}
			}
			if v, ok := args["port"]; ok {
				a.Form.Port = fmt.Sprint(int(argNumber(v)))
			}
			if v, ok := args["serial"]; ok {
				a.Form.Serial, _ = v.(string)
			}
			if v, ok := args["baud"]; ok {
				a.Form.Baud = fmt.Sprint(int(argNumber(v)))
			}
			if v, ok := args["data_bits"]; ok {
				a.Form.DataBits = fmt.Sprint(int(argNumber(v)))
			}
			if v, ok := args["parity"]; ok {
				a.Form.Parity, _ = v.(string)
			}
			if v, ok := args["stop_bits"]; ok {
				a.Form.StopBits, _ = v.(string)
			}
			if _, ok := args["sftp"]; ok {
				a.Form.SFTP = argBool(args, "sftp")
			}
			if _, ok := args["tags"]; ok {
				a.Form.Tags = argStrings(args, "tags")
			}
			if list, ok := args["forwards"].([]any); ok {
				a.Form.Forwards = nil
				for _, item := range list {
					f, _ := item.(map[string]any)
					listen, _ := f["listen"].(string)
					to, _ := f["to"].(string)
					a.Form.Forwards = append(a.Form.Forwards, store.Forward{Listen: listen, To: to})
				}
			}
			a.Invalidate()
			return map[string]any{
				"name": a.Form.Name, "host": a.Form.Host, "port": a.Form.Port,
				"user": a.Form.User, "group": a.Form.Group, "color": a.Form.Color,
				"terminal": a.Form.Terminal, "system": a.Form.System,
				"charset": a.Form.Charset, "description": a.Form.Description,
				"sftp": a.Form.SFTP, "command": a.Form.Command, "args": a.Form.Args,
				"dir": a.Form.Dir, "tags": a.Form.Tags,
				"serial": a.Form.Serial, "baud": a.Form.Baud,
				"data_bits": a.Form.DataBits, "parity": a.Form.Parity,
				"stop_bits": a.Form.StopBits,
			}, nil
		},
	},
	{
		name:   "form.submit",
		desc:   "Presses Connect on the connection form, saving and opening the host.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			a.FormErr = ""
			a.Submit()
			out := map[string]any{"error": a.FormErr, "dialog": a.DialogName()}
			if a.FormErr == "" {
				out["sessions"] = len(a.all())
			}
			a.Invalidate()
			return out, nil
		},
	},
}

// findTool is the tool called name, or nil.
func findTool(name string) *tool {
	for i := range tools {
		if tools[i].name == name {
			return &tools[i]
		}
	}
	return nil
}

// call runs one tool and answers what it answered.
func (a *App) call(name string, args map[string]any) (any, error) {
	t := findTool(name)
	if t == nil {
		return nil, fmt.Errorf("no tool %q", name)
	}
	if args == nil {
		args = map[string]any{}
	}
	if t.offThread {
		return t.fn(a, args)
	}
	return a.onUI(func() (any, error) { return t.fn(a, args) })
}

// onUI runs fn on the window's thread, where the interface is built, and
// waits for its answer.
func (a *App) onUI(fn func() (any, error)) (any, error) {
	if a.Win == nil {
		return nil, errors.New("the window is not open")
	}
	type answer struct {
		value any
		err   error
	}
	ch := make(chan answer, 1)
	a.Win.Update(func() {
		value, err := fn()
		ch <- answer{value, err}
	})
	select {
	case got := <-ch:
		return got.value, got.err
	case <-time.After(5 * time.Second):
		return nil, errors.New("the window did not answer in five seconds")
	}
}

// sessionOnUI is sessionByID, asked on the window thread so that a tool
// running outside it does not read the set as the frames change it.
func (a *App) sessionOnUI(id string) (*session.Session, error) {
	v, err := a.onUI(func() (any, error) { return a.sessionByID(id) })
	if err != nil {
		return nil, err
	}
	s, ok := v.(*session.Session)
	if !ok {
		return nil, errors.New("no session")
	}
	return s, nil
}

// sessionByID is the session with this id, or the one in front when the
// id is empty.
func (a *App) sessionByID(id string) (*session.Session, error) {
	if id == "" {
		if s := a.active(); s != nil {
			return s, nil
		}
		return nil, errors.New("sessions: no session in front")
	}
	pi, ti := a.findSession(id)
	if pi >= 0 {
		return a.Tabs.Panes[pi].Tabs[ti], nil
	}
	// An entry's id names the first tab opened from it, so a call that
	// knows only the entry still reaches a session.
	if pi, ti := a.findProfile(id); pi >= 0 {
		return a.Tabs.Panes[pi].Tabs[ti], nil
	}
	return nil, fmt.Errorf("sessions: no open session %q", id)
}

// filesState is a listing as the control interface reports it.
func filesState(f ui.Files) map[string]any {
	rows := f.Entries
	if f.Results != nil {
		rows = f.Results
	}
	names := make([]string, 0, len(rows))
	for _, e := range rows {
		kind := "file:"
		if e.Dir {
			kind = "dir:"
		}
		names = append(names, kind+e.Name)
	}
	return map[string]any{
		"key": f.Key, "path": f.Path, "remote": f.Remote, "err": f.Err,
		"loading": f.Loading, "query": f.Query, "searching": f.Searching,
		"entries": names,
	}
}

// transferState is the copy in or out of this machine, as a tool sees it.
func transferState(t *ui.Transfer) any {
	if t == nil {
		return nil
	}
	return map[string]any{
		"id": t.ID, "name": t.Name, "local": t.Local, "done": t.Done, "total": t.Total,
		"percent": t.Percent(), "err": t.Err, "cancelled": t.Cancelled, "ended": t.Ended,
	}
}

// transfersState is the queue: the copies in flight and the last ones that
// ended, oldest first.
func transfersState(ts []*ui.Transfer) []any {
	out := make([]any, 0, len(ts))
	for _, t := range ts {
		out = append(out, transferState(t))
	}
	return out
}

// uiState is what the window shows, for the tool that answers with it.
func (a *App) uiState() map[string]any {
	panes := make([]any, 0, len(a.Tabs.Panes))
	for i, p := range a.Tabs.Panes {
		tabs := make([]any, 0, len(p.Tabs))
		for j, s := range p.Tabs {
			tabs = append(tabs, map[string]any{
				"id": s.Key(), "profile": s.ID(), "title": s.TabLabel(), "addr": s.Addr(),
				"state": s.State(), "active": j == p.Current,
			})
		}
		panes = append(panes, map[string]any{
			"index": i, "id": p.ID, "tabs": tabs, "active": p.Current, "focused": i == a.Tabs.Focus,
		})
	}
	view := "hosts"
	switch a.PanelView {
	case ui.ViewSessions:
		view = "sessions"
	case ui.ViewFiles:
		view = "files"
	case ui.ViewSnippets:
		view = "snippets"
	case ui.ViewTriggers:
		view = "triggers"
	case ui.ViewHistory:
		view = "history"
	}
	files := filesState(a.Files)
	return map[string]any{
		"title":       a.TitleText(),
		"panes":       panes,
		"layout":      a.Tabs.Layout,
		"split":       a.splitName(),
		"panel":       map[string]any{"open": a.PanelOpen, "view": view, "query": a.Query, "sort": a.SortBy, "selected": a.Selected, "dock": a.PanelDock},
		"files":       files,
		"transfers":   transfersState(a.Transfers),
		"transfer":    transferState(a.lastTransfer()),
		"dialog":      a.DialogName(),
		"dialog_tab":  a.NewTab,
		"dialog_page": a.NewSection,
		"menu":        a.MenuName(),
		"lang":        lang(),
		"dark":        a.Dark,
		"broadcast":   a.Broadcast,
		"snippets":    a.snippetState(),
		"triggers":    a.triggerState(),
		"history":     historyState(a.State.History),
		"vault":       a.vaultState(),
	}
}

// hostView is a host as the interface answers with it.
func (a *App) hostView(h host) map[string]any {
	return map[string]any{
		"id": h.ID(), "name": h.Name, "host": h.Host, "port": h.DialPort(),
		"user": h.User, "group": h.Group,
		"color": h.Color, "terminal": h.Terminal, "system": h.System,
		"charset": h.Charset, "description": h.Description, "sftp": h.SFTP,
		"protocol": h.Protocol, "serial": h.Serial, "baud": h.Baud,
		"data_bits": h.SerialDataBits(), "parity": h.SerialParityName(),
		"stop_bits": h.SerialStopName(),
		"command":   h.Command, "args": h.Args, "dir": h.Dir, "tags": h.Tags,
		"key": h.Key != "", "password": a.secretOf(h) != "",
		"open": a.hasSession(h.ID()),
	}
}

// paneArg is a pane named on the command line, as its id ("p1") or its
// index ("0"), empty when the argument is absent or names nothing.
func (a *App) paneArg(args map[string]any, key string) string {
	v := strings.TrimSpace(argStr(args, key))
	if v == "" {
		return ""
	}
	if p := a.Tabs.PaneByID(v); p != nil {
		return p.ID
	}
	if i, err := strconv.Atoi(v); err == nil {
		if p := a.paneAt(i); p != nil {
			return p.ID
		}
	}
	return ""
}

// splitName is how the panes are laid out: none with one pane, the way the
// root split lies with two, and custom with more, since a row of four is
// neither right nor down on its own.
func (a *App) splitName() string {
	n := a.Tabs.Layout
	switch {
	case len(a.Tabs.Panes) < 2 || n == nil || n.IsLeaf():
		return "none"
	case len(a.Tabs.Panes) > 2:
		return "custom"
	case n.Dir == layout.Row:
		return "right"
	}
	return "down"
}

// dialogName is the dialog the window shows, if any.
func (a *App) DialogName() string {
	switch {
	case a.Ask != nil:
		return "ask"
	case a.Adding:
		return "connection"
	case a.Managing:
		return "manage"
	case a.SettingsOpen:
		return "settings"
	case a.About:
		return "about"
	}
	return ""
}

// obj is the schema of an object of these properties, all optional but
// the required ones.
func obj(props map[string]any, required ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	schema := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

// prop is the schema of one property.
func prop(kind, desc string) map[string]any {
	return map[string]any{"type": kind, "description": desc}
}

// argStr is the string argument of this name, or "".
func argStr(args map[string]any, key string) string {
	s, _ := args[key].(string)
	return s
}

// argStrings is the list of strings of this name, empty when it is not
// one: the tags a host is filtered by.
func argStrings(args map[string]any, key string) []string {
	list, _ := args[key].([]any)
	out := make([]string, 0, len(list))
	for _, v := range list {
		if s, ok := v.(string); ok {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

// argBool reports whether the argument of this name is true.
func argBool(args map[string]any, key string) bool {
	b, _ := args[key].(bool)
	return b
}

// argBoolDefault is the argument of this name, or what it defaults to.
func argBoolDefault(args map[string]any, key string, def bool) bool {
	if b, ok := args[key].(bool); ok {
		return b
	}
	return def
}

// argInt is the integer argument of this name, or 0.
func argInt(args map[string]any, key string) int {
	return int(argNumber(args[key]))
}

// argNumber is a JSON number, which decodes as a float64.
func argNumber(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case string:
		var f float64
		fmt.Sscan(n, &f)
		return f
	}
	return 0
}
