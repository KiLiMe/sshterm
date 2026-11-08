// api_layout.go is the tools that shape the window: the panes, the
// workspace, and the panel.
package app

import (
	"errors"
	"fmt"
	"sshterm/internal/ui"
)

var apiLayout = []tool{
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
			view := ui.ParseView(argStr(args, "view"))
			if !argBoolDefault(args, "open", true) {
				a.CloseView(view)
				a.Invalidate()
				return a.uiState()["panel"], nil
			}
			edge := ui.DockName(argStr(args, "side"))
			if argStr(args, "side") == "" {
				edge = a.SideOf(view)
			}
			if !ui.EdgeName(edge) {
				return nil, fmt.Errorf("panel: no side %q", edge)
			}
			a.ShowPanel(edge, view)
			if view == ui.ViewHistory {
				a.RefreshHistory()
			}
			a.Invalidate()
			return a.uiState()["panel"], nil
		},
	},
	{
		name: "panel.labels",
		desc: "Writes the name under each rail button, or takes the names away again.",
		schema: obj(map[string]any{
			"on": prop("boolean", "True for the names, false for the icons alone."),
		}, "on"),
		fn: func(a *App, args map[string]any) (any, error) {
			a.RailLabels = argBool(args, "on")
			a.RememberUI()
			a.Invalidate()
			return map[string]any{"labels": a.RailLabels}, nil
		},
	},
	{
		name: "panel.icons",
		desc: "Puts one view's button and its panel on an edge of the window.",
		schema: obj(map[string]any{
			"view": prop("string", "hosts (the default), sessions, files, snippets, triggers or history."),
			"side": prop("string", "left-top (the default), left-bottom, right-top or right-bottom."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			view := ui.ParseView(argStr(args, "view"))
			side := argStr(args, "side")
			if side == "" {
				side = "left"
			}
			if !ui.EdgeName(side) {
				return nil, fmt.Errorf("panel: no side %q", side)
			}
			a.PutRail(view, side)
			a.RememberUI()
			a.Invalidate()
			return map[string]any{"view": ui.ViewName(view), "side": a.SideOf(view), "panel": a.PanelDock}, nil
		},
	},
	{
		name: "panel.dock",
		desc: "Moves the panel on show to an edge of the window.",
		schema: obj(map[string]any{
			"dock": prop("string", "left-top (the default), left-bottom, right-top or right-bottom."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			dock := ui.DockName(argStr(args, "dock"))
			if !ui.EdgeName(dock) {
				return nil, fmt.Errorf("panel: no dock %q", dock)
			}
			a.PutRail(a.PanelView, dock)
			a.RememberUI()
			a.Invalidate()
			return map[string]any{"dock": a.PanelDock, "panels": a.Edges()}, nil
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
}
