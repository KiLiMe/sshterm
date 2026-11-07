# sshterm

An SSH client in a native window: Go + [mygo](https://github.com/egoist/mygo),
with the terminal plugin's VT emulator (Ghostty's libghostty-vt). No webview,
no cgo.

## Use

```pwsh
go run ./cmd/sshterm -host example.com -user me -key ~/.ssh/id_ed25519
go run ./cmd/sshterm -host example.com -user me -password 'secret'
go run ./cmd/sshterm          # no -host: the local shell, for testing
```

The window draws its own title bar: the `File`, `View` and `Help` menus at
its left, the session in front in the middle. Once a menu shows, sliding
the pointer along the band opens the next one, as a menu bar's does. Below
it, a rail of views on the left, the panes of terminals in the middle —
each with its own tabs, and split up and down or side by side — the panel of
saved connections on the right, and a rail of actions along the right edge.

The panel lists the hosts in their groups, folded and unfolded, with a
filter, a sort by name or address, and a `+` that saves a new host. Clicking
a host only chooses it in the panel, without opening or switching anything;
double-clicking opens a login in a new tab, and the tabs of one entry are numbered
(1, 2, 3), so several sessions of a host stay apart. Right-clicking one
edits or deletes it. Above the hosts, `Shell sessions` holds the local terminal — the shell the
window opens for `默认终端`, with the program it runs (`pwsh`) beside it —
and `cmd` and `powershell`, each opened by a double click in a tab of its own;
another double click opens another, and the shell the local terminal already runs is not
listed twice. The row of the session in front is highlighted; the row last
clicked keeps a pressed shade while the pointer rests on it; an entry with tabs open behind it shows its count (`×2`).
When the tabs outgrow the strip it scrolls sideways, with the wheel or a
touchpad, and a tab opened in front scrolls into view.
Right-clicking the panel's empty
space offers `New session (N)` and `Import (I)`, the imports dimmed for now.
The left rail switches the panel between hosts and
open sessions, and splits the window; unsplitting keeps every tab, moving
the ones of the pane that goes into the one that stays. The right rail acts
on the terminal in front: reconnect, clear the screen, close the tab, and
unsplit. Its buttons are drawn dim while there is no session to act on.

`New session` is the frame the kinds of session will grow in: the tabs
`Shell`, `SSH`, `Telnet`, `Tcp` and `Serial` along the top, the pages of the
chosen one down the left — the session, the terminal, the window, SSH — and
the page itself on the right. Only `SSH` is built, and of its pages only
`Session`: name, host, port, label (a colour for the tab), group, terminal,
system, charset, description, an SFTP toggle, user, key and password. The
rest say `Not built yet.` The dialog opens in a window of its own, modal to
the main one, so it can be moved anywhere, past the edge of the screen too,
and it reopens where it was left; the page scrolls when the window is short.

Typing keeps going to the terminal: a click on the band, the rails or the
panel's empty space takes the keyboard away, so the terminal takes it back
at the end of the pass — unless a dialog, a menu or the panel's filter has
it.

The interface is English or Chinese, Chinese by default on a Chinese
Windows and switchable under `Settings…`; the choice goes to
`%APPDATA%/sshterm/settings.json`.

`Settings…` also says what the window opens with: nothing (`无会话`), the
tabs it had when it was last closed (`上次会话`), or a local shell
(`默认终端`). The remembered tabs are saved beside the settings, as ids —
`local`, `shell:cmd`, or a host's — one entry per tab, so a window closed
with three `cmd` tabs reopens with three; a session that cannot be opened any
more (a host that was deleted) is simply skipped. `上次会话` is the default,
which on a fresh profile means an empty window.

Flags still open a session at startup, whatever the setting says:

| flag | meaning |
| --- | --- |
| `-host` | SSH host; empty runs the local shell |
| `-port` | SSH port, default 22 |
| `-user` | SSH user; default is the current user |
| `-key` | private key file; default `~/.ssh/id_ed25519`, then `id_rsa`, `id_ecdsa` |
| `-password` | password, used when no key works |
| `-insecure-hostkey` | accept any host key (testing only) |
| `-mcp` | serve the control interface on this address, as `127.0.0.1:7337` |
| `-mcp-stdio` | serve it on stdin and stdout, as an MCP client expects |
| `-capture` | write a PNG of the window and quit |

