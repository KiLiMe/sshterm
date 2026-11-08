package ui

import (
	"fmt"
	"strconv"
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
				st.Act.Do(func() { st.NewTab = i })
			}
		}
	})
}

// page is one line of the dialog's tree: a page the right side shows, or
// a heading that only groups the pages under it.
type page struct {
	key   string
	label string
	depth int
	head  bool
}

// pages is the tree of the new-session dialog, as the dialog shows it.
var pages = []page{
	{key: "session", label: "Session"},
	{key: "terminal", label: "Terminal", head: true},
	{key: "bell", label: "Bell", depth: 1},
	{key: "mode", label: "Mode", depth: 1},
	{key: "keyboard", label: "Keyboard", depth: 1},
	{key: "security", label: "Security", depth: 1},
	{key: "log", label: "Log", depth: 1},
	{key: "window", label: "Window", head: true},
	{key: "selection", label: "Selection", depth: 1},
	{key: "ssh", label: "SSH", head: true},
	{key: "connection", label: "Connection", depth: 1},
	{key: "proxy", label: "Proxy", depth: 1},
	{key: "auth", label: "Authentication", depth: 1},
	{key: "agent", label: "Agent", depth: 1},
	{key: "password", label: "Password", depth: 1},
	{key: "kex", label: "Key exchange", depth: 1},
	{key: "mac", label: "MAC hash", depth: 1},
	{key: "pubkey", label: "Public key", depth: 1},
	{key: "sftp", label: "SFTP", depth: 1},
	{key: "x11", label: "X11", depth: 1},
	{key: "modem", label: "X/Y/Z Modem", depth: 1},
}

// dialogTree is the left side of the dialog: the pages of the session.
func (st *State) dialogTree(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Width(200).FillHeight().Shrink(0).Background(t.Surface).
		BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		myui.Scroll(c).Grow(1).Children(func() {
			myui.Column(c).Padding(8, 10).Gap(1).Children(func() {
				// The SSH pages are no part of a shell on this machine, a
				// device or a plain socket: they are left out.
				inSSH := false
				for _, p := range pages {
					p := p
					if p.key == "ssh" {
						inSSH = true
					}
					if inSSH && st.NewTab != TabSSH {
						continue
					}
					row := myui.Row(c).Key("page:"+p.key).Height(26).Shrink(0).Gap(6).Radius(5).
						Padding(0, 8).AlignItems(myui.Center)
					if p.depth > 0 {
						row.PaddingStart(22)
					}
					sel := st.NewSection == p.key
					switch {
					case sel:
						row.Background(t.Selection)
					case row.Hovered() && !p.head:
						row.Background(t.SurfaceHover)
					}
					if p.head {
						row.Cursor(myui.CursorDefault)
					} else {
						row.Cursor(myui.CursorPointer)
					}
					row.Children(func() {
						if p.head {
							myui.Icon(c, iconDown.svg).Size(12, 12).TextColor(t.TextMuted)
						}
						ink := t.Text
						if p.head {
							ink = t.TextMuted
						}
						myui.Text(c, T(p.label)).FontSize(12).TextColor(ink).SingleLine()
					})
					if !p.head && row.Clicked() {
						st.Act.Do(func() { st.NewSection = p.key })
					}
				}
			})
		})
	})
}

