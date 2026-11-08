// api_snippets.go is the tools of the snippets: list, add, type and delete.
package app

import (
	"errors"
	"fmt"
)

var apiSnippets = []tool{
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
}
