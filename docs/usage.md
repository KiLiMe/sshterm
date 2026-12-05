# Usage

## First connection

1. From the start page, choose **New connection…** and select **SSH**.
2. Enter the host and user. Supply a key file or a password if needed. You can use an OpenSSH alias in the host field.
3. Choose **Save** to store the connection and open it. If a host-key prompt appears, verify the fingerprint before choosing **Trust and connect**. [Host keys](#host-keys)

To reopen a saved connection, click it on the start page or double-click it in **Saved connections**. Choose **Local shell** to open your default shell or the program selected in Session settings. Its tab and window title use the program name until the program supplies a title or you rename the tab. To bring in the hosts `~/.ssh/config` names, choose **Tools → Import SSH config…**; a window lists the hosts it added, so you can see what came in before you close it. [Import from OpenSSH](#import-from-openssh) · [Files and transfers](#files-and-transfers) · [Tunnels](#tunnels)

## The main window

`F11` (or 专注模式 on the band) draws the page alone: no menus, no docks,
no status bar, with a 24-high strip that names the key and holds the button
back. The tab strips stay, and nothing is lost while it is on.

The menus, in the order they sit: `Session` new connection, a local shell,
reconnect, disconnecting one, closing the tab, saving a session as a new
one, `日志` (starting and stopping the log), the preferences and quitting —
importing the hosts `~/.ssh/config` names is on the panel's right-click,
not here (it is where the hosts land, ADR-71); `Search` the files under a folder and the
history of the session in front; `Go` the next and previous tab and the two
panels that find things; `View` what the panel lists and the two colour
picks; `Tools` the command palette, a tunnel, this machine's shells again
and sending a file; `Window` the three docks and the split; `Help` the
window and the project's page. `menu.open` names all seven.

```pwsh
go run ./cmd/sshterm -host example.com -user me -key ~/.ssh/id_ed25519
go run ./cmd/sshterm -host example.com -user me -password 'secret'
go run ./cmd/sshterm          # follows the startup setting; a fresh profile opens with no session
```

The desktop draws the title bar, the session in front in its text; below it
a band of menus — `Session`, `Search`, `Go`, `View`, `Tools`, `Window` and
`Help` — at the left. Once a menu
shows, sliding the pointer along the band opens the next one, as a menu
bar's does. Below
it, a dock of panels on the left, the panes of terminals in the middle —
each with its own tabs, and split up and down or side by side — and the
second dock on the right. The row at the foot of the window says what the
session in front is doing, how it reaches its host, the size of its screen
in cells (`106 × 26`), and how many sessions the window holds.

The panel lists the hosts in their groups, folded and unfolded, with a
filter, a sort by name or address, and a `+` that saves a new host. Clicking
a host only chooses it in the panel, without opening or switching anything;
double-clicking opens a login in a new tab, and the tabs of one entry are numbered
(1, 2, 3), so several sessions of a host stay apart. Right-clicking one
edits or deletes it. Above the hosts, `Shell sessions` holds the local terminal — the shell the
window opens for `默认终端`, with the program it runs beside it — and the
shells this machine has, each opened by a double click in a tab of its own:
`cmd` and `powershell` on Windows, whatever `$SHELL` and `/etc/shells` name on
a Linux or macOS machine (`zsh`, `bash`, `sh`…), never a program that is not
installed and never one a tab cannot run (`git-shell`, `rbash`); another
double click opens another, and the shell the local terminal already runs is not
listed twice. The row of the session in front is highlighted; the row last
clicked keeps a pressed shade while the pointer rests on it; an entry with tabs open behind it shows its count (`×2`).
When the tabs outgrow the strip it scrolls sideways, with the wheel or a
touchpad, and a tab opened in front scrolls into view.
Right-click an empty area in **Saved connections** for **New session (N)**.

The left, right and bottom docks can hold saved connections, open sessions,
files, snippets, triggers, history and transfers. Use **View → Panel** to
show or hide a view. Use the gear in a panel header to switch views, split
the panel or move it to another dock. To hide an entire dock, use **Panes**
on the menu bar. When the window is narrow, the side docks shrink to leave
room for the workspace and return to their saved widths when space allows.
Open tunnels using the **Tunnels** button or `Ctrl+T`.

To split the terminal workspace side by side or top and bottom, use the tab's
right-click menu; unsplitting keeps every tab, moving the ones of the pane
that goes into the one that stays. A window laid out over several panes
comes back that way, with each tab in the pane it was in, and the dividers
where they were left. Reconnect, clear the screen and close the tab are in
that same menu.

`New session` asks which kind: the tabs `Shell`, `SSH`, `Telnet`,
`Tcp` and `Serial` along the top, the pages of the chosen one down the left
— the session, the terminal, the window, SSH — and the page itself on the
right. `Shell` picks the program a local terminal runs; `SSH` takes name,
host, port, label (a colour for the tab), group, terminal, system, charset,
description, an SFTP toggle, the tunnels, user, key and password; `Telnet`
and `Tcp` ask only for the address, and say what they do in the clear;
`Serial` asks for the device (`COM3`) and the speed. The pages that are not
built yet say `Not built yet.` The form opens in its own window and remembers its position. The page scrolls when the window is short.

The `Host` box takes an address the way `ssh` does: `example.com`,
`me@example.com`, `example.com:2222`, `me@example.com:2222`, and `[::1]:22`
for an IPv6 literal in brackets (a bare `::1` works too). What the address
names is filled into the `User` and `Port` boxes beside it, so pasting a line
from a shell is enough; the boxes still work on their own, and when a part is
written twice with two different answers — the address says `me`, the user
box says `root` — the dialog says so instead of silently keeping one.
`example.com:abc` is refused here rather than failing later at the name
lookup. `Telnet` and `Tcp` have no user, so their `Host` refuses an `@`.

Typing keeps going to the terminal: a click on the band, the panels or the
panel's empty space takes the keyboard away, so the terminal takes it back
at the end of the pass — unless a dialog, a menu or the panel's filter has
it.

The interface is English or Chinese, Chinese by default on a Chinese
Windows and switchable under `Settings…`; the choice goes to
`settings.json`, which lives in `%APPDATA%/sshterm/` — or in the `data/`
folder beside the program when there is one (a portable copy).

`Settings…` also says what the window opens with: nothing (`无会话`), the
tabs it had when it was last closed (`上次会话`), or a local shell
(`默认终端`). The remembered tabs are saved beside the settings, as ids —
`local`, `shell:zsh` (or `shell:cmd`), or a host's — one entry per tab, so a
window closed with three `cmd` tabs reopens with three; a session that cannot be opened any
more (a host that was deleted) is simply skipped. `无会话` is the default: a
fresh profile, and every file that says nothing about this, opens an empty
window.

`Settings… → 重新连接 → 自动重连` is off unless it is ticked (ADR-43): a
session that drops keeps its tab and the bar over it with `重新连接`, and
nothing dials behind your back. Ticked, the window dials again on its own —
2s, 5s, 10s, three times — and gives up with the same bar.

A session you want to end without losing the screen has its own row: `会话 → 断开会话` closes the connection and keeps the tab, its scrollback and the bar over it saying `已断开`, so a long command's output stays readable and `重新连接` dials again in the same place. It is `关闭标签页` minus the closing — and unlike a dropped link, it is not dialed again on its own (ADR-71).

`会话 → 保存会话` opens the new-connection window already filled in from the session in front — protocol, address, program and the `连接后直接开始` tick — with ` - 副本` after the name, so a host you are on can be saved as a second one without typing the address again. Credentials are not copied: they stay on the entry they belong to. `会话 → 开始记录` / `停止记录` keep what the session reads in a file under `logs/` of the profile and stop keeping it, without touching the session itself; `打开日志文件夹` shows where they are (the same switch as `设置 → 常规 → 日志`, which decides whether a new session starts keeping one).

`Settings… → 高级 → 重新探测` asks this machine for its shells again, which is
what a shell installed after the first run needs: the panel's rows are written
once, so `apt install zsh` shows up only here. It says what it found
(`这台机器有 4 个壳，新增 1 个。`) and keeps the rows it found earlier in step
with the machine: a shell that moved gets the path it is at now, and a shell
that is gone is hidden — the panel stops listing its row, and installing the
shell again plus probing brings it back. Names, groups, arguments and folders
stay as they are, and rows you made yourself are never touched.

Hiding is not deleting, so the card names the hidden rows and offers
`删掉这些行` (`有 1 个壳这台机器上已经没有了` → `tssh`): that button drops them from
`hosts.json` for good, and it is the only thing that does.

`Settings… → 高级` says where the files are, and can start over: 设置目录 is
the folder holding `settings.json` (beside the program for a portable copy),
opened in Explorer — the file itself is
meant for whatever editor the desktop associates. 程序目录 is where the
program lives. 删除并重启 deletes `settings.json` and restarts the window,
which then writes defaults and probes this machine again on the way up: it
asks first — the button turns into a question with a 取消 beside it, and only
the second click deletes anything, so escape a wrong press with 取消 or by
picking another section. Hosts, snippets and the workspace are other files
and are left alone.

Pass `-host` to open an SSH connection at startup. Omit it to use the startup setting.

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

The host field takes what `ssh` takes: a name, or an alias from
`~/.ssh/config`. From that file it reads `HostName`, `User`, `Port`,
`IdentityFile`, and `ProxyJump` (`github.com/kevinburke/ssh_config` does the
parsing and matching). What a flag or the form says wins over the file. A
jump host is dialed first, and the target reached through a `direct-tcpip`
channel, as `ssh -J` does; it reuses the same credentials and is itself
resolved through the file.

The hosts the file names can also be imported as connections: choose
**Tools → Import SSH config…**. A window reports what came of it — the file it
read, each host it added with the name and address the panel shows — or why it
added none: the file is not there, or every name is already saved. It adds the
ones `hosts.json` does not have yet, keeping the names the file gives them, and
leaves the ones you saved alone. The control tool `hosts.import` does the same
work without a window, since a script reads the answer instead.

## Host keys

Host keys are checked against `~/.ssh/known_hosts`. An unknown host brings a
dialog with the key's fingerprint and a `Trust and connect` button that appends
it to `known_hosts`, the way OpenSSH does. A key that changed for a host that is
already recorded brings a dialog with both fingerprints — the one in the file and
the one the server gave — and a `Replace the saved key and connect` button that
drops every line for that host (the old file is kept as `known_hosts.old`),
appends the new key and connects. `-insecure-hostkey` turns the check off for one
run; it is not saved.

## Passwords

A password typed into the form is used for that connection and dropped.
With `Remember passwords` on — in `Settings…`, or the checkbox of the
password prompt — it is instead sealed and kept in `hosts.json` as the
host's `secret`. What seals it depends on the system: on Windows it is
`CryptProtectData`, so only the same Windows account on the same machine can
decrypt it; elsewhere (`loc1:…`) it is AES-GCM under 32 random bytes in
`secret.key` beside the other files, so a copied `hosts.json` alone is
useless, while a copy of the whole folder carries the key along — the same
trust as the ssh key you keep there (ADR-65).

When the server wants a password and the key does not satisfy it, the dialog
asks for one; a rejected password comes back with the reason instead of
retrying silently.

`Settings… → Vault` puts a master password over the saved ones: they are
sealed with it instead (`scrypt`, then AES-GCM, so `hosts.json` says
`vault1:…` where it said the account's blob or the `loc1:` one), and the
password is asked for
when the window opens. It is kept in memory only: closing the window forgets
it, and the next start asks again. Turning the vault off, or changing the
password, re-seals every secret — to the account (or the key file), or to the
new password.

## Kinds of session

| kind | id | files | dials again | tunnels |
| --- | --- | --- | --- | --- |
| Shell | `local`, `shell:zsh` | the local disk | — | — |
| SSH | `user@host:port` | over SFTP | yes, three times | yes |
| Telnet | `user@host:port` | no | no | no |
| TCP | `tcp:host:port` | no | no | no |
| Serial | `serial:COM3` | no | no | no |

Only SSH is dialed again after a drop: the others have no key to try twice,
and a socket that was refused will be refused. Telnet answers every option
with a refusal and doubles the `0xFF` that means itself, which is enough to
talk to the servers and the appliances that still speak it. A serial port is
8 data bits, no parity, one stop bit, at the speed the form says.

## Files and transfers

The panel's file view lists the directory of the session in front: the local
disk for a shell, the server's own directory over SFTP for an SSH session.
With no active session, the panel asks you to open one first.

If the server rejects or closes the SFTP subsystem during startup, the panel
shows **SFTP unavailable**. The SSH terminal uses a separate connection.
Check that the server has SFTP enabled, then choose **Retry SFTP**. Use
**Error details** to view the original diagnostic.

The bar on top goes up a directory and refreshes, and on a server it also
uploads into the directory it shows. Double-click a directory to list it or a recognized text file to open the editor;
right-clicking a server's file offers `Download…`. Each row carries the time
it was written beside its size, and the foot of the view counts what the
rows hold and which of them is chosen (`13 items · 1.2 MB · 3/13`). Dropping
files from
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
other. A tunnel is made off, and only a start opens it: taking a port is something
the user asks for, so nothing takes one by itself unless it was told to open
with the program. A tunnel runs on a **link of its own** — one SSH connection
per host, dialed for the tunnels and never shown as a tab — so a tunnel can run
with no tab open, outlives the tab that happened to be there, and closes with
the last tunnel that used it. Reconnects leave it alone; only Stop closes it.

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
closes one and leaves it on the host, `forwards.start` opens it again (dialing
the link first if it is not up, and answering `state: dialing` until it is);
`forwards.delete` forgets it altogether, and `forwards.auto` says whether the
program opens it by itself at startup — `forwards.add` makes one that does not,
unless it is asked to. `E_NO_LINK` is written on the tunnels whose host could
not be reached, and `E_NO_CREDS` on those whose host keeps no key and no
password: press `Start` on one of those and the window asks for the password,
then opens the tunnel without ever opening a tab.

The button at the right end of the menu bar (`Ctrl+T` does the same) opens one
window for the tunnels: the list on the left, the form that edits one on the
right. The list holds one row per tunnel of every saved host, grouped by the
host that carries it, saying what it is called and the device it is on,
`127.0.0.1:8080 → localhost:80`
(by the port the system actually gave it once it listens), and what it is doing
— `Listening`, `Stopped`, or the reason when it failed. Pressing a row puts
that tunnel in the form, and pressing the row already in the form changes
nothing, so what is typed is not thrown away by a stray click; the row's menu
copies its address. The glyph at the end of a row starts the tunnel (`▶`) and
stops it (`■`) without touching the form. Under the list: `+` is a menu — a new tunnel, or a copy of
the one in the form, which comes with the next free port because a host keeps one
tunnel per address. Both are written on the host at once and picked: a new row
appears, and the form then edits it, so a tunnel exists before anything is typed
into it. What the row is given is only its address, on the first free port of
this machine: the name, the port it reaches and the address it reaches are left
empty — a grey `80` in a box nobody typed in reads as a choice already made. `-`
deletes the one in the form, at once, no question asked; `↑` and
`↓` move it in its host's run, which is the order the host opens them in.

The form is a name, the host that carries the tunnel, the kind (local, remote or
a SOCKS5 proxy, each card saying which side listens), the port it listens on
(`0` lets the system pick one), the address it reaches, whether it listens on
`127.0.0.1` only or on every interface, and whether it opens along with its
host. The line under the form says what the tunnel will be before it exists.
One button closes the window, and closing keeps what the form says: the form
only ever holds a tunnel the list has, since a tunnel that is listening holds
its port and cannot be changed — `■` on its row stops it first. With no row
picked the form is greyed out and says how a tunnel is made; a tunnel that is
already saved stays open on the reason it could not be written, so the change
is not lost.

A tunnel that has not been filled in is kept all the same: its row says
`Not finished`, and its `▶` is greyed out, since there is no address to listen
on or nowhere to carry a connection to yet. Filling it in is what turns the row
into a tunnel that runs — a port that is not a number is still refused on the
spot, with the reason under the form.

A tunnel lives on a host, so the list never invents one: deleting a host takes
its tunnels with it, and one host's tunnels cannot be carried by another's
link. A tunnel is made stopped: it listens once its row says `▶`, or by itself
with `Open it when the host connects`. A reconnect leaves it as it was — the
switch is read at startup, not while the program runs. Tunnels saved before the
box existed carry no `auto` at all and still read as on.

## Snippets, triggers, history

Three things a terminal app keeps that the shell does not, all of them per
window and in the settings folder (`%APPDATA%\sshterm\`, or `data\` beside a
portable copy):

- a **snippet** is a line of text with a name, typed into the session in
  front when it is double-clicked — `df -h | head -5` under `Disk usage`;
- a **trigger** watches what a server writes, line by line, and types a line
  back when a pattern shows: ``sudo`` twice at a password prompt is the
  usual one. `Once` fires it once per session, and a match within 800 ms of
  the last one is ignored, so that the line echoed by the shell does not fire
  it a second time;
- the **history** is what was typed into each session, newest first,
  searchable, and double-clicking a line types it again.

A trigger's line goes straight at the server, past the terminal: it is not
the person typing, so it is neither history nor a log line.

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
shell, or `shell:<name>` for a shell of this machine (`shell:zsh`,
`shell:cmd`); `"new": true`
opens another tab even when one is open. `sessions.list` answers each tab's
key in `id` and its panel entry in `profile`, and the other `sessions.*`
calls take either. Every call
runs on the window's thread, as a click does, and
answers when the interface has caught up, so `ui.state` and `ui.capture`
show the change a call made.

The interface types into terminals and runs what they run, so it listens on
loopback and only when the flag says so. It has no other guard: a program
on the same machine that can reach the port can drive the window.


## A portable copy

Put an empty `data/` directory beside the program — `sshterm.exe` on Windows,
`sshterm` on Linux — and the whole profile stays in it: hosts, settings,
snippets, triggers, history, the vault, the session logs, and the two files
mygo keeps for the window itself (the language it was switched to, and where
it was last placed). The folder can then be copied to another machine; the
vault asks for its password there, since only that password opens it.

Two things the folder does not hold, on purpose:

- `~/.ssh/known_hosts` (and `~/.ssh/config`, which is only read): host keys
  are shared with `ssh`, so trusting a host in one place trusts it in both.
- the GPU driver's own cache (`mesa_shader_cache` under `$XDG_CACHE_HOME` on
  Linux), which Mesa writes and which can be deleted at any time.

Without the `data/` directory the same program keeps everything in
`%APPDATA%\sshterm\` (Linux: `~/.config/sshterm/`) instead. The line
`运行方式` on the 关于 card says which one this copy is doing, and a local
build makes the portable one by creating `data/` beside it: both
`scripts/build.ps1` and `scripts/build.sh` do.

On a Linux desktop `./scripts/build.sh --install` puts that build where the
desktop keeps apps: `~/.local/opt/sshterm/` and a menu entry under
`~/.local/share/applications/`. That copy is **not** given a `data/`
directory, so it is the installed one: its profile lives in
`~/.config/sshterm/` (ADR-64).