## ~/.ssh/config

The host field takes what `ssh` takes: a name, or an alias from
`~/.ssh/config`. From that file it reads `HostName`, `User`, `Port`,
`IdentityFile`, and `ProxyJump` (`github.com/kevinburke/ssh_config` does the
parsing and matching). What a flag or the form says wins over the file. A
jump host is dialed first, and the target reached through a `direct-tcpip`
channel, as `ssh -J` does; it reuses the same credentials and is itself
resolved through the file.

## Host keys

Host keys are checked against `~/.ssh/known_hosts`. An unknown host brings a
dialog with the key's fingerprint and a `Trust and connect` button that appends
it to `known_hosts`, the way OpenSSH does. A key that changed for a host that
is already recorded is an error, never a prompt. `-insecure-hostkey` turns the
check off for one run; it is not saved.

## Passwords

A password typed into the form is used for that connection and dropped.
With `Remember passwords` on — in `Settings…`, or the checkbox of the
password prompt — it is instead encrypted with `CryptProtectData` and kept
in `hosts.json` as the host's `secret`. Only the same Windows account on the
same machine can decrypt it, so a copied `hosts.json` is useless elsewhere;
on other systems the app does not keep passwords at all.

When the server wants a password and the key does not satisfy it, the dialog
asks for one; a rejected password comes back with the reason instead of
retrying silently.

## Files

| file | what |
| --- | --- |
| `cmd/sshterm/main.go` | the flags, and `app.Run` |
| `internal/app/run.go` | `Options`, and the window: what it loads at start and wires |
| `internal/app/app.go` | `App`: the state, the window, and the title it keeps |
| `internal/ui/chrome.go` | the band at the top: menus, the session's name, the drag area |
| `internal/ui/rail.go` | the two rails of icons: views on the left, actions on the right |
| `internal/ui/view.go` | the frame: band, rails, panes, panel, and the dialogs over it |
| `internal/app/panes.go` | the panes and their tabs: open, split, close, find, reconnect |
| `internal/ui/panel.go` | the panel: the groups of hosts, the filter, the sort |
| `internal/ui/menu.go` | the `File`, `View` and `Help` menus of the band |
| `internal/app/api.go` | the control interface: the tools, and what each does |
| `internal/app/mcp.go` | the tools as a Model Context Protocol server, over HTTP and stdio |
| `internal/ui/icons.go` | the Remix Icon set, embedded, and the icon button |
| `internal/ui/dialogs.go` | the modals: the new-session dialog, the host list, password/host-key question, settings, about |
| `internal/app/actions.go` | what a click does: open/edit/delete a host, submit the form, keep a password |
| `internal/app/conn.go` | sessions: dial, start, close, and `failConn` |
| `internal/app/ssh.go` | `*ssh.Session` as the terminal's `Conn`, keys, `~/.ssh/config`, ProxyJump, known_hosts, TOFU |
| `internal/app/store.go` | the names the app uses for the packages below |
| `internal/store/` | what is remembered between runs: `Host` (with its `group`), `hosts.json`, `settings.json`, `Protect`/`Unprotect` (DPAPI) |
| `internal/i18n/` | `T`, the English-to-Chinese table, and the language of the system |
| `internal/ui/` | the window's drawing: `State`, the `Actions` it calls back, the frame, the dialogs |
| `internal/session/` | the tabs: a `Session` (host, terminal, title, closed), a `Pane`, and the `Set` that splits them |

## How it works

`plugins/terminal` takes a `Conn io.ReadWriteCloser` instead of starting a
program, and calls `Resize(cols, rows int) error` on it when the window
changes size. `ssh.go` adapts an `*ssh.Session` to exactly that:

```go
func (c *sshConn) Read(p []byte) (int, error)  { return c.in.Read(p) }
func (c *sshConn) Write(p []byte) (int, error) { return c.out.Write(p) }
func (c *sshConn) Resize(cols, rows int) error { return c.sess.WindowChange(rows, cols) }
```

