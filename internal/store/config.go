// Package store keeps what sshterm remembers between runs: the hosts, the
// settings and the passwords, all under the user's configuration directory.
// It knows nothing about the window: the paths, the files and the encryption
// are all there is to it, which is what makes it testable on its own.
package store

import (
	"path/filepath"
	"strconv"
)

// LocalID is the sidebar item of the local shell, which no file stores.
const LocalID = "local"

// Host is a saved connection: what the sidebar lists and the form edits.
// Secret is the password, encrypted with the account of the current user
// when the settings say to keep it, and empty otherwise.
type Host struct {
	Name   string `json:"name,omitempty"`
	Host   string `json:"host"`
	Port   int    `json:"port,omitempty"`
	User   string `json:"user,omitempty"`
	Key    string `json:"key,omitempty"`
	Secret string `json:"secret,omitempty"`
	// Group is the panel group the host shows in, empty for ungrouped.
	Group string `json:"group,omitempty"`
	// Shell is the program of a local shell session, by the name this
	// machine gives it ("cmd" or "powershell" on Windows, "zsh" or "bash" on
	// a POSIX system; see discoverShells), empty for a host reached over SSH.
	Shell string `json:"shell,omitempty"`
	// Admin asks for the shell to run elevated. Nothing runs it yet.
	Admin bool `json:"admin,omitempty"`
	// Discovered is whether the window found this shell on the machine and
	// made the row itself, rather than the user making it: a probe keeps
	// these in step with the machine and leaves every other row alone.
	Discovered bool `json:"discovered,omitempty"`
	// Hidden is whether the panel stops listing the row: a discovered shell
	// this machine no longer has is hidden, not deleted, so that it comes
	// back with the shell. Nothing hides a row the user made.
	Hidden bool `json:"hidden,omitempty"`
	// Command is the program a local shell runs, as typed: a name on the
	// path, or a full one. Shell names one of the usual three when this is
	// empty, and the user's own shell when neither is.
	Command string `json:"command,omitempty"`
	// Args is what the program is started with, as one line, split where
	// the quotes allow.
	Args string `json:"args,omitempty"`
	// Dir is the directory a local shell starts in, empty for the home one.
	Dir string `json:"dir,omitempty"`
	// Tags are words the panel's filter matches besides the name: the ones
	// a host is hard to find by otherwise, such as "prod" or "db".
	Tags []string `json:"tags,omitempty"`
	// Color is the colour of the tab, as the palette names it, empty
	// for the theme's own.
	Color string `json:"color,omitempty"`
	// Terminal is the TERM the session asks for, empty for
	// xterm-256color.
	Terminal string `json:"terminal,omitempty"`
	// Kex, Mac, Cipher and HostKey are the algorithms the SSH session is
	// negotiated with, comma separated in the order they are tried; empty
	// for what golang.org/x/crypto/ssh prefers. Nothing is read on a
	// telnet, socket, serial or shell session.
	Kex     string `json:"kex,omitempty"`
	Mac     string `json:"mac,omitempty"`
	Cipher  string `json:"cipher,omitempty"`
	HostKey string `json:"hostKey,omitempty"`
	// System is the kind of system the session is for, empty for linux.
	System string `json:"system,omitempty"`
	// Charset is the encoding the terminal reads, empty for UTF-8.
	Charset string `json:"charset,omitempty"`
	// Description is what the panel says about the host.
	Description string `json:"description,omitempty"`
	// SFTP says whether the file view opens this host; the browser is
	// there for every host that speaks SSH.
	SFTP bool `json:"sftp,omitempty"`
	// Forwards are the tunnels that open while the session lives: a port
	// on this machine that reaches an address through the server.
	Forwards []Forward `json:"forwards,omitempty"`
	// Protocol is how the host is reached: "telnet" for a plain telnet
	// server, "serial" for a device on this machine, "tcp" for a socket
	// with nothing above it, empty or "ssh" for SSH.
	Protocol string `json:"protocol,omitempty"`
	// Serial is the device a serial session opens, as "COM3" or
	// "/dev/ttyUSB0", and Baud is its speed; the port field is not used.
	Serial string `json:"serial,omitempty"`
	Baud   int    `json:"baud,omitempty"`
	// SerialBits, SerialParity and SerialStop are the framing, as the
	// dialog names it; empty is eight data bits, no parity and one stop
	// bit, which is what a terminal is on a serial line.
	SerialBits   string `json:"serialBits,omitempty"`
	SerialParity string `json:"serialParity,omitempty"`
	SerialStop   string `json:"serialStop,omitempty"`
}

// Forward is one tunnel: what listens here, and what it reaches over there.
type Forward struct {
	// Name is what the tunnel is called in the network view, as "web" for
	// the local port of a web server. Empty means it goes by its addresses.
	Name string `json:"name,omitempty"`
	// Listen is the address listened on: this machine's, as "127.0.0.1:8080",
	// or the server's when the tunnel is a remote one.
	Listen string `json:"listen"`
	// To is the address the connection is carried to: the server's side, as
	// "localhost:80", or this machine's for a remote tunnel. A SOCKS proxy
	// has none: the client says where to go on every connection.
	To string `json:"to"`
	// SOCKS makes the listen address a SOCKS5 proxy instead of one tunnel
	// to one place.
	SOCKS bool `json:"socks,omitempty"`
	// Remote makes the server listen and carry each connection back to this
	// machine, which is how a service here is reached from there.
	Remote bool `json:"remote,omitempty"`
	// Auto opens the tunnel when the host connects. Nil is the same as true:
	// tunnels made before the field existed opened with the session. Tunnels
	// made now say so either way, and are made off: taking a port is
	// something a connection should ask for.
	Auto *bool `json:"auto,omitempty"`
}

