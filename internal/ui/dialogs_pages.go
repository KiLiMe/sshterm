package ui

import (
	"fmt"
	"sshterm/internal/store"
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// sshPage is the form of an SSH or a telnet host: the same fields, with
// the port telnet expects.
func (st *State) sshPage(c *myui.Context) {
	myui.Form(c, func() {
		st.nameHostPort(c)
		st.colorGroup(c)
		st.tagsField(c)
		st.descriptionField(c)
		if st.NewTab == TabTelnet {
			myui.Text(c, T("Telnet sends what you type in the clear.")).FontSize(11).
				TextColor(c.Theme().TextMuted)
			return
		}
		st.sftpField(c)
		st.forwardsField(c)
		st.credentialFields(c)
	})
}

// nameField is what the host is called in the panel; empty leaves it to the
// address, or to the program of a shell, to speak for itself.
func (st *State) nameField(c *myui.Context) {
	myui.Field(c, T("Name"), func() {
		myui.TextInput(c.Key("form-name"), &st.Form.Name).Placeholder(T("Optional"))
	})
}

// nameHostPort is the head of the SSH and telnet pages: what to call the
// host, where it is, and the port it answers on.
func (st *State) nameHostPort(c *myui.Context) {
	st.nameField(c)
	myui.Field(c, T("Host"), func() {
		myui.TextInput(c.Key("form-host"), &st.Form.Host).Placeholder(T("[user@]host"))
	}).Error(st.fieldErr("host"))
	myui.Field(c, T("Port"), func() {
		port := "22"
		if st.NewTab == TabTelnet {
			port = "23"
		}
		myui.TextInput(c.Key("form-port"), &st.Form.Port).Placeholder(port).Width(90)
	}).Error(st.fieldErr("port"))
}

// colorGroup is the tab's colour and the group its row sits under.
func (st *State) colorGroup(c *myui.Context) {
	myui.Field(c, T("Tab colour"), func() {
		myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
			st.colorSwatch(c)
			myui.Select(c, &st.Form.Color, tabColors).Width(150)
		})
	})
	myui.Field(c, T("Group"), func() {
		myui.TextInput(c.Key("form-group"), &st.Form.Group).Placeholder(T("[nested] a>b>c"))
	})
}

// descriptionField is the free line about the host.
func (st *State) descriptionField(c *myui.Context) {
	myui.Field(c, T("Description"), func() {
		myui.TextInput(c.Key("form-description"), &st.Form.Description).Placeholder(T("Optional"))
	})
}

// terminalFields is the TERM the server is told, and nothing else: the
// terminal is this window's, and its font and colours are the window's too.
func (st *State) terminalFields(c *myui.Context) {
	myui.Field(c, T("Terminal"), func() {
		myui.TextInput(c.Key("form-terminal"), &st.Form.Terminal).Placeholder("xterm-256color")
	}).Description(T("What the server is told TERM is."))
}

// algorithmFields are the algorithms the handshake may use, as lists: the
// names a server has and this library does not are turned down when the
// dialog is saved, rather than left for a handshake that cannot agree.
func (st *State) algorithmFields(c *myui.Context) {
	list := func(key, label string, value *string, placeholder, desc string) {
		myui.Field(c, T(label), func() {
			myui.TextInput(c.Key(key), value).Placeholder(placeholder)
		}).Description(T(desc)).Error(st.fieldErr(strings.TrimPrefix(key, "form-")))
	}
	list("form-kex", "Key exchanges", &st.Form.Kex, "curve25519-sha256,mlkem768x25519-sha256",
		"Comma separated, most wanted first; empty for all of them.")
	list("form-mac", "MACs", &st.Form.Mac, "hmac-sha2-256-etm@openssh.com",
		"Comma separated; empty for all of them.")
	list("form-cipher", "Ciphers", &st.Form.Cipher, "chacha20-poly1305@openssh.com,aes256-gcm@openssh.com",
		"Comma separated; empty for all of them.")
	list("form-hostkey", "Host keys", &st.Form.HostKey, "ssh-ed25519,rsa-sha2-512",
		"Comma separated: what the server may prove itself with.")
}