A failed connection is shown inside the terminal (`failConn`), so the message
stays visible instead of a window that closes at once.

The terminal answers a program's color questions (OSC 4, 10, 11, 12), so
`start` hands it the theme up front — `terminal.LightTheme()` or
`DarkTheme()`, following the window — instead of letting the first frame set
it, which left early questions answered with the plugin's own defaults.

## Control interface

`sshterm -mcp 127.0.0.1:7337` serves the window to a script or an AI: the
same actions a person clicks, as JSON, so a test can open a host, type into
it, split the window and look at what happened. It speaks the Model Context
Protocol, so a client that knows MCP drives it without an adapter.

| path | what |
| --- | --- |
| `GET /health` | whether the app is up, and how many tools there are |
| `GET /tools` | the tools, with the JSON schema of what each takes |
| `POST /call` | one tool: `{"name": "sessions.read", "arguments": {}}` → `{"ok": true, "result": …}` |
| `POST /mcp` | JSON-RPC 2.0: `initialize`, `tools/list`, `tools/call`, `ping` |

`sshterm -mcp-stdio` serves the same protocol on the standard input and
output, one message a line, which is what an MCP client starts a server
with:

```json
{
  "mcpServers": {
    "sshterm": {
      "command": "sshterm.exe",
      "args": ["-mcp-stdio"]
    }
  }
}
```

From a shell, the plain endpoint is the quick one:

```pwsh
$env:APPDATA  # a scratch one keeps the real hosts out of it
Invoke-RestMethod -Uri http://127.0.0.1:7337/call -Method Post `
  -ContentType application/json `
  -Body '{"name":"sessions.input","arguments":{"text":"Get-Date","enter":true}}'
```

The tools: `ui.state`, `ui.capture`, `hosts.list`, `hosts.add`,
`hosts.delete`, `sessions.list`, `sessions.open`, `sessions.close`,
`sessions.focus`, `sessions.input`, `sessions.read`, `sessions.clear`,
`layout.split`, `layout.unsplit`, `panel.show`, `panel.query`, `panel.sort`,
`settings.get`, `settings.set`, `dialog.open`, `dialog.close`, `form.fill`,
`form.submit`. `sessions.open` takes a host's id, `local` for the local
shell, or `shell:cmd` and `shell:powershell` for a named one; `"new": true`
opens another tab even when one is open. `sessions.list` answers each tab's
key in `id` and its panel entry in `profile`, and the other `sessions.*`
calls take either. Every call
runs on the window's thread, as a click does, and
answers when the interface has caught up, so `ui.state` and `ui.capture`
show the change a call made.

The interface types into terminals and runs what they run, so it listens on
loopback and only when the flag says so. It has no other guard: a program
on the same machine that can reach the port can drive the window.

## Build

`go run` downloads the native terminal library into the user cache. It runs
the app as a console program, which is what a development run wants: the
log stays in the terminal it was started from.

A built app is a window and has no console of its own, so the build sets the
Windows GUI subsystem. A plain `go build` would leave the default console
one, and the black window of it sits behind the app when it is started from
Explorer:

```pwsh
go build -ldflags "-H windowsgui" -o sshterm.exe ./cmd/sshterm
```

A package for distribution needs the CLI, which puts the library in the app;
`go tool mygo build` passes the same flag by itself:

```pwsh
go tool mygo build      # or: go run github.com/egoist/mygo/cmd/mygo@latest build
```

`mygo.json` holds the app name, identifier and version for packaging, and
`main` says where the program's `main` package is (`./cmd/sshterm`).

## Not done yet

What the app does today and what is planned is in `docs/roadmap.md`; the
rough edges, with the reason behind each, are in `docs/todo.md`. The short
version:

- passphrase-protected keys and ssh-agent, so `ProxyJump` still needs a key
  without a passphrase, or the jump host's password
- Zmodem, and dragging a file out of the panel to the desktop
- search inside a terminal's output, and completion for anything but the
  lines this app remembers
- a tree of sessions rather than the groups the panel lists
- remote (`-R`) and dynamic (`-D`) forwarding; only `-L` is there, one
  tunnel per line in a host's form
- remembering the window's size and place
