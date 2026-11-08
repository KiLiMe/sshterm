// api_triggers.go is the tools of the triggers: list, add, delete.
package app

import (
	"errors"
	"fmt"
	"sshterm/internal/store"
)

var apiTriggers = []tool{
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
}