// sftpField is the switch that half-promises a file browser.
func (st *State) sftpField(c *myui.Context) {
	myui.Field(c, T("SFTP"), func() {
		myui.Checkbox(c, &st.Form.SFTP, T("Show a file browser for this host"))
	}).Description(T("Browses this host's files in the Files view."))
}

// forwardsField is the tunnels of the host: an address listened on, the place
// it reaches through the server, and which side of the connection listens.
func (st *State) forwardsField(c *myui.Context) {
	myui.Field(c, T("Forwards"), func() {
		myui.Column(c).Gap(6).Children(func() {
			for i := range st.Form.Forwards {
				f := &st.Form.Forwards[i]
				myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
					myui.TextInput(c.Key(fmt.Sprintf("form-fwd-listen-%d", i)),
						&f.Listen).Placeholder(listenPlaceholder(*f)).Width(150)
					if f.SOCKS {
						// A proxy reaches wherever each client asks, so it has no
						// address of its own to write down, and it only ever
						// listens here.
						myui.Text(c, T("SOCKS5")).FontSize(12).TextColor(c.Theme().TextMuted).Width(190)
					} else {
						// The arrow is the direction, and it is the control: → reaches an
						// address through the server, ← is listened on by the server and
						// carried back here. A row has to fit beside the × at half the
						// dialog's width, so a box per row would not.
						arrow := "→"
						if f.Remote {
							arrow = "←"
						}
						myui.Button(c, arrow).Width(26).
							Tooltip(T("Click to turn the tunnel around: the server listens and carries connections back here.")).
							OnClick(func() { f.Remote = !f.Remote })
						myui.TextInput(c.Key(fmt.Sprintf("form-fwd-to-%d", i)),
							&f.To).Placeholder("localhost:80").Width(150)
					}
					myui.Button(c, "×").OnClick(func() {
						st.Form.Forwards = deleteAt(st.Form.Forwards, i)
					})
				})
			}
			myui.Row(c).Gap(6).Children(func() {
				myui.Button(c, T("+ Add tunnel")).Width(140).OnClick(func() {
					st.Form.Forwards = append(st.Form.Forwards, store.Forward{})
				})
				myui.Button(c, T("+ Add SOCKS proxy")).Width(160).OnClick(func() {
					st.Form.Forwards = append(st.Form.Forwards, store.Forward{SOCKS: true})
				})
			})
		})
	}).Description(T("A port that reaches an address through the server, on either side of the connection."))
}

// listenPlaceholder says what an address looks like on the side that listens:
// this machine's, or the server's for a remote tunnel.
func listenPlaceholder(f store.Forward) string {
	if f.Remote {
		return "localhost:8080"
	}
	return "127.0.0.1:8080"
}

// credentialFields is who to be on the far side, and the password to ask
// with when no key works.
func (st *State) credentialFields(c *myui.Context) {
	passwordHelp := "Only when no key works. Never saved."
	if st.Settings.SavePasswords {
		passwordHelp = "Only when no key works. Saved encrypted."
	}
	myui.Field(c, T("User"), func() {
		myui.TextInput(c.Key("form-user"), &st.Form.User).Placeholder(T("me"))
	})
	myui.Field(c, T("Key"), func() {
		myui.TextInput(c.Key("form-key"), &st.Form.Key).Placeholder("~/.ssh/id_ed25519")
	}).Description(T("Empty tries ~/.ssh/id_ed25519, then id_rsa, id_ecdsa"))
	myui.Field(c, T("Password"), func() {
		myui.TextInput(c.Key("form-password"), &st.Form.Password).Password()
	}).Description(T(passwordHelp))
}

// dialogPage is the right side: the page the tree picked, or what the
// session still has not got.
func (st *State) dialogPage(c *myui.Context) {
	var page func(*myui.Context)
	switch st.NewTab {
	case TabShell:
		page = st.shellPage
	case TabSerial:
		page = st.serialPage
	case TabTCP:
		page = st.tcpPage
	case TabSSH, TabTelnet:
		page = st.sshPage
	default:
		st.pageNote(c, tabLabel(st.NewTab), T("Not built yet."))
		return
	}
	if st.NewSection == "terminal" && st.hasTerminal() {
		st.terminalFields(c)
		return
	}
	if st.NewSection == "ssh" && st.NewTab == TabSSH {
		st.algorithmFields(c)
		return
	}
	if st.NewSection != "" && st.NewSection != "session" {
		st.pageNote(c, pageLabel(st.NewSection), T("Not built yet."))
		return
	}
	page(c)
}

