package ui

import (
	"fmt"
	"strings"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// askDialog asks the one thing that stopped the connection: whether to
// trust a host key, or the password the server wants.
func (st *State) askDialog(c *myui.Context) {
	t := c.Theme()
	open := st.Ask != nil
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(20).Width(440).Children(func() {
			if k := st.Ask.Key; k != nil {
				myui.Text(c, T("Unknown host key")).FontSize(16).Bold()
				myui.Text(c, st.Ask.Addr+" "+T("is not in known_hosts.")).FontSize(12).TextColor(t.TextMuted)
				myui.Text(c, k.Type()+" "+k.Fingerprint()).FontSize(12)
				myui.Text(c, T("Trust it and connect? Compare it with the server if you can.")).FontSize(12).TextColor(t.TextMuted)
				if st.Ask.Err != "" {
					myui.Text(c, st.Ask.Err).FontSize(12).TextColor(t.Danger)
				}
				myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
					myui.Button(c, T("Cancel")).OnClick(func() { st.Act.Do(func() { st.Ask = nil }) })
					myui.PrimaryButton(c, T("Trust and connect")).OnClick(func() { st.Act.Do(st.trustKey) })
				})
				return
			}
			myui.Text(c, T("Password")).FontSize(16).Bold()
			myui.Text(c, st.Ask.Addr).FontSize(12).TextColor(t.TextMuted)
			myui.Form(c, func() {
				myui.Field(c, T("Password"), func() {
					myui.TextInput(c.Key("ask-password"), &st.Ask.Value).Password().OnSubmit(func() {
						st.Act.Do(st.submitPassword)
					})
				}).Error(st.Ask.Err)
				myui.Checkbox(c, &st.Remember, T("Remember passwords"))
			})
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.Button(c, T("Cancel")).OnClick(func() { st.Act.Do(func() { st.Ask = nil }) })
				myui.PrimaryButton(c, T("Connect")).OnClick(func() { st.Act.Do(st.submitPassword) })
			})
		})
	})
	if !open {
		// Escape or a click outside the dialog: the question goes away.
		st.Ask = nil
	}
}

// trustKey records the host key and dials again.
func (st *State) trustKey() {
	k := st.Ask
	if k == nil || k.Key == nil {
		return
	}
	if err := k.Key.Trust(); err != nil {
		k.Err = T("Could not write known_hosts: ") + err.Error()
		return
	}
	st.Ask = nil
	st.Act.ConnectNew(k.Host, k.Password)
}

// submitPassword dials again with the password the prompt holds.
func (st *State) submitPassword() {
	k := st.Ask
	if k == nil {
		return
	}
	if k.Value == "" {
		k.Err = T("The password is empty.")
		return
	}
	// The checkbox of the prompt is the setting itself, so a password the
	// user asks to keep is kept from now on.
	st.Settings.SavePasswords = st.Remember
	st.Act.SaveSettings()
	if st.Remember {
		st.Act.KeepPassword(k.Host.ID(), k.Value)
	}
	st.Ask = nil
	st.Act.ConnectNew(k.Host, k.Value)
}

// manageDialog lists the saved hosts, to edit or forget them.
func (st *State) manageDialog(c *myui.Context) {
	t := c.Theme()
	open := st.Managing
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(20).Width(480).Children(func() {
			myui.Text(c, T("Saved hosts")).FontSize(16).Bold()
			if len(st.Hosts) == 0 {
				myui.Text(c, T("None yet.")).FontSize(12).TextColor(t.TextMuted)
			} else {
				myui.Scroll(c).MaxHeight(320).Children(func() {
					myui.Column(c).Gap(6).Children(func() {
						for i, h := range st.Hosts {
							i, h := i, h
							myui.Row(c).Key(h.ID()).Gap(8).AlignItems(myui.Center).Children(func() {
								myui.Column(c).Grow(1).Children(func() {
									myui.Text(c, h.Label())
									myui.Text(c, h.ID()).FontSize(11).TextColor(t.TextMuted)
								})
								myui.Button(c, T("Edit")).OnClick(func() { st.Act.Do(func() { st.Act.EditHost(i) }) })
								myui.Button(c, T("Delete")).OnClick(func() { st.Act.Do(func() { st.Act.DeleteHost(i) }) })
							})
						}
					})
				})
			}
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.PrimaryButton(c, T("New")).OnClick(func() {
					st.Act.Do(func() {
						st.Managing = false
						st.Act.OpenForm()
					})
				})
				myui.Button(c, T("Close")).OnClick(func() { st.Act.Do(func() { st.Managing = false }) })
			})
		})
	})
	if !open {
		st.Managing = false
	}
}