// dialogPage is the right side: the page the tree picked, or what the
// session still has not got.
func (st *State) dialogPage(c *myui.Context) {
	if st.NewTab == TabShell {
		if st.NewSection != "" && st.NewSection != "session" {
			st.pageNote(c, pageLabel(st.NewSection), T("Not built yet."))
			return
		}
		st.shellPage(c)
		return
	}
	if st.NewTab != TabSSH && st.NewTab != TabTelnet && st.NewTab != TabSerial &&
		st.NewTab != TabTCP {
		st.pageNote(c, tabLabel(st.NewTab), T("Not built yet."))
		return
	}
	if st.NewSection != "" && st.NewSection != "session" {
		st.pageNote(c, pageLabel(st.NewSection), T("Not built yet."))
		return
	}
	if st.NewTab == TabSerial {
		st.serialPage(c)
		return
	}
	if st.NewTab == TabTCP {
		st.tcpPage(c)
		return
	}
	passwordHelp := "Only when no key works. Never saved."
	if st.Settings.SavePasswords {
		passwordHelp = "Only when no key works. Saved encrypted."
	}
	myui.Form(c, func() {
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
		myui.Field(c, T("Tab colour"), func() {
			myui.Row(c).Gap(8).AlignItems(myui.Center).Children(func() {
				st.colorSwatch(c)
				myui.Select(c, &st.Form.Color, tabColors).Width(150)
			})
		})
		myui.Field(c, T("Group"), func() {
			myui.TextInput(c.Key("form-group"), &st.Form.Group).Placeholder(T("[nested] a>b>c"))
		})
		if st.NewTab == TabTelnet {
			st.tagsField(c)
			myui.Field(c, T("Description"), func() {
				myui.TextInput(c.Key("form-description"), &st.Form.Description).Placeholder(T("Optional"))
			})
			myui.Text(c, T("Telnet sends what you type in the clear.")).FontSize(11).
				TextColor(c.Theme().TextMuted)
			return
		}
		myui.Field(c, T("Terminal"), func() {
			myui.TextInput(c.Key("form-terminal"), &st.Form.Terminal).Placeholder("xterm-256color")
		})
		myui.Field(c, T("System"), func() {
			myui.TextInput(c.Key("form-system"), &st.Form.System).Placeholder("linux")
		})
		myui.Field(c, T("Charset"), func() {
			myui.TextInput(c.Key("form-charset"), &st.Form.Charset).Placeholder("UTF-8")
		})
		st.tagsField(c)
		myui.Field(c, T("Description"), func() {
			myui.TextInput(c.Key("form-description"), &st.Form.Description).Placeholder(T("Optional"))
		})
		myui.Field(c, T("SFTP"), func() {
			myui.Checkbox(c, &st.Form.SFTP, T("Show a file browser for this host"))
		}).Description(T("Remembered; the browser is not written yet."))
		myui.Field(c, T("Forwards"), func() {
			myui.Column(c).Gap(6).Children(func() {
				for i := range st.Form.Forwards {
					i := i
					myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
						myui.TextInput(c.Key(fmt.Sprintf("form-fwd-listen-%d", i)),
							&st.Form.Forwards[i].Listen).Placeholder("127.0.0.1:8080").Width(190)
						myui.Text(c, "→").FontSize(12).TextColor(c.Theme().TextMuted)
						myui.TextInput(c.Key(fmt.Sprintf("form-fwd-to-%d", i)),
							&st.Form.Forwards[i].To).Placeholder("localhost:80").Width(190)
						myui.Button(c, "×").OnClick(func() {
							st.Form.Forwards = append(st.Form.Forwards[:i:i], st.Form.Forwards[i+1:]...)
						})
					})
				}
				myui.Button(c, T("+ Add tunnel")).Width(150).OnClick(func() {
					st.Form.Forwards = append(st.Form.Forwards, store.Forward{})
				})
			})
		}).Description(T("A port on this machine that reaches an address through the server."))
		myui.Field(c, T("User"), func() {
			myui.TextInput(c.Key("form-user"), &st.Form.User).Placeholder(T("me"))
		})
		myui.Field(c, T("Key"), func() {
			myui.TextInput(c.Key("form-key"), &st.Form.Key).Placeholder("~/.ssh/id_ed25519")
		}).Description(T("Empty tries ~/.ssh/id_ed25519, then id_rsa, id_ecdsa"))
		myui.Field(c, T("Password"), func() {
			myui.TextInput(c.Key("form-password"), &st.Form.Password).Password()
		}).Description(T(passwordHelp))
	})
}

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

// tabLabel is what a kind of session is called in the dialog's tabs.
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

// settingsSections are the sections of the settings page, in the order the
// list on its left shows them.
var settingsSections = []string{"General", "Panel", "Security", "About"}

// settingsIcons is the picture beside each section of that list.
var settingsIcons = []*icon{iconSettings, iconSplitSide, iconLock, iconBooklet}

