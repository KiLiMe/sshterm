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
		desc: "Stacks a view in a dock, on the hosts, the sessions, the files or the transfers, or takes it out of the window.",
		schema: obj(map[string]any{
			"view": prop("string", "\"hosts\" (the default), \"sessions\", \"files\", \"snippets\", \"triggers\", \"history\", \"transfers\" or \"network\"."),
			"side": prop("string", "\"left\" (the default) or \"right\"; empty keeps the view on the side it is already on."),
			"open": prop("boolean", "Whether the view shows; true when empty."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			view := ui.ParseView(argStr(args, "view"))
			if !argBoolDefault(args, "open", true) {
				a.CloseView(view)
				a.Invalidate()
				return a.uiState()["panel"], nil
			}
			side := argStr(args, "side")
			if side != "" && ui.ParseSide(side) == "" {
				return nil, fmt.Errorf("panel: no side %q (left or right)", side)
			}
			if side == "" {
				side = a.DockOf(view)
			}
			a.ShowPanel(side, view)
			a.RememberUI()
			if view == ui.ViewHistory {
				a.RefreshHistory()
			}
			a.Invalidate()
			return a.uiState()["panel"], nil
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