// dialog is the new-session dialog: the kinds of session along the top,
// the pages of the chosen one on the left, the page itself on the right.
// Only SSH is built; the rest is the frame the others grow in.
// DialogTitle is what the connection dialog is called: a new session, or
// the host being edited.
func (st *State) DialogTitle() string {
	if st.Edit >= 0 {
		return T("Edit connection")
	}
	return T("New session")
}

// DialogView draws the connection dialog, in a window of its own: the card
// fills the window, which the user can move anywhere, past the edge of the
// screen too.
func DialogView(c *myui.Context, st *State) {
	st.WindowW, st.WindowH = c.Size()
	t := c.Theme()
	myui.Column(c).Fill().Background(t.Background).Children(func() {
		st.dialogBar(c, st.DialogTitle())
		st.dialogBody(c)
		st.dialogFooter(c)
	})
}

// dialogBody is the tabs, the tree of pages, and the page itself.
func (st *State) dialogBody(c *myui.Context) {
	st.dialogTabs(c)
	myui.Row(c).Grow(1).Shrink(1).FillWidth().AlignItems(myui.Stretch).Children(func() {
		st.dialogTree(c)
		myui.Scroll(c).Grow(1).FillHeight().Children(func() {
			myui.Column(c).FillWidth().Padding(18, 18).Gap(10).Children(func() {
				st.dialogPage(c)
			})
		})
	})
}

// dialogBar is the strip the dialog is titled with.
func (st *State) dialogBar(c *myui.Context, title string) {
	t := c.Theme()
	// The bar is the window's title bar: the window has none of its own,
	// so the bar is what drags it, and its ✕ is what closes it. A press
	// starts a drag on the element it lands on, not on that element's
	// parents, so the drag is on the row and on everything in it that is
	// not the ✕: the title and the space beside it both move the window.
	myui.Row(c).Height(40).Shrink(0).FillWidth().Padding(0, 12).Gap(8).
		Background(t.Background).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
		AlignItems(myui.Center).DragWindow().Children(func() {
		myui.Text(c, title).FontSize(12).Bold().TextColor(t.Text).SingleLine().DragWindow()
		myui.Spacer(c).DragWindow()
		x := myui.Box(c).Size(20, 20).Shrink(0).Radius(4).AlignItems(myui.Center).
			Justify(myui.Center).Cursor(myui.CursorPointer).Label(T("Close"))
		if x.Hovered() {
			x.Background(t.SurfaceHover)
		}
		x.Children(func() {
			myui.Icon(c, iconClose.svg).Size(12, 12).TextColor(t.TextMuted)
		})
		if x.Clicked() {
			st.Act.Do(st.Act.CloseForm)
		}
	})
}

// dialogTabs is the row of kinds of session the dialog can add.
func (st *State) dialogTabs(c *myui.Context) {
	t := c.Theme()
	myui.Row(c).Height(38).Shrink(0).FillWidth().Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		for i := TabShell; i <= TabSerial; i++ {
			i := i
			name := tabLabel(i)
			on := i == st.NewTab
			tab := myui.Row(c).Grow(1).FillHeight().AlignItems(myui.Center).
				Justify(myui.Center).Cursor(myui.CursorPointer).Label(name)
			switch {
			case on:
				tab.Background(t.Background)
			case tab.Hovered():
				tab.Background(t.SurfaceHover)
			}
			tab.Children(func() {
				ink := t.TextMuted
				if on {
					ink = t.Text
				}
				myui.Text(c, name).FontSize(12).TextColor(ink)
			})
			if tab.Clicked() {
				st.Act.Do(func() { st.ChooseTab(i) })
			}
		}
	})
}

// page is one line of the dialog's tree: a page the right side shows.
type page struct {
	key   string
	label string
}

// pages is the tree of the new-session dialog, as the dialog shows it.
// Only pages that hold something are listed: a heading over a page that
// says "Not built yet" is a promise the window does not keep.
var pages = []page{
	{key: "session", label: "Session"},
	{key: "terminal", label: "Terminal"},
	{key: "ssh", label: "SSH"},
}

