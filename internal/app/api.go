// api.go is the control interface: the tools a script or an AI calls to
// drive the window, and what they answer. A call runs on the window's
// thread, as a click does, and reports what it changed or found.
package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"sshterm/internal/layout"
	"sshterm/internal/session"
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
var tools = joinTools(
	apiUi,
	apiHosts,
	apiSessions,
	apiLayout,
	apiFiles,
	apiTunnel,
	apiSnippets,
	apiTriggers,
	apiHistory,
	apiVault,
	apiWindowtools,
)

// joinTools gathers one list per area into the one list the window answers,
// so a tool is written next to the others of its kind.
func joinTools(parts ...[]tool) []tool {
	var all []tool
	for _, p := range parts {
		all = append(all, p...)
	}
	return all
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
		// A tool may have moved the panel or the rail: keep what it left.
		a.RememberUI()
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
	pi, ti := a.Tabs.Find(id)
	if pi >= 0 {
		return a.Tabs.Panes[pi].Tabs[ti], nil
	}
	// An entry's id names the first tab opened from it, so a call that
	// knows only the entry still reaches a session.
	if pi, ti := a.Tabs.FindProfile(id); pi >= 0 {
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
		"paused": t.Paused, "speed": t.Speed,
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
		"title":     a.TitleText(),
		"panes":     panes,
		"layout":    a.Tabs.Layout,
		"split":     a.splitName(),
		"panel":     map[string]any{"open": a.PanelOpen, "view": view, "query": a.Query, "sort": a.SortBy, "selected": a.Selected, "dock": a.PanelDock, "docks": a.Docks(), "dockLeftWidth": ui.ClampDockWidth("left", a.DockLWidth), "dockRightWidth": ui.ClampDockWidth("right", a.DockRWidth)},
		"files":     files,
		"transfers": transfersState(a.Transfers),
		"palette": map[string]any{
			"open":  a.PaletteOpen,
			"query": a.PaletteQuery,
			"at":    a.PaletteAt,
		},
		"transfer":     transferState(a.lastTransfer()),
		"session_open": a.SessionOpen,
		"session":      a.sessionState(),
		"dialog":       a.DialogName(),
		"dialog_tab":   a.NewTab,
		"dialog_page":  a.NewSection,
		"menu":         a.MenuName(),
		"lang":         lang(),
		"dark":         a.Dark,
		"broadcast":    a.Broadcast,
		"snippets":     a.snippetState(),
		"triggers":     a.triggerState(),
		"history":      historyState(a.State.History),
		"vault":        a.vaultState(),
	}
}

// hostView is a host as a tool answers with it.
func (a *App) hostView(h host) map[string]any {
	return map[string]any{
		"id": h.ID(), "name": h.Name, "host": h.Host, "port": h.DialPort(),
		"user": h.User, "group": h.Group,
		"color": h.Color, "terminal": h.Terminal, "system": h.System,
		"charset": h.Charset, "description": h.Description, "sftp": h.SFTP,
		"kex": h.Kex, "mac": h.Mac, "cipher": h.Cipher, "host_key": h.HostKey,
		"protocol": h.Protocol, "serial": h.Serial, "baud": h.Baud,
		"data_bits": h.SerialDataBits(), "parity": h.SerialParityName(),
		"stop_bits": h.SerialStopName(),
		"command":   h.Command, "args": h.Args, "dir": h.Dir, "tags": h.Tags,
		"key": h.Key != "", "password": a.secretOf(h) != "",
		"open": a.Tabs.Has(h.ID()),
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
		if p := a.Tabs.At(i); p != nil {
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

// byNameOrIndex is where a tool's "name" or "index" argument points, or -1
// when it names nothing: the name wins, and an index is taken as it is, for
// the caller to refuse with its own words.
func byNameOrIndex[T any](list []T, args map[string]any, nameOf func(T) string) int {
	if name := argStr(args, "name"); name != "" {
		for i, it := range list {
			if nameOf(it) == name {
				return i
			}
		}
		return -1
	}
	if n, ok := args["index"].(float64); ok {
		return int(n)
	}
	return -1
}