// settingsPage is the settings as a page of the window rather than a card in
// the middle of one: the sections down the left, the one picked as cards on
// the right, and the three buttons that keep them or drop them under that.
func (st *State) settingsPage(c *myui.Context) {
	t := c.Theme()
	if st.SettingsSection < 0 || st.SettingsSection >= len(settingsSections) {
		st.SettingsSection = 0
	}
	myui.Row(c).Fill().FillHeight().AlignItems(myui.Stretch).Children(func() {
		myui.Column(c).Width(210).Shrink(0).FillHeight().Gap(2).Padding(10).
			Background(t.Surface).BorderWidth(0, 0, 0, 1).Children(func() {
			myui.Text(c, T("Settings")).FontSize(15).Bold().Padding(8, 8)
			for i, name := range settingsSections {
				i, name := i, name
				row := myui.Row(c).Key("settings:"+strconv.Itoa(i)).Height(36).Shrink(0).
					Padding(0, 10).Radius(8).Gap(8).AlignItems(myui.Center).Cursor(myui.CursorPointer)
				if i == st.SettingsSection {
					row = row.Background(t.Selection)
				}
				row.Children(func() {
					myui.Icon(c, settingsIcons[i].svg).Size(16, 16).TextColor(t.TextMuted)
					myui.Text(c, T(name)).FontSize(13)
				})
				if row.Clicked() {
					st.SettingsSection = i
				}
			}
		})
		myui.Column(c).Fill().FillHeight().Children(func() {
			myui.Row(c).FillWidth().Shrink(0).Gap(10).Padding(14, 24).AlignItems(myui.Center).
				Children(func() {
					myui.Text(c, T(settingsSections[st.SettingsSection])).FontSize(20).Bold()
					myui.Spacer(c)
					myui.Button(c, T("Close")).OnClick(func() { st.CloseSettings(true) })
				})
			myui.Scroll(c).Grow(1).FillHeight().Children(func() {
				myui.Column(c).FillWidth().Gap(12).Padding(0, 24).Children(func() {
					switch st.SettingsSection {
					case 0:
						st.settingsGeneral(c)
					case 1:
						st.settingsPanelSection(c)
					case 2:
						st.settingsSecurity(c)
					default:
						st.settingsAbout(c)
					}
					myui.Spacer(c).Height(12)
				})
			})
			myui.Row(c).FillWidth().Shrink(0).Gap(8).Padding(14, 24).Justify(myui.End).
				Children(func() {
					myui.Button(c, T("Cancel")).OnClick(func() { st.CloseSettings(false) })
					myui.Button(c, T("Apply")).OnClick(func() {
						st.Act.SaveSettings()
						st.SettingsBefore = st.Settings
					})
					myui.PrimaryButton(c, T("OK")).OnClick(func() { st.CloseSettings(true) })
				})
		})
	})
}

// CloseSettings leaves the page, keeping what was changed or putting the copy
// of the settings back. The page writes into the settings as it is used, so
// dropping is a restore, not a save.
func (st *State) CloseSettings(keep bool) {
	st.SettingsOpen = false
	if keep {
		st.Act.SaveSettings()
		return
	}
	was := st.SettingsBefore
	st.Settings = was
	st.Vault = was.Vault
	st.VaultPassword = ""
	st.Reconnect = was.ReconnectOn()
	if st.LangOf(st.LangLabel) != was.Lang {
		st.LangLabel = st.LabelOf(was.Lang)
		st.Act.SetLang(was.Lang)
	}
	st.Act.Invalidate()
}

// settingsCard is one boxed group of settings, the title above its fields.
func (st *State) settingsCard(c *myui.Context, title string, body func()) {
	t := c.Theme()
	myui.Column(c).FillWidth().Shrink(0).Gap(10).Padding(18).Radius(10).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		if title != "" {
			myui.Column(c).FillWidth().Gap(10).Shrink(0).Children(func() {
				myui.Text(c, T(title)).FontSize(13).Bold()
				myui.Spacer(c).FillWidth().Height(1).Background(t.Border)
			})
		}
		body()
	})
}

// settingsNote is the line under a card that says what it is for.
func (st *State) settingsNote(c *myui.Context, text string) {
	myui.Text(c, T(text)).FontSize(12).TextColor(c.Theme().TextMuted)
}