// dialogTree is the left side of the dialog: the pages of the session.
func (st *State) dialogTree(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Width(200).FillHeight().Shrink(0).Background(t.Surface).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		myui.Scroll(c).Grow(1).Children(func() {
			myui.Column(c).Padding(8, 10).Gap(1).Children(func() {
				for _, p := range pages {
					p := p
					// The terminal page belongs to an SSH session only: a
					// shell runs here, a device answers, a socket speaks no
					// protocol, and telnet is told nothing but the size.
					if p.key == "terminal" && !st.hasTerminal() {
						continue
					}
					// The algorithms are the SSH ones: telnet speaks none of
					// them, and the other kinds do not speak SSH.
					if p.key == "ssh" && st.NewTab != TabSSH {
						continue
					}
					row := myui.Row(c).Key("page:"+p.key).Height(26).Shrink(0).Gap(6).Radius(5).
						Padding(0, 8).AlignItems(myui.Center).Cursor(myui.CursorPointer)
					sel := st.NewSection == p.key
					switch {
					case sel:
						row.Background(t.Selection)
					case row.Hovered():
						row.Background(t.SurfaceHover)
					}
					row.Children(func() {
						myui.Text(c, T(p.label)).FontSize(12).TextColor(t.Text).SingleLine()
					})
					if row.Clicked() {
						st.Act.Do(func() { st.NewSection = p.key })
					}
				}
			})
		})
	})
}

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

// nameHostPort is the head of the SSH and telnet pages: what to call the
// host, where it is, and the port it answers on.
func (st *State) nameHostPort(c *myui.Context) {
	myui.Field(c, T("Name"), func() {
		myui.TextInput(c.Key("form-name"), &st.Form.Name).Placeholder(T("Optional"))
	})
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

// terminalFields is what the server is told the terminal is. System and
// charset are remembered on the host but nothing acts on them, so they are
// not offered until something does.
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

// forwardsField is the tunnels of the host: a port on this machine and the
// address it reaches through the server.
func (st *State) forwardsField(c *myui.Context) {
	myui.Field(c, T("Forwards"), func() {
		myui.Column(c).Gap(6).Children(func() {
			for i := range st.Form.Forwards {
				i := i
				myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
					myui.TextInput(c.Key(fmt.Sprintf("form-fwd-listen-%d", i)),
						&st.Form.Forwards[i].Listen).Placeholder("127.0.0.1:8080").Width(190)
					if st.Form.Forwards[i].SOCKS {
						// A proxy reaches wherever each client asks, so it has no
						// address of its own to write down.
						myui.Text(c, T("SOCKS5")).FontSize(12).TextColor(c.Theme().TextMuted).Width(240)
					} else {
						myui.Text(c, "→").FontSize(12).TextColor(c.Theme().TextMuted)
						myui.TextInput(c.Key(fmt.Sprintf("form-fwd-to-%d", i)),
							&st.Form.Forwards[i].To).Placeholder("localhost:80").Width(190)
					}
					myui.Button(c, "×").OnClick(func() {
						st.Form.Forwards = append(st.Form.Forwards[:i:i], st.Form.Forwards[i+1:]...)
					})
				})
			}
			myui.Row(c).Gap(6).Children(func() {
				myui.Button(c, T("+ Add tunnel")).Width(150).OnClick(func() {
					st.Form.Forwards = append(st.Form.Forwards, store.Forward{})
				})
				myui.Button(c, T("+ Add SOCKS proxy")).Width(170).OnClick(func() {
					st.Form.Forwards = append(st.Form.Forwards, store.Forward{SOCKS: true})
				})
			})
		})
	}).Description(T("A port on this machine that reaches an address through the server."))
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
		myui.Field(c, T("Name"), func() {
			myui.TextInput(c.Key("form-name"), &st.Form.Name).Placeholder(T("Optional"))
		})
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
		myui.Field(c, T("Tab colour"), func() {
			myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
				st.colorSwatch(c)
				myui.Select(c, &st.Form.Color, tabColors).Width(150)
			})
		})
		myui.Field(c, T("Group"), func() {
			myui.TextInput(c.Key("form-group"), &st.Form.Group).Placeholder(T("[nested] a>b>c"))
		})
		st.tagsField(c)
		myui.Field(c, T("Description"), func() {
			myui.TextInput(c.Key("form-description"), &st.Form.Description).Placeholder(T("Optional"))
		})
	})
}

