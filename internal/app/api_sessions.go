// api_sessions.go is the tools that drive the sessions open: list, open,
// close, focus, type into and read.
package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
)

var apiSessions = []tool{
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
		name: "sessions.pin",
		desc: "Pin a tab to the front of its pane, or unpin it.",
		schema: obj(map[string]any{
			"id": prop("string", "The session's id."),
			"on": prop("boolean", "True to pin, false to unpin."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			pi, ti := a.Tabs.Find(id)
			if pi < 0 {
				return nil, fmt.Errorf("sessions: no session %q", id)
			}
			want := argBool(args, "on")
			if a.PaneAt(pi).Tabs[ti].Pinned() != want {
				a.TogglePin(pi, ti)
			}
			return map[string]any{"id": id, "pinned": want}, nil
		},
	},
	{
		name: "sessions.rename",
		desc: "Call a tab what the name says; an empty name goes back to the program's and the host's.",
		schema: obj(map[string]any{
			"id":   prop("string", "The session's id."),
			"name": prop("string", "What the tab should be called."),
		}, "id", "name"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			pi, ti := a.Tabs.Find(id)
			if pi < 0 {
				return nil, fmt.Errorf("sessions: no session %q", id)
			}
			name := argStr(args, "name")
			a.PaneAt(pi).Tabs[ti].SetName(name)
			a.SyncTitle(a.Tabs.Active())
			a.Invalidate()
			return map[string]any{"id": id, "label": a.PaneAt(pi).Tabs[ti].TabLabel()}, nil
		},
	},
	{
		name:   "sessions.focus",
		desc:   "Puts a tab in front, and its pane with it.",
		schema: obj(map[string]any{"id": prop("string", "The session's id.")}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			id := argStr(args, "id")
			if !a.Tabs.ShowKey(id) && !a.Show(id) {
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
		name: "sessions.find",
		desc: "Finds text in a terminal's output, or walks the matches found.",
		schema: obj(map[string]any{
			"id":   prop("string", "The session's id; the one in front when empty."),
			"text": prop("string", "What to look for; empty ends the search."),
			"step": prop("string", "next or previous to walk the matches, end to stop looking."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionByID(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			term, ok := s.Term.(*terminal.Terminal)
			if !ok {
				return nil, errors.New("sessions: the terminal is not open yet")
			}
			switch step := argStr(args, "step"); step {
			case "next":
				term.SearchNext()
			case "previous", "prev":
				term.SearchPrevious()
			case "end":
				term.EndSearch()
				a.FindOpen = false
			case "":
				text := argStr(args, "text")
				term.Search(text)
				// The bar says what is being looked for, and the field is
				// what the next keystrokes would narrow: a search started
				// from a tool looks like one started from the keyboard.
				a.FindOpen, a.FindQuery, a.FindText = text != "", text, text
			default:
				return nil, fmt.Errorf("sessions: the step is next, previous or end, not %q", step)
			}
			found := term.SearchStatus()
			return map[string]any{
				"text":      found.Text,
				"total":     found.Total,
				"selected":  found.Selected,
				"searching": found.Searching,
			}, nil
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
}