// hasTerminal tells whether a kind of session is told what terminal it is:
// the SSH server is, and nothing else in this dialog is.
func (st *State) hasTerminal() bool { return st.NewTab == TabSSH }

// shellPage is the form of a shell on this machine: the program, what it
// is started with and where, and nothing of a host reached over a network.
func (st *State) shellPage(c *myui.Context) {
	myui.Form(c, func() {
		st.nameField(c)
		myui.Field(c, T("Program"), func() {
			myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
				myui.TextInput(c.Key("form-command"), &st.Form.Command).
					Placeholder(T("The usual shell when empty"))
				myui.Button(c, T("Browse…")).OnClick(func() {
					st.Act.Do(func() { st.Act.PickPath("command") })
				})
			})
		}).Description(T("A name on the path, or a full one; it is what the tab runs."))
		myui.Field(c, T("Arguments"), func() {
			myui.TextInput(c.Key("form-args"), &st.Form.Args).Placeholder("-NoLogo")
		})
		myui.Field(c, T("Directory"), func() {
			myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
				myui.TextInput(c.Key("form-dir"), &st.Form.Dir).Placeholder(T("Home"))
				myui.Button(c, T("Browse…")).OnClick(func() {
					st.Act.Do(func() { st.Act.PickPath("dir") })
				})
			})
		})
		st.colorGroup(c)
		st.tagsField(c)
		st.descriptionField(c)
	})
}

// tagsField is the row of words the panel's filter matches besides the
// name, with the box that adds one.
func (st *State) tagsField(c *myui.Context) {
	myui.Field(c, T("Tags"), func() {
		st.tagField(c, "form", &st.Form.Tags, &st.Form.TagDraft)
	}).Description(T("The filter above the hosts matches them too."))
}

// tagField is the tags of a form: a chip each, which a click takes away, and
// a box that adds what is typed to them. prefix names the widgets.
func (st *State) tagField(c *myui.Context, prefix string, tags *[]string, draft *string) {
	t := c.Theme()
	myui.Column(c).Gap(6).Children(func() {
		if len(*tags) > 0 {
			myui.Row(c).Gap(6).Children(func() {
				for i := range *tags {
					chip := myui.Row(c).Key(prefix+"-tag-"+strconv.Itoa(i)).Gap(4).
						Padding(2, 7).Radius(10).Background(t.SurfaceHover).
						AlignItems(myui.Center).Cursor(myui.CursorPointer)
					chip.Children(func() {
						myui.Text(c, (*tags)[i]).FontSize(11).TextColor(t.Text)
						myui.Text(c, "×").FontSize(11).TextColor(t.TextMuted)
					})
					if chip.Clicked() {
						*tags = deleteAt(*tags, i)
					}
				}
			})
		}
		myui.TextInput(c.Key(prefix+"-tag"), draft).
			Placeholder(T("Type a tag and press Enter")).OnSubmit(func() { addTag(tags, draft) })
	})
}

// addTag keeps the tag being typed, unless it is empty or already there.
func addTag(tags *[]string, draft *string) {
	tag := strings.TrimSpace(*draft)
	*draft = ""
	if tag == "" {
		return
	}
	for _, have := range *tags {
		if strings.EqualFold(have, tag) {
			return
		}
	}
	*tags = append(*tags, tag)
}

// deleteAt is the list without its i-th, cut so that appending to the result
// cannot write over what the original holds after it.
func deleteAt[T any](list []T, i int) []T {
	return append(list[:i:i], list[i+1:]...)
}

