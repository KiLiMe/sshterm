// api_history.go is the tools of the typed lines: list, type one and
// forget them.
package app

import (
	"errors"
)

var apiHistory = []tool{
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
}
