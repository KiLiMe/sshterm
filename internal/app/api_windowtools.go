// api_windowtools.go is the tools of the window itself: the settings, the
// menus, the dialogs and their forms.
package app

import (
	"fmt"
	"slices"
	"strings"

	"sshterm/internal/store"
	"sshterm/internal/ui"
)

var apiWindowtools = []tool{
	{
		name:   "settings.get",
		desc:   "The settings the app keeps, and where it keeps them.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			path, _ := store.ConfigPath()
			return map[string]any{
				"lang": a.Settings.Lang, "remember": a.Settings.SavePasswords,
				"startup": a.Settings.StartupMode(), "last": a.lastSessions(),
				"font": a.Settings.Font, "font_size": a.Settings.FontSize,
				"line_height": a.Settings.LineHeight, "theme": a.Settings.TermTheme,
				"palette": a.Settings.Palette, "palette_label": ui.PaletteLabel(a.Settings.Palette),
				"term_palette": a.Settings.TermPalette, "term_palette_label": ui.PaletteLabel(a.Settings.TermPalette),
				"bell":           a.Settings.Bell,
				"copy_on_select": a.Settings.CopyOnSelect,
				"right_click":    a.Settings.RightClick,
				"scrollback":     a.Settings.Scrollback,
				"log":            a.Settings.Log,
				"log_dir":        a.Settings.LogDir,
				"session":        a.sessionState(),
				"palettes":       ui.PaletteNames(),
				"hosts":          path,
			}, nil
		},
	},
	{
		name:   "settings.open",
		desc:   "Opens the settings tab, on the section named: general, panel, security or advanced.",
		schema: obj(map[string]any{"section": prop("string", "The section to show; general when it is not named.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			a.OpenSettings()
			if name := argStr(args, "section"); name != "" {
				a.SettingsSection = ui.SettingsSectionOf(name)
			}
			return map[string]any{"open": a.SettingsOpen, "section": a.SettingsSection}, nil
		},
	},
	{
		name:   "session.settings",
		desc:   "Opens or closes the session settings window: the program, its arguments, the folder and the tags of a local shell.",
		schema: obj(map[string]any{"open": prop("boolean", "False closes them; open when it is not given.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			if !argBoolDefault(args, "open", true) {
				a.CloseSurface(ui.SurfaceSession)
				return map[string]any{"open": a.hasForm(formSession)}, nil
			}
			a.OpenSessionSettings()
			return map[string]any{"open": a.hasForm(formSession)}, nil
		},
	},
	{
		name:   "settings.close",
		desc:   "Closes the settings tab, keeping what was set.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			a.CloseSettings(true)
			return map[string]any{"open": a.SettingsOpen}, nil
		},
	},
	{
		name: "settings.set",
		desc: "Changes a setting.",
		schema: obj(map[string]any{
			"lang":           prop("string", "\"en\" or \"zh\"."),
			"remember":       prop("boolean", "Whether passwords are kept."),
			"startup":        prop("string", "\"none\", \"last\" or \"shell\"."),
			"font":           prop("string", "Family of the terminal's text: monospace when empty."),
			"font_size":      prop("number", "Size of that text in DIPs, 9 to 28."),
			"line_height":    prop("number", "Rows as a multiple of the font's line height, 0.8 to 2."),
			"theme":          prop("string", "\"light\", \"dark\", or empty to follow the window."),
			"bell":           prop("string", "\"sound\" (the default) or \"none\"."),
			"copy_on_select": prop("boolean", "Copy what the pointer selects."),
			"right_click":    prop("string", "menu, paste, copy or copyOrPaste."),
			"scrollback":     prop("number", "Megabytes of output kept above; 0 for the library's ten."),
			"log":            prop("boolean", "Whether each session's screen is kept in a file."),
			"log_dir":        prop("string", "Where those files go; the app's logs folder when empty."),
			"palette":        prop("string", "Name of the window's colors, empty for mygo's own; settings.get lists them."),
			"term_palette":   prop("string", "Name of the terminal's colors, empty to follow the window's palette."),
			"session":        prop("object", "The local shell: program, args, dir and tags; settings.get shows the shape."),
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
			if _, ok := args["palette"]; ok {
				name := argStr(args, "palette")
				if !knownPalette(name) {
					return nil, fmt.Errorf("settings: no palette called %q", name)
				}
				a.Palette(name)
			}
			if _, ok := args["term_palette"]; ok {
				name := argStr(args, "term_palette")
				if !knownPalette(name) {
					return nil, fmt.Errorf("settings: no palette called %q", name)
				}
				a.TerminalPalette(name)
			}
			if b, ok := args["bell"]; ok {
				s, _ := b.(string)
				switch s {
				case "", "sound":
					a.Settings.Bell = "sound"
				case "none":
					a.Settings.Bell = "none"
				default:
					return nil, fmt.Errorf("settings: the bell is sound or none, not %q", s)
				}
			}
			if _, ok := args["copy_on_select"]; ok {
				a.Settings.CopyOnSelect = argBool(args, "copy_on_select")
			}
			if r, ok := args["right_click"]; ok {
				name, _ := r.(string)
				switch name {
				case "", "menu", "paste", "copy", "copyOrPaste":
					if name == "" {
						name = "menu"
					}
					a.Settings.RightClick = name
				default:
					return nil, fmt.Errorf("settings: a right click is menu, paste, copy or copyOrPaste, not %q", name)
				}
			}
			if _, ok := args["scrollback"]; ok {
				n := argInt(args, "scrollback")
				if n < 0 || n > 100 {
					return nil, fmt.Errorf("settings: the scrollback is 0 to 100 megabytes, not %d", n)
				}
				a.Settings.Scrollback = n
			}
			if _, ok := args["log"]; ok {
				a.Settings.Log = argBool(args, "log")
			}
			if _, ok := args["log_dir"]; ok {
				a.Settings.LogDir = strings.TrimSpace(argStr(args, "log_dir"))
			}
			if raw, ok := args["session"]; ok {
				s, err := sessionArg(raw)
				if err != nil {
					return nil, err
				}
				a.SaveSession(s)
			}
			a.SaveSettings()
			a.Invalidate()
			return map[string]any{"lang": a.Settings.Lang, "remember": a.Settings.SavePasswords, "startup": a.Settings.StartupMode(),
				"font": a.Settings.Font, "font_size": a.Settings.FontSize,
				"line_height": a.Settings.LineHeight, "theme": a.Settings.TermTheme, "palette": a.Settings.Palette,
				"term_palette": a.Settings.TermPalette, "session": a.sessionState(),
				"bell": a.Settings.Bell, "log": a.Settings.Log, "log_dir": a.Settings.LogDir,
				"copy_on_select": a.Settings.CopyOnSelect, "right_click": a.Settings.RightClick,
				"scrollback": a.Settings.Scrollback}, nil
		},
	},
	{
		name:   "menu.open",
		desc:   "Opens a menu of the title band, as a click does, or closes the one that shows.",
		schema: obj(map[string]any{"name": prop("string", "\"Session\", \"Search\", \"Go\", \"View\", \"Tools\", \"Window\" or \"Help\"; empty closes the menu.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			i := -1
			switch strings.ToLower(argStr(args, "name")) {
			case "session", "file":
				i = 0
			case "search":
				i = 1
			case "go":
				i = 2
			case "view":
				i = 3
			case "tools":
				i = 4
			case "window":
				i = 5
			case "help":
				i = 6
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
		name:   "window.focus",
		desc:   "Turns focus mode on or off: the page alone, without the menus, the docks or the status bar.",
		schema: obj(map[string]any{"on": prop("boolean", "true for on, false for off; omit to turn the mode over.")}),
		fn: func(a *App, args map[string]any) (any, error) {
			on := !a.FocusMode
			if v, ok := args["on"]; ok && v != nil {
				on = argBool(args, "on")
			}
			// Do runs on the UI thread, so the field it sets is not the one
			// to read back here: the answer is what was asked for.
			a.Do(func() { a.FocusMode = on })
			return map[string]any{"focus": on}, nil
		},
	},
	{
		name: "dialog.open",
		desc: "Opens a dialog, as its menu item does. Each is a window of its own, so more than one can be open, and one already open comes to the front.",
		schema: obj(map[string]any{
			"name":    prop("string", "\"connection\", \"settings\", \"about\" or \"tunnels\"."),
			"tab":     prop("string", "Of the connection dialog, the kind of session to show: \"shell\", \"ssh\", \"telnet\", \"tcp\", \"serial\"."),
			"section": prop("string", "Of the settings, the section to show: \"general\", \"panel\", \"security\" or \"advanced\"."),
		}, "name"),
		fn: func(a *App, args map[string]any) (any, error) {
			switch name := argStr(args, "name"); name {
			case "connection":
				a.OpenForm()
				switch argStr(args, "tab") {
				case "shell":
					a.ChooseTab(ui.TabShell)
				case "ssh":
					a.ChooseTab(ui.TabSSH)
				case "telnet":
					a.ChooseTab(ui.TabTelnet)
				case "serial":
					a.ChooseTab(ui.TabSerial)
				case "tcp":
					a.ChooseTab(ui.TabTCP)
				}
			case "settings":
				a.OpenSettings()
				if section := argStr(args, "section"); section != "" {
					a.SettingsSection = ui.SettingsSectionOf(section)
				}
			case "about":
				a.OpenAbout()
			case "tunnels":
				a.OpenTunnels()
			default:
				return nil, fmt.Errorf("dialog: no dialog %q", name)
			}
			a.Invalidate()
			return map[string]any{"dialog": a.DialogName(), "windows": a.Windows()}, nil
		},
	},
	{
		name:   "dialog.close",
		desc:   "Closes every dialog the app has open, if any.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			was := a.DialogName()
			a.CloseForm()
			if a.SettingsOpen {
				// Without a keep the page puts back the copy it was changing.
				a.CloseSettings(false)
			}
			a.hideTunnels()
			a.Ask = nil
			a.Invalidate()
			return map[string]any{"closed": was, "windows": a.Windows()}, nil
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
			"kex":       prop("string", "The key exchanges, comma separated; all when empty."),
			"mac":       prop("string", "The MACs, comma separated; all when empty."),
			"cipher":    prop("string", "The ciphers, comma separated; all when empty."),
			"host_key":  prop("string", "The host key algorithms, comma separated; all when empty."),
			"sftp":      prop("boolean", "Whether the host wants a file browser."),
			"forwards":  prop("array", "The tunnels, as [{\"listen\":\"127.0.0.1:8080\",\"to\":\"localhost:80\"}]; \"name\" names one, \"socks\": true makes one a proxy, \"remote\": true makes the server listen, \"auto\": false keeps it from opening with the session."),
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
				"kex": &a.Form.Kex, "mac": &a.Form.Mac,
				"cipher": &a.Form.Cipher, "host_key": &a.Form.HostKey,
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
					name, _ := f["name"].(string)
					socks, _ := f["socks"].(bool)
					remote, _ := f["remote"].(bool)
					// The switch is kept as a pointer: nil reads as on, so a
					// tunnel that opens by itself says nothing in the file.
					var auto *bool
					if on, said := f["auto"].(bool); said && !on {
						auto = &on
					}
					a.Form.Forwards = append(a.Form.Forwards,
						store.Forward{Name: name, Listen: listen, To: to, SOCKS: socks, Remote: remote, Auto: auto})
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
				"kex": a.Form.Kex, "mac": a.Form.Mac,
				"cipher": a.Form.Cipher, "host_key": a.Form.HostKey,
				"serial": a.Form.Serial, "baud": a.Form.Baud,
				"data_bits": a.Form.DataBits, "parity": a.Form.Parity,
				"stop_bits": a.Form.StopBits,
			}, nil
		},
	},
	{
		name:   "form.save",
		desc:   "Presses Save only: keeps the connection form's host and closes it, without dialing.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			a.FormErr = ""
			a.SaveForm()
			a.Invalidate()
			return map[string]any{"error": a.FormErr, "dialog": a.DialogName()}, nil
		},
	},
	{
		name:   "form.submit",
		desc:   "Presses Save and connect: keeps the connection form's host and dials it.",
		schema: obj(nil),
		fn: func(a *App, _ map[string]any) (any, error) {
			a.FormErr = ""
			a.Submit()
			out := map[string]any{"error": a.FormErr, "dialog": a.DialogName()}
			if a.FormErr == "" {
				out["sessions"] = len(a.All())
			}
			a.Invalidate()
			return out, nil
		},
	},
}

// sessionState is the session the window opens for a local shell, as the
// tools say it.
func (a *App) sessionState() map[string]any {
	s := store.Session{}
	if a.Settings.Session != nil {
		s = *a.Settings.Session
	}
	return map[string]any{"program": s.Program, "args": s.Args, "dir": s.Dir, "tags": s.Tags}
}

// knownPalette says whether the name is a palette this build has: the empty
// name is none of them, and follows the window instead.
func knownPalette(name string) bool {
	return name == "" || slices.Contains(ui.PaletteNames(), name)
}

// sessionArg reads the session of a settings.set call.
func sessionArg(raw any) (store.Session, error) {
	m, ok := raw.(map[string]any)
	if !ok {
		return store.Session{}, fmt.Errorf("settings: the session is an object of program, args, dir and tags")
	}
	s := store.Session{Program: argStr(m, "program"), Args: argStr(m, "args"), Dir: argStr(m, "dir")}
	if tags, ok := m["tags"]; ok {
		list, isList := tags.([]any)
		if !isList {
			return store.Session{}, fmt.Errorf("settings: the session's tags are a list of strings")
		}
		for _, t := range list {
			if tag, ok := t.(string); ok && tag != "" {
				s.Tags = append(s.Tags, tag)
			}
		}
	}
	return s, nil
}
