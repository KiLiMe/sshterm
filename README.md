# sshterm

An SSH client in a native window: Go + [mygo](https://github.com/egoist/mygo),
with the terminal plugin's VT emulator (Ghostty's libghostty-vt). No webview,
no cgo.

## Use

```pwsh
go run . -host example.com -user me -key ~/.ssh/id_ed25519
go run . -host example.com -user me -password 'secret'
go run .                      # no -host: the local shell, for testing
```

The window is a sidebar of hosts, a tab per open session, and the terminal,
with a status bar along the bottom naming the session, its state, and the
terminal's size in columns and rows. The menu bar carries the same actions
with accelerators that work wherever the focus is: `Ctrl+N` new connection,
`Ctrl+T` local shell, `Ctrl+W` close the tab, `Ctrl+,` settings.

`＋ New` saves a host (name, host, port, user, key, password) to
`%APPDATA%/sshterm/hosts.json` and opens it; `Close` drops the current tab.
`Edit hosts…` in the sidebar lists what is saved, to edit or delete it — a
deleted host takes its tab with it. `Settings…` holds the language and
whether passwords are kept.

The interface is English or Chinese, Chinese by default on a Chinese
Windows and switchable under `Settings…`; the choice goes to
`%APPDATA%/sshterm/settings.json`.

Flags still open a session at startup:

| flag | meaning |
| --- | --- |
| `-host` | SSH host; empty runs the local shell |
| `-port` | SSH port, default 22 |
| `-user` | SSH user; default is the current user |
| `-key` | private key file; default `~/.ssh/id_ed25519`, then `id_rsa`, `id_ecdsa` |
| `-password` | password, used when no key works |
| `-insecure-hostkey` | accept any host key (testing only) |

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
| `main.go` | flags, the `app` struct, window title |
| `view.go` | the frame: sidebar, tab strip, terminal, empty state |
| `dialogs.go` | the four modals: host form, host list, password/host-key question, settings |
| `menu.go` | the menu bar and its accelerators |
| `actions.go` | what a click does: open/edit/delete a host, submit the form, keep a password |
| `conn.go` | sessions: dial, start, close, and `failConn` |
| `ssh.go` | `*ssh.Session` as the terminal's `Conn`, keys, `~/.ssh/config`, ProxyJump, known_hosts, TOFU |
| `config.go` | `host`, `%APPDATA%/sshterm/hosts.json` |
| `settings.go` | `settings`, `%APPDATA%/sshterm/settings.json` |
| `secret_windows.go` | `protect`/`unprotect`: DPAPI, the encryption of saved passwords |
| `i18n.go` | `T`, the English-to-Chinese table of the interface |
| `lang_windows.go` | the language of Windows, for the default |
| `session.go` | one tab: its host, terminal, title, and whether it is closed |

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

## Build

`go run` downloads the native terminal library into the user cache. A package
for distribution needs the CLI, which puts the library in the app:

```pwsh
go tool mygo build      # or: go run github.com/egoist/mygo/cmd/mygo@latest build
```

`mygo.json` holds the app name, identifier and version for packaging.

## Not done yet

- passphrase-protected keys, ssh-agent (`ProxyJump` therefore needs a key
  without a passphrase, or the password of the jump host)
- port forwarding, SFTP, split panes
- remembering the last window size and open tabs