// serialPage is the form of a device on this machine: a name, the device
// and its speed, and nothing of a host that has an account.
func (st *State) serialPage(c *myui.Context) {
	if st.Form.Baud == "" {
		// The speed a terminal line is usually opened at, so the select
		// has something to show.
		st.Form.Baud = "115200"
	}
	if st.Form.DataBits == "" {
		st.Form.DataBits = "8"
	}
	if st.Form.Parity == "" {
		st.Form.Parity = "None"
	}
	if st.Form.StopBits == "" {
		st.Form.StopBits = "1"
	}
	myui.Form(c, func() {
		st.nameField(c)
		myui.Field(c, T("Device"), func() {
			myui.TextInput(c.Key("form-serial"), &st.Form.Serial).Placeholder("COM3")
		}).Error(st.fieldErr("serial"))
		myui.Field(c, T("Speed"), func() {
			myui.Select(c, &st.Form.Baud, []string{"115200", "57600", "38400", "19200", "9600"}).Width(150)
		})
		myui.Field(c, T("Data bits"), func() {
			myui.Select(c, &st.Form.DataBits, []string{"8", "7", "6", "5"}).Width(150)
		})
		myui.Field(c, T("Parity"), func() {
			myui.Select(c, &st.Form.Parity, []string{"None", "Even", "Odd", "Mark", "Space"}).Width(150)
		})
		myui.Field(c, T("Stop bits"), func() {
			myui.Select(c, &st.Form.StopBits, []string{"1", "1.5", "2"}).Width(150)
		})
		st.colorGroup(c)
		st.tagsField(c)
		st.descriptionField(c)
	})
}

// tcpPage is the form of a socket with nothing above it: where it is, and
// nothing of the account SSH would need.
func (st *State) tcpPage(c *myui.Context) {
	myui.Form(c, func() {
		st.nameField(c)
		myui.Field(c, T("Host"), func() {
			myui.TextInput(c.Key("form-host"), &st.Form.Host).Placeholder(T("host"))
		}).Error(st.fieldErr("host"))
		myui.Field(c, T("Port"), func() {
			myui.TextInput(c.Key("form-port"), &st.Form.Port).Placeholder("4444").Width(90)
		}).Error(st.fieldErr("port"))
		st.colorGroup(c)
		st.tagsField(c)
		st.descriptionField(c)
		myui.Text(c, T("A plain socket: no protocol, no files, nothing in the clear but what runs there.")).
			FontSize(11).TextColor(c.Theme().TextMuted)
	})
}

// colorSwatch shows the colour the label field has chosen.
func (st *State) colorSwatch(c *myui.Context) {
	t := c.Theme()
	box := myui.Box(c).Size(22, 22).Shrink(0).Radius(5).Border(1, t.Border)
	if ink := colorOf(st.Form.Color); ink.A > 0 {
		box.Background(ink)
	}
}

// ChooseTab turns the dialog to a kind of session, and takes the port
// along with it: a telnet host answers on 23 unless the user said another.
func (st *State) ChooseTab(tab int) {
	was := st.NewTab
	st.NewTab = tab
	// A port that is the old kind's default is not a choice the user
	// made, so the new kind brings its own.
	if st.Form.Port == "" || st.Form.Port == TabPort(was) {
		st.Form.Port = TabPort(tab)
	}
	// The page the user was on may be none of the new kind's: a shell has
	// no terminal page, so turning to one puts them back on the session.
	if st.NewSection == "terminal" && !st.hasTerminal() {
		st.NewSection = "session"
	}
}

// TabPort is the port a kind of session answers on when it is not said.
// A plain socket has none to guess: its placeholder shows an example.
func TabPort(tab int) string {
	switch tab {
	case TabTelnet:
		return "23"
	case TabTCP:
		return ""
	}
	return "22"
}
func tabLabel(tab int) string {
	switch tab {
	case TabShell:
		return T("Shell")
	case TabSSH:
		return "SSH"
	case TabTelnet:
		return T("Telnet")
	case TabTCP:
		return T("Tcp")
	}
	return T("Serial")
}

// pageLabel is what a page of the dialog is called.
func pageLabel(key string) string {
	for _, p := range pages {
		if p.key == key {
			return T(p.label)
		}
	}
	return key
}

// vaultDialog asks for the master password once a run: the saved passwords
// are sealed with it, so without it a host dials with the password typed by
// hand, or not at all. It can be dismissed, and the vault stays locked.