// Opens says whether the tunnel is opened along with its session.
func (f Forward) Opens() bool { return f.Auto == nil || *f.Auto }

// Same says whether two tunnels are the same in everything the form can
// change: the name, the addresses, the kind, and whether it opens by itself.
// A window that saves what it holds before it switches rows asks this first, so
// that a row picked and put down again writes nothing.
func (f Forward) Same(g Forward) bool {
	return f.Name == g.Name && f.Listen == g.Listen && f.To == g.To &&
		f.SOCKS == g.SOCKS && f.Remote == g.Remote && f.Opens() == g.Opens()
}

// Title is what the tunnel is called: its name, or the addresses when it
// has none.
func (f Forward) Title() string {
	if f.Name != "" {
		return f.Name
	}
	return f.Label()
}

// Label is how a tunnel is written down: a listening address and the place
// it reaches, or that it is a proxy.
func (f Forward) Label() string {
	switch {
	case f.SOCKS:
		return f.Listen + " → SOCKS5"
	case f.Remote:
		return f.To + " ← " + f.Listen // the server listens, this side reaches it
	}
	return f.Listen + " → " + f.To
}

// ShellID names a local shell session, so the same shell is one tab.
func ShellID(shell string, admin bool) string {
	if admin {
		return "shell:admin:" + shell
	}
	return "shell:" + shell
}

// DialPort is the port to dial: the saved one, or the protocol's own.
func (h Host) DialPort() int {
	if h.Port == 0 {
		if h.Protocol == "telnet" {
			return 23
		}
		return 22
	}
	return h.Port
}

// BaudRate is the speed of a serial session, the common one when unset.
func (h Host) BaudRate() int {
	if h.Baud > 0 {
		return h.Baud
	}
	return 115200
}

// SerialDataBits is the size of a character on the wire: eight, because a
// terminal is a byte machine, unless the host chose another.
func (h Host) SerialDataBits() int {
	switch h.SerialBits {
	case "5":
		return 5
	case "6":
		return 6
	case "7":
		return 7
	}
	return 8
}

// SerialParityName is the parity check: none unless the host chose odd,
// even, mark or space.
func (h Host) SerialParityName() string {
	switch h.SerialParity {
	case "Odd", "Even", "Mark", "Space":
		return h.SerialParity
	}
	return "None"
}

// SerialStopName is the number of stop bits: one unless the host chose
// one and a half or two.
func (h Host) SerialStopName() string {
	switch h.SerialStop {
	case "1.5", "2":
		return h.SerialStop
	}
	return "1"
}

// ID is what tells two hosts apart: the same address is one tab. It is
// the address as ssh writes it, without the user when there is none.
func (h Host) ID() string {
	switch h.Protocol {
	case "serial":
		return "serial:" + h.Serial
	case "tcp":
		// A plain socket is its address, which is not SSH's address
		// even at port 22.
		return "tcp:" + h.Host + ":" + strconv.Itoa(h.DialPort())
	case "shell":
		// A shell has no address to be told apart by, so its name is what
		// it is: the same name is the same tab, as a host is.
		return "shell:" + h.Label()
	}
	if h.User == "" {
		return h.Host + ":" + strconv.Itoa(h.DialPort())
	}
	return h.User + "@" + h.Host + ":" + strconv.Itoa(h.DialPort())
}

// Gone is whether the row is a shell this machine no longer has: a probe hid
// it and the panel stopped listing it, and it comes back whole when the shell
// does. Deleting such a row is the advanced section's other button.
func (h Host) Gone() bool { return h.Discovered && h.Hidden }

// IsSSH is whether a host is reached over SSH: a host with no protocol is one,
// since that is what a row made before protocols existed was. A tunnel rides
// SSH, so this is also the question "can a tunnel run inside it" — the window
// that offers the "+" and the app that dials both ask it here rather than each
// spelling out the protocol strings.
func (h Host) IsSSH() bool { return h.Protocol == "" || h.Protocol == "ssh" }

// Label is the name the sidebar and the tab show.
func (h Host) Label() string {
	if h.Name != "" {
		return h.Name
	}
	if h.Protocol == "serial" {
		return h.Serial
	}
	if h.Protocol == "shell" {
		// The program's own name, since a shell host rarely has a name.
		if h.Command != "" {
			return filepath.Base(h.Command)
		}
		if h.Shell != "" {
			return h.Shell
		}
		return "shell"
	}
	if h.User != "" {
		return h.User + "@" + h.Host
	}
	return h.Host
}

// HostsFile is the saved state: the hosts. The host key policy is not
// saved, since a file that turns checking off would keep it off long
// after the reason for it is gone; -insecure-hostkey says so per run.
type HostsFile struct {
	Hosts []Host `json:"hosts"`
}

// ConfigPath is where the hosts are saved.
func ConfigPath() (string, error) {
	return dataPath("hosts.json")
}

// LoadHosts reads the saved hosts, empty when the file is not there yet.
func LoadHosts() (HostsFile, error) {
	return loadFile[HostsFile]("hosts.json")
}

// SaveHosts writes the hosts back, readable by this account only.
func SaveHosts(f HostsFile) error {
	return saveFile("hosts.json", f)
}
