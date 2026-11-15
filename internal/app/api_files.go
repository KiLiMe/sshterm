// api_files.go is the tools of the file view: open a path, search it, and
// copy to and from it.
package app

import (
	"errors"
	"fmt"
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
				a.ShowPanel(a.SideOf(ui.ViewFiles), ui.ViewFiles)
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
		name: "files.find",
		desc: "Opens (or closes) the card that looks inside files, with what to look for and where.",
		schema: obj(map[string]any{
			"open":  prop("boolean", "True to show the card, false to put it away."),
			"text":  prop("string", "What the lines must hold."),
			"path":  prop("string", "The folder to walk."),
			"types": prop("string", "The types, as *.go; empty takes all of them."),
			"run":   prop("boolean", "Start the search the boxes describe."),
		}),
		fn: func(a *App, args map[string]any) (any, error) {
			if !argBoolDefault(args, "open", true) {
				a.CloseSearch()
				return map[string]any{"open": false}, nil
			}
			a.OpenSearch()
			if v := argStr(args, "text"); v != "" {
				a.SearchText = v
			}
			if v := argStr(args, "path"); v != "" {
				a.SearchPath = v
			}
			if v := argStr(args, "types"); v != "" {
				a.SearchTypes = v
			}
			if argBool(args, "run") {
				a.RunSearch()
			}
			return map[string]any{"open": true, "text": a.SearchText,
				"path": a.SearchPath, "types": a.SearchTypes}, nil
		},
	},
	{
		name:      "files.grep",
		desc:      "Looks inside the files under a folder for the lines that hold the text.",
		offThread: true,
		schema: obj(map[string]any{
			"id":     prop("string", "The session; empty for the one in front."),
			"path":   prop("string", "The folder to walk; empty for the session's home."),
			"query":  prop("string", "The text the lines must hold."),
			"case":   prop("boolean", "Match case."),
			"hidden": prop("boolean", "Look in dot files and folders."),
			"types":  prop("string", "The types, as *.go; empty takes all of them."),
		}, "query"),
		fn: func(a *App, args map[string]any) (any, error) {
			s, err := a.sessionOnUI(argStr(args, "id"))
			if err != nil {
				return nil, err
			}
			hits, err := a.searchContents(s, argStr(args, "path"), argStr(args, "query"),
				argBool(args, "case"), argBool(args, "hidden"), argStr(args, "types"))
			if err != nil {
				return nil, err
			}
			return map[string]any{"count": len(hits), "hits": hits}, nil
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
		name: "files.pause",
		desc: "Holds a transfer the panel shows, keeping what it has already written; files.resume lets it go on.",
		schema: obj(map[string]any{
			"id": prop("number", "The transfer's id."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			a.PauseTransfer(argInt(args, "id"))
			return map[string]any{"ok": true, "paused": transferState(a.lastTransfer())}, nil
		},
	},
	{
		name: "files.resume",
		desc: "Lets a held transfer go on from where it stopped.",
		schema: obj(map[string]any{
			"id": prop("number", "The transfer's id."),
		}, "id"),
		fn: func(a *App, args map[string]any) (any, error) {
			a.ResumeTransfer(argInt(args, "id"))
			return map[string]any{"ok": true, "paused": transferState(a.lastTransfer())}, nil
		},
	},
	// files.read is the editor's reading half: the file as text, from the
	// server the file view is of or from this machine.
	{
		name: "files.read",
		desc: "Read a file of the file view's session as text.",
		schema: obj(map[string]any{
			"path": prop("string", "The file's full path."),
		}, "path"),
		fn: func(a *App, args map[string]any) (any, error) {
			path := argStr(args, "path")
			s := a.Tabs.Active()
			if s == nil {
				return nil, errors.New("files: no session is in front")
			}
			text, err := a.readFile(s, path)
			if err != nil {
				return nil, fmt.Errorf("files: %s: %w", path, err)
			}
			return map[string]any{"path": path, "text": text, "bytes": len(text)}, nil
		},
	},
	// files.edit opens the editor card on a file, which is what the file
	// view's rows do when they are picked.
	{
		name: "files.edit",
		desc: "Open a file in the editor card.",
		schema: obj(map[string]any{
			"path": prop("string", "The file's full path."),
		}, "path"),
		fn: func(a *App, args map[string]any) (any, error) {
			a.OpenEditor(argStr(args, "path"))
			return map[string]any{"open": a.EditorOpen, "path": a.EditorPath}, nil
		},
	},
	// files.write is the editor's saving half, and an upload of one file.
	{
		name: "files.write",
		desc: "Write text to a file of the file view's session.",
		schema: obj(map[string]any{
			"path": prop("string", "The file's full path."),
			"text": prop("string", "What to put in it."),
		}, "path", "text"),
		fn: func(a *App, args map[string]any) (any, error) {
			path := argStr(args, "path")
			s := a.Tabs.Active()
			if s == nil {
				return nil, errors.New("files: no session is in front")
			}
			text := argStr(args, "text")
			if err := a.writeFile(s, path, text); err != nil {
				return nil, fmt.Errorf("files: %s: %w", path, err)
			}
			a.Invalidate()
			return map[string]any{"path": path, "bytes": len(text)}, nil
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
