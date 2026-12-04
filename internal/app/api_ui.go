// api_ui.go is the tools about what the window shows: its state, and a
// picture of it.
package app

import (
	"errors"
	"os"
	"path/filepath"
)

var apiUi = []tool{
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
				win = a.forms[formConnect]
				if win == nil {
					return nil, errors.New("the dialog is not open")
				}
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
}
