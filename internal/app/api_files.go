// api_files.go is the tools of the file view: open a path, search it, and
// copy to and from it.
package app

import (
	"errors"
	"sshterm/internal/ui"
	"time"
)

var apiFiles = []tool{
	{
		name: "files.open",
		desc: "Lists a directory of the session in front in the panel's file view: local disk for a local shell, SFTP for an SSH session.",
		// The listing comes off the window thread, so the answer comes here,
		// not in the frame.
		offThread: true,
		schema: obj(map[string]any{
			"path": prop("string", "The directory; empty lists the session's home."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			path := argStr(args, "path")
			done := make(chan ui.Files, 1)
			a.Do(func() {
				a.PanelOpen, a.PanelView = true, ui.ViewFiles
				a.filesChan = done
				a.OpenPath(path)
			})
			select {
			case f := <-done:
				return filesState(f), nil
			case <-time.After(10 * time.Second):
				return nil, errors.New("files: no listing in ten seconds")
			}
		},
	},
	{
		name:      "files.search",
		desc:      "Walks the directory the file view lists and shows what matches; an empty query lists the directory again.",
		offThread: true,
		schema: obj(map[string]any{
			"query": prop("string", "What the names must contain; empty asks for the directory."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			a.Do(func() {
				a.PanelOpen, a.PanelView = true, ui.ViewFiles
				a.SearchFiles(argStr(args, "query"))
			})
			deadline := time.Now().Add(30 * time.Second)
			for time.Now().Before(deadline) {
				time.Sleep(100 * time.Millisecond)
				st := a.filesNow()
				if !st.Searching {
					return filesState(st), nil
				}
			}
			return nil, errors.New("files: the search did not end in thirty seconds")
		},
	},
	{
		name:      "files.download",
		desc:      "Copies a file of the session in front to this machine, without asking where.",
		offThread: true,
		schema: obj(map[string]any{
			"path": prop("string", "The file on the server."),
			"to":   prop("string", "The path on this machine to write it to."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionOnUI(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if err := a.copyFile(s, argStr(args, "path"), argStr(args, "to"), true); err != nil {
				return nil, err
			}
			return map[string]any{"ok": true, "path": argStr(args, "to")}, nil
		},
	},
	{
		name: "files.cancel",
		desc: "Stops a transfer the panel shows, by the id ui.state gives it.",
		schema: obj(map[string]any{
			"id": prop("number", "The transfer's id."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			a.CancelTransfer(argInt(args, "id"))
			return map[string]any{"ok": true}, nil
		},
	},
	{
		name:      "files.upload",
		desc:      "Copies a file of this machine to the server of the session in front, without asking which.",
		offThread: true,
		schema: obj(map[string]any{
			"path": prop("string", "The file on this machine."),
			"to":   prop("string", "The path on the server to write it to."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionOnUI(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			if err := a.copyFile(s, argStr(args, "path"), argStr(args, "to"), false); err != nil {
				return nil, err
			}
			return map[string]any{"ok": true, "path": argStr(args, "to")}, nil
		},
	},
}
