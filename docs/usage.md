# Usage

What a person does with the window: sessions and their kinds, `~/.ssh/config`,
host keys, passwords and the vault, files over SFTP, tunnels, snippets,
triggers, history, and the control interface a script drives. The README keeps
only the name, the one-line summary, the three commands, the requirements and
the license.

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
The left rail picks what the panel shows — saved connections,
open sessions, the files of the session in front, its snippets, its
triggers, the lines typed into it — and splits the window, side by side or
one above the other; unsplitting keeps every tab, moving the ones of the
pane that goes into the one that stays. A window laid out over several
panes comes back that way, with each tab in the pane it was in, and the
dividers where they were left. The right rail acts on the terminal in
front: reconnect, clear the screen, close the tab, and unsplit. Its buttons
are drawn dim while there is no session to act on.

`New session` asks which kind: the tabs `Shell`, `SSH`, `Telnet`,
`Tcp` and `Serial` along the top, the pages of the chosen one down the left
— the session, the terminal, the window, SSH — and the page itself on the
right. `Shell` picks the program a local terminal runs; `SSH` takes name,
host, port, label (a colour for the tab), group, terminal, system, charset,
description, an SFTP toggle, the tunnels, user, key and password; `Telnet`
and `Tcp` ask only for the address, and say what they do in the clear;
`Serial` asks for the device (`COM3`) and the speed. The pages that are not
built yet say `Not built yet.` The dialog opens in a window of its own, modal to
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

`Settings… → Vault` puts a master password over the saved ones: they are
sealed with it instead (`scrypt`, then AES-GCM, so `hosts.json` says
`vault1:…` where it said the account's blob), and the password is asked for
when the window opens. It is kept in memory only: closing the window forgets
it, and the next start asks again. Turning the vault off, or changing the
password, re-seals every secret — to the account, or to the new password.

## Kinds of session

| kind | id | files | dials again | tunnels |
| --- | --- | --- | --- | --- |
| Shell | `local`, `shell:cmd` | the local disk | — | — |
| SSH | `user@host:port` | over SFTP | yes, three times | yes |
| Telnet | `user@host:port` | no | no | no |
| TCP | `tcp:host:port` | no | no | no |
| Serial | `serial:COM3` | no | no | no |

Only SSH is dialed again after a drop: the others have no key to try twice,
and a socket that was refused will be refused. Telnet answers every option
with a refusal and doubles the `0xFF` that means itself, which is enough to
talk to the servers and the appliances that still speak it. A serial port is
8 data bits, no parity, one stop bit, at the speed the form says.

## Files, local and remote

The panel's file view lists the directory of the session in front: the local
disk for a shell, the server's own directory over SFTP for an SSH session.
The bar on top goes up a directory and refreshes, and on a server it also
uploads into the directory it shows. Double-clicking a directory lists it;
right-clicking a server's file offers `Download…`. Dropping files from
explorer onto the view uploads them, each named as it was. A line under the
bar says how far a copy has come — `name 42% 1.2 KB / 3.4 MB` — and turns
red with the reason when it fails.

The search box above the list filters what a directory walk finds under the
one shown, four levels down and up to three hundred results: a home
directory has too much in it to wait for, so the walk gives up on what is
unreadable and stops when it is full.

A server's listing comes over its own connection, not the one the shell
runs on: a directory that takes forever to list delays the file view alone,
and a session that has no files at all (telnet, serial, TCP) says so at once
instead of waiting.

## Tunnels

A host's form keeps a list of them, `127.0.0.1:8080 → localhost:80` each:
an address on one side of the connection, and the address it reaches on the
other. They open with the session and close with it, and they open again when
the session dials again — a listener left behind a dead session would keep a
port taken, and the port would then refuse the reconnect.

The arrow between the two addresses is the direction, and clicking it turns
the tunnel around: `→` listens here and reaches the far side through the
server, `←` is listened on by the server and carried back to this machine,
which is how a service here is reached from there — `localhost:9000 ←
127.0.0.1:9000` reads as「服务器的 9000 端口回到本机的 9000」. A remote tunnel
needs the server to allow it (`AllowTcpForwarding`), and `forwards.list` says
`E_FORWARD_DENIED` when it does not. A SOCKS proxy reaches wherever each
client asks and always listens here, so it is given no arrow.

A tunnel that cannot open is not dropped: `forwards.list` keeps it with
`state: error`, a `code`, and the reason — `E_PORT_IN_USE` when another
program holds the port, `E_LISTEN_DENIED` when this user may not take it,
`E_FORWARD_DENIED` when the server refuses, `E_TARGET_UNREACHABLE` written on
the tunnel when a connection could not reach the far side. `forwards.stop`
closes one and leaves it on the host, `forwards.start` opens it again on the
connection the host already has; `forwards.delete` forgets it altogether.

## Snippets, triggers, history

Three things a terminal app keeps that the shell does not, all of them per
window and in `%APPDATA%\sshterm\`:

- a **snippet** is a line of text with a name, typed into the session in
  front when it is double-clicked — `df -h | head -5` under `Disk usage`;
- a **trigger** watches what a server writes, line by line, and types a line
  back when a pattern shows: ``sudo`` twice at a password prompt is the
  usual one. `Once` fires it once per session, and a match within 800 ms of
  the last one is ignored, so that the line echoed by the shell does not fire
  it a second time;
- the **history** is what was typed into each session, newest first,
  searchable, and double-clicking a line types it again.

`Broadcast` on the left rail types what you type into the server of every
pane at once, which is what a batch of hosts wants: the line goes to each
pane's current tab only, never to the tabs behind them, and never to a local
shell.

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

