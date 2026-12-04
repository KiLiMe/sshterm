# sshterm

A native-window SSH client in Go: [mygo](https://github.com/egoist/mygo) for the
window, libghostty-vt for the terminal. SSH, telnet, serial and plain TCP in
tabs, up to four panes, with an SFTP file view beside them. No webview, no cgo.

## Quick start

```pwsh
git clone https://github.com/KiLiMe/sshterm && cd sshterm
go run ./cmd/sshterm
go run ./cmd/sshterm -host example.com -user me -key ~/.ssh/id_ed25519
```

## Requirements

| item | value |
| --- | --- |
| Go | 1.27.3 (`go.mod`) |
| OS | Windows: `-H windowsgui` for the release build, DPAPI in `internal/store/secret_windows.go`, the registry in `internal/store/dark_windows.go`; dark mode has no `!windows` fallback |
| mygo | v0.8.3 (`go.mod`) |
| cgo | not used |
| native terminal library | downloaded into the user cache by the first `go run` |

## License

sshterm is [MIT](LICENSE): use it, change it, ship it, commercially too, as long
as the copyright and the permission notice stay in every copy. It comes as it
is, with no warranty.

The parts it is built on keep their own licenses:

| Part | What it is | License |
| --- | --- | --- |
| mygo v0.8.3 | the window, the UI toolkit and the terminal plugin | MIT |
| libghostty-vt (Ghostty) | the terminal core inside mygo's terminal plugin | MIT |
| Remix Icon v4.8.0 | the SVGs in `internal/ui/icons/svg` | Apache 2.0, in `internal/ui/icons/LICENSE` and `NOTICE` |