func (st *State) settingsGeneral(c *myui.Context) {
	st.settingsCard(c, "Startup", func() {
		myui.RadioGroup(c, func() {
			myui.Radio(c, &st.Settings.Startup, store.StartupNone, T("No session"))
			myui.Radio(c, &st.Settings.Startup, store.StartupLast, T("Last session"))
			myui.Radio(c, &st.Settings.Startup, store.StartupShell, T("Default terminal"))
		})
		st.settingsNote(c, "What the window opens with: nothing, the tabs it had when it last closed, or a local shell.")
	})
	st.settingsCard(c, "Language", func() {
		label := myui.Select(c, &st.LangLabel, []string{"English", "中文"})
		if label.Changed() {
			st.Act.Do(func() { st.Act.SetLang(st.LangOf(st.LangLabel)) })
		}
	})
	st.settingsCard(c, "Reconnect", func() {
		myui.Checkbox(c, &st.Reconnect, T("Reconnect automatically"))
		st.settingsNote(c, "A session whose connection drops dials again, three times, before it stays dead.")
	})
	st.settingsCard(c, "Terminal", func() {
		// One row a field, as the other cards do: a label of the same width
		// and the control after it.
		myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
			myui.Text(c, T("Font")).Width(90)
			myui.TextInput(c.Key("settings-font"), &st.Settings.Font).
				Placeholder(T("monospace")).Width(280)
		})
		myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
			myui.Text(c, T("Size")).Width(90)
			myui.NumberInput(c, &st.Settings.FontSize, 9, 28, 1).Width(90)
		})
		myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
			myui.Text(c, T("Line height")).Width(90)
			myui.NumberInput(c, &st.Settings.LineHeight, 0.8, 2, 0.05).Width(90)
		})
		myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
			myui.Text(c, T("Theme")).Width(90)
			// The options are the labels the select shows, so the choice is
			// found by the label that came back, as the panel's place is.
			labels := []string{T("Window"), T("Dark"), T("Light")}
			keys := []string{"", "dark", "light"}
			now := 0
			for i, k := range keys {
				if k == st.Settings.TermTheme {
					now = i
				}
			}
			pick := labels[now]
			if myui.Select(c, &pick, labels).Width(160).Changed() {
				for i, l := range labels {
					if l == pick {
						st.Settings.TermTheme = keys[i]
					}
				}
			}
		})
		st.settingsNote(c, "The font, its size and the colors of the terminal: the open ones change at once, and the next ones start this way.")
	})
}

// settingsPanelSection is where the panel sits and what it lists.
func (st *State) settingsPanelSection(c *myui.Context) {
	labels := make([]string, len(panelDocks))
	now := 0
	for i, d := range panelDocks {
		labels[i] = T(d.label)
		if d.key == st.PanelDock || (d.key == "right" && st.PanelDock == "") {
			now = i
		}
	}
	st.settingsCard(c, "Place", func() {
		pick := labels[now]
		if myui.Select(c, &pick, labels).Changed() {
			for i, l := range labels {
				if l == pick {
					st.PanelDock = panelDocks[i].key
				}
			}
		}
		st.settingsNote(c, "Which side the panel takes: the whole height of one, or half of one.")
	})
	st.settingsCard(c, "Views", func() {
		st.settingsNote(c, "The panel keeps its place and the view it was left on; the tabs of every view are on the rail.")
	})
}

// settingsSecurity is what protects the saved passwords.
func (st *State) settingsSecurity(c *myui.Context) {
	st.settingsCard(c, "Passwords", func() {
		myui.Checkbox(c, &st.Settings.SavePasswords, T("Remember passwords"))
		st.settingsNote(c, st.passwordNote())
	})
	st.settingsCard(c, "Master password", func() {
		myui.Checkbox(c, &st.Vault, T("Protect passwords with a master password"))
		st.settingsNote(c, "A password of its own seals the saved ones, so that another account cannot read them; it is asked for once a run, and never saved.")
		myui.Row(c).Gap(6).AlignItems(myui.Center).Children(func() {
			myui.TextInput(c.Key("settings-vault"), &st.VaultPassword).Password().
				Placeholder(T("The master password")).Width(260)
			if st.Act.VaultLocked() {
				myui.Button(c, T("Unlock")).OnClick(func() {
					st.Act.Do(func() { st.Act.UnlockVault(st.VaultPassword) })
				})
			}
		})
	})
}

func (st *State) settingsAbout(c *myui.Context) {
	st.settingsCard(c, "", func() {
		myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
			myui.Icon(c, iconTerminal.svg).Size(28, 28).TextColor(c.Theme().Accent)
			myui.Text(c, "sshterm").FontSize(18).Bold()
		})
		st.settingsNote(c, "A terminal and an SSH client, on mygo.")
		myui.Text(c, "github.com/KiLiMe/sshterm").FontSize(12).TextColor(c.Theme().TextMuted)
	})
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
