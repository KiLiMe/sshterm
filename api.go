// api.go is the control interface: the tools a script or an AI calls to
// drive the window, and what they answer. A call runs on the window's
// thread, as a click does, and reports what it changed or found.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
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
	fn        func(a *app, args map[string]any) (any, error)
}

// tools is everything the interface offers, in the order it lists them.
var tools = []tool{
	{
		name:   "ui.state",
		desc:   "What the window shows: the panes and their tabs, the panel, and the dialog open, if any.",
		schema: obj(nil),
		fn:     func(a *app, _ map[string]any) (any, error) { return a.uiState(), nil },
	},
	{
		name:      "ui.capture",
		desc:      "Saves a PNG of the window, and answers where it went.",
		schema:    obj(map[string]any{"path": prop("string", "Where to write the PNG; the temp directory when empty.")}),
		offThread: true,
		fn: func(a *app, args map[string]any) (any, error) {
			if a.win == nil {
				return nil, errors.New("the window is not open")
			}
			path := argStr(args, "path")
			if path == "" {
				path = filepath.Join(os.TempDir(), "sshterm.png")
			}
			path, err := filepath.Abs(path)
			if err != nil {
				return nil, err
			}
			png, err := a.win.CapturePage()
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
		fn: func(a *app, _ map[string]any) (any, error) {
			out := make([]any, 0, len(a.hosts))
			for _, h := range a.hosts {
				out = append(out, a.hostView(h))
			}
			return map[string]any{"hosts": out}, nil
		},
	},
	{
		name: "hosts.add",
		desc: "Saves a host and answers it. Nothing is dialed: sessions.open opens it.",
		schema: obj(map[string]any{
			"name":     prop("string", "The name the tab and the panel show; the address when empty."),
			"host":     prop("string", "Host name or address, or an alias of ~/.ssh/config."),
			"port":     prop("integer", "Port; 22 when empty."),
			"user":     prop("string", "User; the current one when empty."),
			"key":      prop("string", "Private key file; the usual ones under ~/.ssh when empty."),
			"password": prop("string", "Password, kept only with the Remember passwords setting on."),
			"group":    prop("string", "The panel group it shows in; ungrouped when empty."),
		}, "host"),
		fn: func(a *app, args map[string]any) (any, error) {
			h := host{
				Name:  strings.TrimSpace(argStr(args, "name")),
				Host:  strings.TrimSpace(argStr(args, "host")),
				User:  strings.TrimSpace(argStr(args, "user")),
				Key:   strings.TrimSpace(argStr(args, "key")),
				Group: strings.TrimSpace(argStr(args, "group")),
			}
			if h.Host == "" {
				return nil, errors.New("host: the address is empty")
			}
			h.Port = argInt(args, "port")
			if i := a.hostIndex(h.id()); i >= 0 {
				return nil, fmt.Errorf("hosts: %s is saved already", h.id())
			}
			if pw := argStr(args, "password"); pw != "" && a.settings.SavePasswords {
				secret, err := protect(pw)
				if err != nil {
					return nil, fmt.Errorf("password: %v", err)
				}
				h.Secret = secret
			}
			a.hosts = append(a.hosts, h)
			if err := saveHosts(hostsFile{Hosts: a.hosts}); err != nil {
				return nil, fmt.Errorf("hosts: %v", err)
			}
			a.invalidate()
			return a.hostView(h), nil
		},
	},
	{
		name:   "hosts.delete",
		desc:   "Forgets a saved host, and closes its tab when it has one.",
		schema: obj(map[string]any{"id": prop("string", "The host's id, as hosts.list gives it.")}, "id"),
		fn: func(a *app, args map[string]any) (any, error) {
			id := argStr(args, "id")
			i := a.hostIndex(id)
			if i < 0 {
				return nil, fmt.Errorf("hosts: no host %q", id)
			}
			a.closeID(id)
			a.hosts = append(a.hosts[:i], a.hosts[i+1:]...)
			if err := saveHosts(hostsFile{Hosts: a.hosts}); err != nil {
				return nil, fmt.Errorf("hosts: %v", err)
			}
			a.invalidate()
			return map[string]any{"deleted": id}, nil
		},
	},
	{
		name:   "sessions.list",
		desc:   "The tabs open, pane by pane, with what each is doing.",
		schema: obj(nil),
		fn: func(a *app, _ map[string]any) (any, error) {
			out := make([]any, 0, len(a.all()))
			for i, p := range a.panes {
				for j, s := range p.sessions {
					cols, rows := 0, 0
					if s.term != nil {
						cols, rows = s.term.Size()
					}
					out = append(out, map[string]any{
						"id": s.id(), "title": s.tabLabel(), "addr": s.addr(),
						"state": s.state(), "pane": i, "tab": j,
						"active": j == p.current && i == a.focus,
						"cols":   cols, "rows": rows,
					})
				}
			}
			return map[string]any{"sessions": out}, nil
		},
	},
	{
		name:   "sessions.open",
		desc:   "Opens a saved host, or the local shell, in the focused pane.",
		schema: obj(map[string]any{"id": prop("string", "The host's id, or \"local\" for the local shell.")}, "id"),
		fn: func(a *app, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if id == "" || id == localID {
				a.openLocal()
				return map[string]any{"opening": localID}, nil
			}
			i := a.hostIndex(id)
			if i < 0 {
				return nil, fmt.Errorf("sessions: no host %q", id)
			}
			a.connect(a.hosts[i], "")
			return map[string]any{"opening": id}, nil
		},
	},
	{
		name:   "sessions.close",
		desc:   "Closes a tab.",
		schema: obj(map[string]any{"id": prop("string", "The session's id, as sessions.list gives it.")}, "id"),
		fn: func(a *app, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if !a.hasSession(id) {
				return nil, fmt.Errorf("sessions: no open session %q", id)
			}
			a.closeID(id)
			a.invalidate()
			return map[string]any{"closed": id}, nil
		},
	},
	{
		name:   "sessions.focus",
		desc:   "Puts a tab in front, and its pane with it.",
		schema: obj(map[string]any{"id": prop("string", "The session's id.")}, "id"),
		fn: func(a *app, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if !a.show(id) {
				return nil, fmt.Errorf("sessions: no open session %q", id)
			}
			a.invalidate()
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
		fn: func(a *app, args map[string]any) (any, error) {
			s, err := a.sessionByID(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if s.term == nil {
				return nil, errors.New("sessions: the terminal is not open yet")
			}
			text := argStr(args, "text")
			if argBool(args, "enter") {
				text += "\r"
			}
			s.term.Send([]byte(text))
			return map[string]any{"sent": len(text), "id": s.id()}, nil
		},
	},
	{
		name:   "sessions.read",
		desc:   "The text on a terminal's screen, as it shows.",
		schema: obj(map[string]any{"id": prop("string", "The session's id; the one in front when empty.")}),
		fn: func(a *app, args map[string]any) (any, error) {
			s, err := a.sessionByID(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if s.term == nil {
				return nil, errors.New("sessions: the terminal is not open yet")
			}
			return map[string]any{"id": s.id(), "text": s.term.Text()}, nil
		},
	},
	{
		name:   "sessions.clear",
		desc:   "Wipes a terminal's screen.",
		schema: obj(map[string]any{"id": prop("string", "The session's id; the one in front when empty.")}),
		fn: func(a *app, args map[string]any) (any, error) {
			s, err := a.sessionByID(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if s.term == nil {
				return nil, errors.New("sessions: the terminal is not open yet")
			}
			s.term.ClearScreen()
			return map[string]any{"cleared": s.id()}, nil
		},
	},
	{
		name:   "layout.split",
		desc:   "Splits the window into two panes, stacked or side by side.",
		schema: obj(map[string]any{"side": prop("string", "\"down\" (the default) or \"right\".")}),
		fn: func(a *app, args map[string]any) (any, error) {
			a.split(argStr(args, "side") == "right")
			a.invalidate()
			return map[string]any{"split": a.splitName()}, nil
		},
	},
	{
		name:   "layout.unsplit",
		desc:   "Back to one pane, closing the tabs of the other.",
		schema: obj(nil),
		fn: func(a *app, _ map[string]any) (any, error) {
			a.unsplit()
			a.invalidate()
			return map[string]any{"split": a.splitName()}, nil
		},
	},
	{
		name: "panel.show",
		desc: "Shows the panel, on the hosts or on the sessions, or hides it.",
		schema: obj(map[string]any{
			"view": prop("string", "\"hosts\" (the default) or \"sessions\"."),
			"open": prop("boolean", "Whether the panel shows; true when empty."),
		}),
		fn: func(a *app, args map[string]any) (any, error) {
			a.panelView = viewHosts
			if argStr(args, "view") == "sessions" {
				a.panelView = viewSessions
			}
			a.panelOpen = argBoolDefault(args, "open", true)
			a.invalidate()
			return a.uiState()["panel"], nil
		},
	},
	{
		name:   "panel.query",
		desc:   "Filters the panel's hosts.",
		schema: obj(map[string]any{"text": prop("string", "What to match; empty lists every host.")}),
		fn: func(a *app, args map[string]any) (any, error) {
			a.query = argStr(args, "text")
			a.invalidate()
			return map[string]any{"query": a.query, "shown": len(a.hostsIn())}, nil
		},
	},
	{
		name:   "menu.open",
		desc:   "Opens a menu of the title band, as a click does, or closes the one that shows.",
		schema: obj(map[string]any{"name": prop("string", "\"File\", \"View\" or \"Help\"; empty closes the menu.")}),
		fn: func(a *app, args map[string]any) (any, error) {
			i := -1
			switch strings.ToLower(argStr(args, "name")) {
			case "file":
				i = 0
			case "view":
				i = 1
			case "help":
				i = 2
			case "":
				a.closeMenu()
				a.invalidate()
				return map[string]any{"menu": a.menuName()}, nil
			default:
				return nil, fmt.Errorf("menu: no menu named %q", argStr(args, "name"))
			}
			if a.menuOpen != i {
				a.setMenu(i)
			}
			return map[string]any{"menu": a.menuName()}, nil
		},
	},
	{
		name:   "panel.sort",
		desc:   "Orders the panel's hosts.",
		schema: obj(map[string]any{"by": prop("string", "\"name\" (the default) or \"address\".")}, "by"),
		fn: func(a *app, args map[string]any) (any, error) {
			by := argStr(args, "by")
			if by != "name" && by != "address" {
				return nil, fmt.Errorf("panel: sort by name or address, not %q", by)
			}
			a.sortBy = by
			a.invalidate()
			return map[string]any{"sort": a.sortBy}, nil
		},
	},
	{
		name:   "settings.get",
		desc:   "The settings the app keeps, and where it keeps them.",
		schema: obj(nil),
		fn: func(a *app, _ map[string]any) (any, error) {
			path, _ := configPath()
			return map[string]any{
				"lang": a.settings.Lang, "remember": a.settings.SavePasswords,
				"hosts": path,
			}, nil
		},
	},
	{
		name: "settings.set",
		desc: "Changes a setting.",
		schema: obj(map[string]any{
			"lang":     prop("string", "\"en\" or \"zh\"."),
			"remember": prop("boolean", "Whether passwords are kept."),
		}),
		fn: func(a *app, args map[string]any) (any, error) {
			if l := argStr(args, "lang"); l != "" {
				if l != "en" && l != "zh" {
					return nil, fmt.Errorf("settings: the language is en or zh, not %q", l)
				}
				a.setLang(l)
			}
			if _, ok := args["remember"]; ok {
				a.settings.SavePasswords = argBool(args, "remember")
				a.remember = a.settings.SavePasswords
			}
			a.saveSettingsNow()
			a.invalidate()
			return map[string]any{"lang": a.settings.Lang, "remember": a.settings.SavePasswords}, nil
		},
	},
	{
		name:   "dialog.open",
		desc:   "Opens a dialog, as its menu item does.",
		schema: obj(map[string]any{"name": prop("string", "\"connection\", \"manage\", \"settings\" or \"about\".")}, "name"),
		fn: func(a *app, args map[string]any) (any, error) {
			switch name := argStr(args, "name"); name {
			case "connection":
				a.openForm()
			case "manage":
				a.managing = true
			case "settings":
				a.settingsOpen = true
			case "about":
				a.about = true
			default:
				return nil, fmt.Errorf("dialog: no dialog %q", name)
			}
			a.invalidate()
			return map[string]any{"dialog": a.dialogName()}, nil
		},
	},
	{
		name:   "dialog.close",
		desc:   "Closes the dialog open, if any.",
		schema: obj(nil),
		fn: func(a *app, _ map[string]any) (any, error) {
			was := a.dialogName()
			a.closeForm()
			a.managing, a.settingsOpen, a.about, a.ask = false, false, false, nil
			a.invalidate()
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
			"group": prop("string", "The group."),
		}),
		fn: func(a *app, args map[string]any) (any, error) {
			for key, field := range map[string]*string{
				"name": &a.form.name, "host": &a.form.host, "user": &a.form.user,
				"key": &a.form.key, "password": &a.form.password, "group": &a.form.group,
			} {
				if v, ok := args[key]; ok {
					*field, _ = v.(string)
				}
			}
			if v, ok := args["port"]; ok {
				a.form.port = fmt.Sprint(int(argNumber(v)))
			}
			a.invalidate()
			return map[string]any{
				"name": a.form.name, "host": a.form.host, "port": a.form.port,
				"user": a.form.user, "group": a.form.group,
			}, nil
		},
	},
	{
		name:   "form.submit",
		desc:   "Presses Connect on the connection form, saving and opening the host.",
		schema: obj(nil),
		fn: func(a *app, _ map[string]any) (any, error) {
			a.formErr = ""
			a.submit()
			out := map[string]any{"error": a.formErr, "dialog": a.dialogName()}
			if a.formErr == "" {
				out["sessions"] = len(a.all())
			}
			a.invalidate()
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
func (a *app) call(name string, args map[string]any) (any, error) {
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
func (a *app) onUI(fn func() (any, error)) (any, error) {
	if a.win == nil {
		return nil, errors.New("the window is not open")
	}
	type answer struct {
		value any
		err   error
	}
	ch := make(chan answer, 1)
	a.win.Update(func() {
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

// sessionByID is the session with this id, or the one in front when the
// id is empty.
func (a *app) sessionByID(id string) (*session, error) {
	if id == "" {
		if s := a.active(); s != nil {
			return s, nil
		}
		return nil, errors.New("sessions: no session in front")
	}
	pi, ti := a.findSession(id)
	if pi < 0 {
		return nil, fmt.Errorf("sessions: no open session %q", id)
	}
	return a.panes[pi].sessions[ti], nil
}

// uiState is what the window shows, for the tool that answers with it.
func (a *app) uiState() map[string]any {
	panes := make([]any, 0, len(a.panes))
	for i, p := range a.panes {
		tabs := make([]any, 0, len(p.sessions))
		for j, s := range p.sessions {
			tabs = append(tabs, map[string]any{
				"id": s.id(), "title": s.tabLabel(), "addr": s.addr(),
				"state": s.state(), "active": j == p.current,
			})
		}
		panes = append(panes, map[string]any{
			"index": i, "tabs": tabs, "active": p.current, "focused": i == a.focus,
		})
	}
	view := "hosts"
	if a.panelView == viewSessions {
		view = "sessions"
	}
	return map[string]any{
		"title":  a.titleText(),
		"panes":  panes,
		"split":  a.splitName(),
		"panel":  map[string]any{"open": a.panelOpen, "view": view, "query": a.query, "sort": a.sortBy},
		"dialog": a.dialogName(),
		"menu":   a.menuName(),
		"lang":   lang,
		"dark":   a.dark,
	}
}

// hostView is a host as the interface answers with it.
func (a *app) hostView(h host) map[string]any {
	return map[string]any{
		"id": h.id(), "name": h.Name, "host": h.Host, "port": h.port(),
		"user": h.User, "group": h.Group,
		"key": h.Key != "", "password": h.savedPassword() != "",
		"open": a.hasSession(h.id()),
	}
}

// splitName is how the panes are laid out.
func (a *app) splitName() string {
	switch {
	case len(a.panes) < 2:
		return "none"
	case a.sideBySide:
		return "right"
	}
	return "down"
}

// dialogName is the dialog the window shows, if any.
func (a *app) dialogName() string {
	switch {
	case a.ask != nil:
		return "ask"
	case a.adding:
		return "connection"
	case a.managing:
		return "manage"
	case a.settingsOpen:
		return "settings"
	case a.about:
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