// tagsField is the row of words the panel's filter matches besides the
// name, with the box that adds one.
func (st *State) tagsField(c *myui.Context) {
	t := c.Theme()
	myui.Field(c, T("Tags"), func() {
		myui.Column(c).Gap(6).Children(func() {
			if len(st.Form.Tags) > 0 {
				myui.Row(c).Gap(6).Children(func() {
					for i := range st.Form.Tags {
						i := i
						chip := myui.Row(c).Key(fmt.Sprintf("form-tag-%d", i)).Gap(4).
							Padding(2, 7).Radius(10).Background(t.SurfaceHover).
							AlignItems(myui.Center).Cursor(myui.CursorPointer)
						chip.Children(func() {
							myui.Text(c, st.Form.Tags[i]).FontSize(11).TextColor(t.Text)
							myui.Text(c, "×").FontSize(11).TextColor(t.TextMuted)
						})
						if chip.Clicked() {
							st.Form.Tags = append(st.Form.Tags[:i:i], st.Form.Tags[i+1:]...)
						}
					}
				})
			}
			myui.TextInput(c.Key("form-tag"), &st.Form.TagDraft).
				Placeholder(T("Type a tag and press Enter")).OnSubmit(st.addTag)
		})
	}).Description(T("The filter above the hosts matches them too."))
}

// addTag keeps the tag being typed, unless it is empty or already there.
func (st *State) addTag() {
	tag := strings.TrimSpace(st.Form.TagDraft)
	st.Form.TagDraft = ""
	if tag == "" {
		return
	}
	for _, have := range st.Form.Tags {
		if strings.EqualFold(have, tag) {
			return
		}
	}
	st.Form.Tags = append(st.Form.Tags, tag)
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
		myui.Field(c, T("Name"), func() {
			myui.TextInput(c.Key("form-name"), &st.Form.Name).Placeholder(T("Optional"))
		})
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
		myui.Field(c, T("Tab colour"), func() {
			myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
				st.colorSwatch(c)
				myui.Select(c, &st.Form.Color, tabColors).Width(150)
			})
		})
		myui.Field(c, T("Group"), func() {
			myui.TextInput(c.Key("form-group"), &st.Form.Group).Placeholder(T("[nested] a>b>c"))
		})
		st.tagsField(c)
		myui.Field(c, T("Description"), func() {
			myui.TextInput(c.Key("form-description"), &st.Form.Description).Placeholder(T("Optional"))
		})
	})
}

