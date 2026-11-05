// Command sshterm is an SSH client in native UI: the remote shells of the
// hosts it knows in tabs, emulated by the terminal plugin, which is
// Ghostty's libghostty-vt.
//
//	sshterm                    # the hosts saved in the config, or a local shell
//	sshterm -host example.com  # connect there at start
package main

import (
	"flag"

	"sshterm/internal/app"
)

func main() {
	var o app.Options
	flag.StringVar(&o.Host, "host", "", "SSH host to connect to at start")
	flag.IntVar(&o.Port, "port", 0, "SSH port; default 22, or the one in ~/.ssh/config")
	flag.StringVar(&o.User, "user", "", "SSH user; default from ~/.ssh/config, then the current user")
	flag.StringVar(&o.Key, "key", "", "private key file; default from ~/.ssh/config, then ~/.ssh/id_ed25519, id_rsa")
	flag.StringVar(&o.Password, "password", "", "password, used when no key works")
	flag.BoolVar(&o.Insecure, "insecure-hostkey", false, "accept any host key")
	flag.StringVar(&o.Capture, "capture", "", "write a PNG screenshot of the window here and quit")
	flag.StringVar(&o.MCP, "mcp", "", "serve the control interface on this address, as 127.0.0.1:7337")
	flag.BoolVar(&o.MCPStdio, "mcp-stdio", false, "serve the control interface on stdin and stdout")
	flag.Parse()
	app.Run(o)
}
