# Usage

## First connection

1. From the start page, choose **New connection…** and select **SSH**.
2. Enter the host and user. Supply a key file or a password if needed. The host field takes an OpenSSH alias.
3. Choose **Save and connect** to store the connection and open it, or **Save only** to keep it without dialing. If a host-key prompt appears, verify the fingerprint first. [Host keys](#host-keys)

Reopen a saved connection by clicking it on the start page or double-clicking it in **Saved connections**. **Local shell** opens your default shell, or the program chosen in Session settings. To bring in the names in `~/.ssh/config`, choose **Tools → Import SSH config…**. [Import](#import-from-openssh) · [Files](#files-and-transfers) · [Tunnels](#tunnels)

## The main window

`F11` (or 专注模式 on the band) draws the page alone: no menus, no docks, no status bar, with a 24-high strip naming the key and holding the way back. The tab strips stay.

The menu bar has seven menus, and every row on them does something:

| menu | holds |
| --- | --- |
| `Session` | new connection, local shell, reconnect, disconnect one, close tab, save session as a new one, logging (start/stop/open the folder), preferences, quit |
| `Search` | files under a folder, the session's history |
| `Go` | next/previous tab, the two panels that find things |
| `View` | what a panel lists, the two colour picks |
| `Tools` | command palette, a tunnel, this machine's shells again, send a file, import `~/.ssh/config` |
| `Window` | the three docks, the split |
| `Help` | about, the project's page |

Once a menu shows, sliding along the band opens the next one. Below the band: a dock of panels on the left, the terminals in the middle (each pane with its own tabs, split side by side or top and bottom), a dock on the right, a third one along the bottom. The status bar says what the session in front is doing, how it reaches its host, its size in cells (`106 × 26`), and how many sessions the window holds.

The panel lists hosts in their groups with a filter, a sort by name or address, and a `+` that saves a new host. A click only selects; a double click opens a login in a new tab, and tabs of one host are numbered (1, 2, 3). Right-clicking a host edits or deletes it; right-clicking empty space offers **New session (N)**. Above the hosts, `Shell sessions` holds the local terminal and the shells this machine has (`cmd`/`powershell` on Windows, whatever `$SHELL` and `/etc/shells` name elsewhere), never one that is not installed or cannot run in a tab (`git-shell`, `rbash`). The row of the session in front is highlighted, and an entry with tabs behind it shows its count (`×2`).

The three docks hold saved connections, open sessions, files, snippets, triggers, history and transfers. **View → Panel** shows or hides one view; the gear in a panel header switches views, splits the panel or moves it to another dock; **Panes** hides a whole dock. A narrow window shrinks the side docks to leave the workspace room, and they return to their saved widths. **Tunnels** (or `Ctrl+T`) opens the tunnel window.

To split the workspace, use the tab's right-click menu; unsplitting keeps every tab and moves the tabs of the pane that goes into the one that stays. A window laid out over several panes comes back that way. That menu also holds reconnect, clear and close.

`New session` asks which kind first — `Shell`, `SSH`, `Telnet`, `Tcp`, `Serial` — then the pages down the left (session, terminal, window, SSH) and the page on the right. `Shell` picks the program a local terminal runs. `SSH` takes name, host, port, label (a colour for the tab), group, terminal, system, charset, description, an SFTP toggle, the tunnels, user, key and password. `Telnet` and `Tcp` ask only for the address and say they run in the clear. `Serial` asks for the device (`COM3`) and the speed. Pages that are not built say `Not built yet.` The form is its own window and remembers where it was.

The `Host` box parses an address the way `ssh` does: `example.com`, `me@example.com`, `example.com:2222`, `me@example.com:2222`, `[::1]:22` (and a bare `::1`). What the address names fills the `User` and `Port` boxes, so pasting a line from a shell is enough. When a part is written twice with two answers — the address says `me`, the user box says `root` — the form says so instead of picking one. `example.com:abc` is refused here rather than at the name lookup. `Telnet` and `Tcp` have no user, so their `Host` refuses an `@`.

Typing keeps going to the terminal: a click on the band, a panel or empty panel space takes the keyboard away for the rest of the pass, unless a dialog, a menu or the panel's filter holds it.

The interface is English or Chinese (Chinese by default on a Chinese Windows), switched under `Settings…` and remembered in `settings.json`. `Settings…` also says what the window opens with: nothing (`无会话`), the tabs it had when it was last closed (`上次会话`), or a local shell (`默认终端`). Remembered tabs are saved as ids — `local`, `shell:zsh`, or a host's — one entry per tab, and a session that cannot be opened any more is skipped. `无会话` is the default.

`Settings… → 重新连接 → 自动重连` is off unless ticked (ADR-43): a session that drops keeps its tab and the bar over it with `重新连接`, and nothing dials behind your back. Ticked, it dials again after 2s, 5s and 10s, then gives up with the same bar.

A session you want to end without losing the screen: `会话 → 断开会话` closes the connection and keeps the tab, its scrollback and a bar saying `已断开`, so `重新连接` dials in the same place. Unlike a dropped link, it is not redialed by itself (ADR-71). `会话 → 保存会话` opens the new-connection window already filled in from the session in front (protocol, address, program, `连接后直接开始`), the name suffixed ` - 副本`, and credentials left on the entry they belong to. `会话 → 开始记录` / `停止记录` keep what the session reads in a file under `logs/` of the profile; `打开日志文件夹` shows where (same switch as `设置 → 常规 → 日志`).

`Settings… → 高级 → 重新探测` asks this machine for its shells again — the panel's rows are written once, so a shell installed later shows up only here. It says what it found (`这台机器有 4 个壳，新增 1 个。`) and keeps earlier rows in step: a shell that moved gets its new path, a shell that is gone is hidden, and names, groups, arguments and folders are left alone. Hiding is not deleting: the card names the hidden rows and offers `删掉这些行`, which is the only thing that drops them from `hosts.json`.

`Settings… → 高级` also says where the files are (设置目录 opened in Explorer, 程序目录) and can start over: `删除并重启` deletes `settings.json` and restarts, which writes defaults and probes again. It asks first — the button turns into a question with a 取消 beside it, and only the second click deletes. Hosts, snippets and the workspace are other files and are left alone.

Pass `-host` to open an SSH connection at startup; omit it to use the startup setting.

| flag | meaning |
| --- | --- |
| `-host` | SSH host or OpenSSH alias |
| `-port` | SSH port, default 22 |
| `-user` | SSH user; default is the current user |
| `-key` | private key file; default `~/.ssh/id_ed25519`, then `id_rsa`, `id_ecdsa` |
| `-password` | password, used when no key works |
| `-insecure-hostkey` | accept any host key (testing only) |
| `-mcp` | serve the control interface on this address, as `127.0.0.1:7337` |
| `-mcp-stdio` | serve it on stdin and stdout, as an MCP client expects |
| `-capture` | write a PNG of the window and quit |

## Import from OpenSSH

The host field takes what `ssh` takes: a name, or an alias from `~/.ssh/config`. From that file it reads `HostName`, `User`, `Port`, `IdentityFile` and `ProxyJump` (`github.com/kevinburke/ssh_config` parses and matches). What a flag or the form says wins over the file. A jump host is dialed first and the target reached through a `direct-tcpip` channel, as `ssh -J` does; it reuses the same credentials and is itself resolved through the file.

To bring the file's hosts in as connections, choose **Tools → Import SSH config…**. A window reports what came of it — the file it read, each host it added with the name and address the panel shows — or why it added none (`the file is not there`, or every name is already saved). It keeps the names the file gives and leaves the ones you saved alone. The control tool `hosts.import` does the same work without a window, since a script reads the answer.

## Host keys

Host keys are checked against `~/.ssh/known_hosts`. An unknown host brings a dialog with the fingerprint and a `Trust and connect` button that appends it, the way OpenSSH does. A changed key brings both fingerprints — the file's and the server's — and a `Replace the saved key and connect` button that drops every line for that host (the old file is kept as `known_hosts.old`), appends the new key and connects. `-insecure-hostkey` turns the check off for one run only.

## Passwords

A password typed into the form is used for that connection and dropped. With `Remember passwords` on — in `Settings…`, or the box on the password prompt — it is sealed and kept in `hosts.json` as the host's `secret`. What seals it depends on the system: on Windows `CryptProtectData`, so only the same Windows account on the same machine can read it; elsewhere (`loc1:…`) AES-GCM under 32 random bytes in `secret.key` beside the other files, so a copied `hosts.json` alone is useless while a copy of the whole folder carries the key along — the same trust as the ssh key kept there (ADR-65).

When the server wants a password and the key does not satisfy it, the dialog asks for one; a rejected password comes back with the reason instead of retrying silently.

`Settings… → Vault` puts a master password over the saved ones: they are sealed with it instead (`scrypt`, then AES-GCM, so `hosts.json` holds `vault1:…`), and it is asked for when the window opens. It is kept in memory only: closing the window forgets it. Turning the vault off, or changing the password, re-seals every secret.

## Kinds of session

| kind | id | files | dials again | tunnels |
| --- | --- | --- | --- | --- |
| Shell | `local`, `shell:zsh` | the local disk | — | — |
| SSH | `user@host:port` | over SFTP | yes, three times | yes |
| Telnet | `user@host:port` | no | no | no |
| TCP | `tcp:host:port` | no | no | no |
| Serial | `serial:COM3` | no | no | no |

Only SSH is dialed again: the others have no key to try twice, and a socket that was refused will be refused. Telnet answers every option with a refusal and doubles the `0xFF` that means itself, which is enough for the servers and appliances that still speak it. A serial port is 8 data bits, no parity, one stop bit, at the speed the form says.

## Files and transfers

The file view lists the directory of the session in front: the local disk for a shell, the server's own directory over SFTP for an SSH session. With no session it asks you to open one. If the server rejects or closes the SFTP subsystem, the panel shows **SFTP unavailable** (with **Retry SFTP** and **Error details**); the terminal uses a separate connection either way.

The bar goes up a directory and refreshes, and on a server also uploads into the directory shown. Double-click a directory to list it, or a recognized text file to open the editor; right-clicking a server's file offers `Download…`. Each row carries the time it was written beside its size, and the foot counts the rows and which is chosen (`13 items · 1.2 MB · 3/13`). Dropping files from a file manager uploads them.

The search box walks the directory shown, four levels down and up to three hundred results: a home directory has too much in it to wait for, so the walk gives up on what is unreadable and stops when full. Right-click a result and choose **Show in folder** to open its parent directory and select it. Clearing the search restores the previous listing. Refresh reloads the directory and keeps the selected name if it still exists.

**Search → Search in files** searches file contents. Click a match to open the file at that line. Use **Save** or `Ctrl+S` to write to the session that supplied the file.

Click **Transfers** in the status bar for per-file progress, errors, pause, resume and cancel. The summary includes unfinished copies and their overall progress. If a file's size is unknown, it shows bytes copied. In focus mode the same control appears at the top and returns you to the workspace when clicked.

A server's listing comes over its own connection, not the one the shell runs on: a slow directory delays only the file view, and a session with no files at all (telnet, serial, TCP) says so at once instead of waiting.

## Tunnels

A host keeps a list of them, `127.0.0.1:8080 → localhost:80` each: an address on one side of the connection and the address it reaches on the other. A tunnel is made stopped — taking a port is something the user asks for — unless it was told to open with the program. It runs on a **link of its own** (one SSH connection per host, dialed for the tunnels and never shown as a tab), so it runs with no tab open, outlives the tab that was there, and closes with the last tunnel that used it. Reconnects leave it alone; only Stop closes it.

The arrow is the direction, and clicking it turns the tunnel around: `→` listens here and reaches the far side through the server; `←` is listened on by the server and carried back here — `localhost:9000 ← 127.0.0.1:9000` reads as「服务器的 9000 端口回到本机的 9000」. A remote tunnel needs `AllowTcpForwarding` on the server, and `forwards.list` says `E_FORWARD_DENIED` when it does not. A SOCKS proxy reaches wherever each client asks and always listens here, so it has no arrow.

A tunnel that cannot open is not dropped: `forwards.list` keeps it with `state: error`, a `code` and the reason — `E_PORT_IN_USE` when another program holds the port, `E_LISTEN_DENIED` when this user may not take it, `E_FORWARD_DENIED` when the server refuses, `E_TARGET_UNREACHABLE` when a connection could not reach the far side, `E_NO_LINK` when the host could not be reached, `E_NO_CREDS` when the host keeps no key and no password. `forwards.stop` closes one and leaves it on the host; `forwards.start` opens it again (dialing the link first, answering `state: dialing` until it is up); `forwards.delete` forgets it; `forwards.auto` says whether the program opens it at startup, and `forwards.add` makes one that does not unless asked. Pressing `Start` on a tunnel that answered `E_NO_CREDS` asks for the password and then opens the tunnel, without ever opening a tab (ADR-66).

**Tunnels** on the menu bar (or `Ctrl+T`) opens one window for all of them: the list on the left, grouped by the host that carries each, saying its name, its address (`127.0.0.1:8080 → localhost:80`, by the port the system actually gave it), and what it is doing (`Listening`, `Stopped`, or the reason it failed); the form for one tunnel on the right. Pressing a row puts that tunnel in the form; pressing the row already in it changes nothing. The glyph at the end of a row starts (`▶`) and stops (`■`) without touching the form. Under the list, `+` is a menu — a new tunnel, or a copy of the one in the form, which comes with the next free port since a host keeps one tunnel per address; both are written on the host at once and picked, so a tunnel exists before anything is typed into it. A new row is given only its address, on this machine's first free port: name, target port and target address stay empty (a grey `80` in a box nobody typed in reads as a choice already made). `−` deletes the one in the form at once, no question asked; `↑`/`↓` move it in its host's run, which is the order the host opens them in.

Under the form, on the far side from its one button, is the window's own switch: `Start all` starts every tunnel that has what it takes to listen (one that is still being made is skipped), and `Stop all` stops every one that listens or is waiting for its link, giving each host's link back. It never asks for a password — a host with no key and nothing kept says `E_NO_CREDS` on its rows, and pressing `▶` on one of them is the press that asks (ADR-66/83). It reads `Stop all` whenever anything listens, since stopping is the smaller loss.

The form holds a name, the host that carries the tunnel, the kind (local, remote or SOCKS5, each card saying which side listens), the port it listens on (`0` lets the system pick), the address it reaches, whether it listens on `127.0.0.1` only or every interface, and whether it opens when the program starts. One button, `Close`, keeps what the form says and closes the window (Escape and the title bar's ✕ are the same door); picking another row, `+`, a copy or `−` writes the form first, so a change is never dropped without a word, and there is no second way to leave a change unkept. With no row picked the form is greyed out and says how a tunnel is made. A tunnel that is already saved stays open on the reason it could not be written, so the change is not lost, and one that is listening cannot be changed — `■` on its row stops it first.

A tunnel that has not been filled in is kept all the same: its row says `Not finished` and its `▶` is greyed out, since there is no address to listen on yet. A port that is not a number is refused on the spot, with the reason under the form. Deleting a host takes its tunnels with it, and one host's tunnels cannot be carried by another's link. `Open it when sshterm starts` is read at the program's start, never by a save: `OK` writes the choice and the tunnel stays `Stopped`, with `Start` on its status line the only way to open it now (so a save never asks for a password). Tunnels saved before the box existed carry no `auto` at all and still read as on.

## Snippets, triggers, history

Three things a terminal app keeps that the shell does not, all per window and in the profile folder:

- a **snippet** is a line of text with a name, typed into the session in front when double-clicked — `df -h | head -5` under `Disk usage`;
- a **trigger** watches what a server writes, line by line, and types a line back when a pattern shows: `sudo` twice at a password prompt is the usual one. `Once` fires it once per session, and a match within 800 ms of the last one is ignored, so the line echoed by the shell does not fire it twice;
- the **history** is what was typed into each session, newest first, searchable, and double-clicking a line types it again.

A trigger's line goes straight at the server, past the terminal: it is not the person typing, so it is neither history nor a log line.

## Control interface

`sshterm -mcp 127.0.0.1:7337` serves the window to a script or an AI: the same actions a person clicks, as JSON, so a test can open a host, type into it, split the window and look at what happened. It speaks the Model Context Protocol, so an MCP client drives it without an adapter.

| path | what |
| --- | --- |
| `GET /health` | whether the app is up, and how many tools there are |
| `GET /tools` | the tools, with the JSON schema of what each takes |
| `POST /call` | one tool: `{"name": "sessions.read", "arguments": {}}` → `{"ok": true, "result": …}` |
| `POST /mcp` | JSON-RPC 2.0: `initialize`, `tools/list`, `tools/call`, `ping` |

`-mcp-stdio` serves the same protocol on stdin and stdout, one message a line — what an MCP client starts a server with:

```json
{"mcpServers": {"sshterm": {"command": "sshterm.exe", "args": ["-mcp-stdio"]}}}
```

From a shell, the plain endpoint is the quick one:

```pwsh
$env:APPDATA  # a scratch one keeps the real hosts out of it
Invoke-RestMethod -Uri http://127.0.0.1:7337/call -Method Post `
  -ContentType application/json `
  -Body '{"name":"sessions.input","arguments":{"text":"Get-Date","enter":true}}'
```

The tool table is generated by the program (`go run ./cmd/toolsmd -write docs/api-tools.md`), and that file's header carries how many there are; do not repeat the count elsewhere. Every call runs on the window's thread, as a click does, and answers when the interface has caught up, so `ui.state` and `ui.capture` show what a call changed.

The interface types into terminals and runs what they run, so it listens on loopback and only when the flag says so. It has no other guard: a program on the same machine that can reach the port can drive the window.

## A portable copy

Put an empty `data/` directory beside the program and the whole profile stays in it: hosts, settings, snippets, triggers, history, the vault, the session logs, and the two files mygo keeps for the window (the language, and where it was last placed). The folder can be copied to another machine; the vault asks for its password there.

Two things stay out of it, on purpose: `~/.ssh/known_hosts` (and `~/.ssh/config`, which is only read) — host keys are shared with `ssh`, so trusting a host in one place trusts it in both — and the GPU driver's cache (`mesa_shader_cache` under `$XDG_CACHE_HOME` on Linux).

Without `data/` the same program keeps everything in `%APPDATA%\sshterm\` (Linux: `~/.config/sshterm/`). The line `运行方式` on the 关于 card says which one this copy is doing, and both `scripts/build.ps1` and `scripts/build.sh` make a portable copy by creating `data/` beside the build.

On a Linux desktop `./scripts/build.sh --install` puts that build in `~/.local/opt/sshterm/` with a menu entry under `~/.local/share/applications/`. That copy is **not** given a `data/` directory, so its profile lives in `~/.config/sshterm/` (ADR-64).