// tcpPage is the form of a socket with nothing above it: where it is, and
// nothing of the account SSH would need.
func (st *State) tcpPage(c *myui.Context) {
	myui.Form(c, func() {
		myui.Field(c, T("Name"), func() {
			myui.TextInput(c.Key("form-name"), &st.Form.Name).Placeholder(T("Optional"))
		})
		myui.Field(c, T("Host"), func() {
			myui.TextInput(c.Key("form-host"), &st.Form.Host).Placeholder(T("host"))
		}).Error(st.fieldErr("host"))
		myui.Field(c, T("Port"), func() {
			myui.TextInput(c.Key("form-port"), &st.Form.Port).Placeholder("4444").Width(90)
		}).Error(st.fieldErr("port"))
		myui.Field(c, T("Tab colour"), func() {
			myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
				st.colorSwatch(c)
				myui.Select(c, &st.Form.Color, tabColors).Width(150)
			})
		})
		myui.Field(c, T("Group"), func() {
			myui.TextInput(c.Key("form-group"), &st.Form.Group).Placeholder(T("[nested] a>b>c"))
		})
		st.tagsField(c)
		myui.Field(c, T("Description"), func() {
			myui.TextInput(c.Key("form-description"), &st.Form.Description).Placeholder(T("Optional"))
		})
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

// dialogFooter is the row of what the dialog can do.
func (st *State) dialogFooter(c *myui.Context) {
	t := c.Theme()
	myui.Row(c).Height(54).Shrink(0).FillWidth().Padding(0, 14).Gap(8).
		AlignItems(myui.Center).Background(t.Surface).BorderWidth(1, 0, 0, 0).
		BorderColor(t.Border).Children(func() {
		myui.Button(c, T("Edit default settings… (E)")).Disabled(true)
		myui.Spacer(c)
		myui.Button(c, T("Cancel")).OnClick(func() { st.Act.Do(st.Act.CloseForm) })
		save := myui.PrimaryButton(c, T("Save"))
		if st.NewTab != TabSSH && st.NewTab != TabTelnet && st.NewTab != TabSerial &&
			st.NewTab != TabTCP && st.NewTab != TabShell {
			save.Disabled(true)
		}
		save.OnClick(func() { st.Act.Do(st.Act.Submit) })
	})
}

// pageNote is what a page says while it has nothing to show.
func (st *State) pageNote(c *myui.Context, title, note string) {
	t := c.Theme()
	myui.Column(c).FillWidth().Gap(6).Padding(0, 40).AlignItems(myui.Center).Children(func() {
		myui.Text(c, title).FontSize(13).Bold().TextColor(t.TextMuted)
		myui.Text(c, note).FontSize(12).TextColor(t.TextMuted)
	})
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
func (st *State) vaultDialog(c *myui.Context) {
	t := c.Theme()
	open := st.VaultPrompt
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(20).Width(420).Children(func() {
			myui.Text(c, T("Unlock the vault")).FontSize(16).Bold()
			myui.Text(c, T("Saved passwords are sealed with the master password, which is never written to the disk.")).
				FontSize(12).TextColor(t.TextMuted)
			myui.Form(c, func() {
				myui.Field(c, T("The master password"), func() {
					myui.TextInput(c.Key("vault-unlock"), &st.VaultUnlock).Password().OnSubmit(func() {
						st.Act.Do(st.submitVault)
					})
				}).Error(st.VaultUnlockErr)
			})
			myui.Row(c).Gap(8).Justify(myui.End).Children(func() {
				myui.Button(c, T("Later")).OnClick(func() {
					st.Act.Do(func() { st.VaultPrompt = false })
				})
				myui.PrimaryButton(c, T("Unlock")).OnClick(func() {
					st.Act.Do(st.submitVault)
				})
			})
		})
	})
	if !open {
		st.VaultPrompt = false
	}
}

// submitVault takes the password typed into the card to the vault.
func (st *State) submitVault() {
	if err := st.Act.UnlockVault(st.VaultUnlock); err != nil {
		st.VaultUnlockErr = err.Error()
		return
	}
	st.VaultUnlock, st.VaultUnlockErr, st.VaultPrompt = "", "", false
}

// passwordNote says what seals the saved passwords: the master password
// when the vault is on, this Windows account when it is not.
func (st *State) passwordNote() string {
	if st.Vault {
		return T("Saved passwords are sealed with the master password, which is never written to the disk.")
	}
	return T("Saved passwords are encrypted with your Windows account, and only for it.")
}

// aboutDialog names the app, its version, and what it is built on.
func (st *State) aboutDialog(c *myui.Context) {
	open := st.About
	myui.Modal(c, &open, func() {
		myui.Column(c).Gap(10).Padding(24).Width(380).Children(func() {
			myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
				myui.Icon(c, iconTerminal.svg).Size(28, 28).TextColor(c.Theme().Accent)
				myui.Text(c, "sshterm").FontSize(18).Bold()
			})
			myui.Text(c, T("A terminal and an SSH client, on mygo.")).FontSize(12).TextColor(c.Theme().TextMuted)
			myui.Text(c, "github.com/KiLiMe/sshterm").FontSize(12).TextColor(c.Theme().TextMuted)
			myui.Row(c).Justify(myui.End).Children(func() {
				myui.PrimaryButton(c, T("Done")).OnClick(func() { st.Act.Do(func() { st.About = false }) })
			})
		})
	})
	if !open {
		st.About = false
	}
}

// langOf is the language of a label of the language picker.
func (st *State) LangOf(label string) string {
	if label == "中文" {
		return "zh"
	}
	return "en"
}

// labelOf is the picker's label for a language.
func (st *State) LabelOf(l string) string {
	if l == "zh" {
		return "中文"
	}
	return "English"
}

// fieldErr is the complaint about this field, or nothing.
func (st *State) fieldErr(field string) string {
	if st.FormErrOn == field {
		return st.FormErr
	}
	return ""
}
