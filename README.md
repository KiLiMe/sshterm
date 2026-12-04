# sshterm

A native-window SSH client in Go: [mygo](https://github.com/egoist/mygo) for the
window, libghostty-vt for the terminal. SSH, telnet, serial and plain TCP in
tabs, up to four panes, with an SFTP file view beside them. No webview, no cgo.

## Download and connect

Start with [Run from source](#run-from-source). When a release is available, download and extract the Windows or Linux (`amd64`) ZIP, then open `sshterm.exe` on Windows or run `./sshterm` on Linux. [GitHub Releases](https://github.com/KiLiMe/sshterm/releases)

Choose **New connection…**, select **SSH**, enter the host and your login details, then choose **Save** to connect.

To import OpenSSH connections, choose **Import SSH config** on the start page or right-click an empty area in **Saved connections** and choose **Import from ~/.ssh/config**. Double-click an imported connection in that panel to open it. [Usage guide](docs/usage.md)

![sshterm start page showing the New connection, Local shell and Import SSH config actions](docs/start-page.png)

## Run from source

Go 1.27.3 is listed in `go.mod`. The first `go run` downloads the native terminal library into the user cache.

```sh
git clone https://github.com/KiLiMe/sshterm
cd sshterm
go run ./cmd/sshterm
```

For a direct SSH connection, specify the host and user. You can also provide `-key` with the path to your private key. [Build and test commands](docs/commands.md)

```sh
go run ./cmd/sshterm -host example.com -user me
```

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
