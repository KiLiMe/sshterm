package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// askDialog asks the one thing that stopped the connection: whether to
// trust a host key, or the password the server wants.
func (st *State) askDialog(c *myui.Context) {
	t := c.Theme()
	// Escape or a click outside the dialog: the question goes away.
	if !modalCard(c, st.Ask != nil, func() {
		myui.Column(c).Gap(10).Padding(20).Width(440).Children(func() {
			if k := st.Ask.Changed; k != nil {
				myui.Text(c, T("Host key changed")).FontSize(16).Bold()
				myui.Text(c, st.Ask.Addr+" "+T("is not the key known_hosts has.")).FontSize(12).TextColor(t.TextMuted)
				for _, was := range k.Old() {
					myui.Text(c, T("Saved: ")+was).FontSize(12).TextColor(t.TextMuted)
				}
				myui.Text(c, T("Now: ")+k.Type()+" "+k.Fingerprint()).FontSize(12)
				myui.Text(c, T("A reinstalled server is the usual reason. If it was not, stop here: this key may be someone else's.")).
					FontSize(12).TextColor(t.Danger)
				askNote(c, st.Ask)
				cardFooterBusy(c, "Cancel", func() { st.Act.Do(func() { st.Ask = nil }) },
					"Replace the saved key and connect", func() { st.Act.Do(st.replaceKey) }, st.Ask.Busy)
				return
			}
			if k := st.Ask.Key; k != nil {
				myui.Text(c, T("Unknown host key")).FontSize(16).Bold()
				myui.Text(c, st.Ask.Addr+" "+T("is not in known_hosts.")).FontSize(12).TextColor(t.TextMuted)
				myui.Text(c, k.Type()+" "+k.Fingerprint()).FontSize(12)
				myui.Text(c, T("Trust it and connect? Compare it with the server if you can.")).FontSize(12).TextColor(t.TextMuted)
				askNote(c, st.Ask)
				cardFooterBusy(c, "Cancel", func() { st.Act.Do(func() { st.Ask = nil }) },
					"Trust and connect", func() { st.Act.Do(st.trustKey) }, st.Ask.Busy)
				return
			}
			myui.Text(c, T("Password")).FontSize(16).Bold()
			myui.Text(c, st.Ask.Addr).FontSize(12).TextColor(t.TextMuted)
			if st.Ask.TunnelListen != "" {
				// A tunnel asks for the same thing a tab does, and says which
				// of them is waiting on the answer (ADR-66).
				myui.Text(c, T("The tunnel needs this to open: ")+st.Ask.TunnelListen).
					FontSize(12).TextColor(t.TextMuted)
			}
			myui.Form(c, func() {
				myui.Field(c, T("Password"), func() {
					myui.TextInput(c.Key("ask-password"), &st.Ask.Value).Password().ReadOnly(st.Ask.Busy).
						OnSubmit(func() {
							st.Act.Do(st.submitPassword)
						})
				}).Error(st.Ask.Err)
				myui.Checkbox(c, &st.Remember, T("Remember passwords"))
			})
			askNote(c, st.Ask)
			button := "Connect"
			if st.Ask.TunnelListen != "" {
				button = "Start the tunnel"
			}
			cardFooterBusy(c, "Cancel", func() { st.Act.Do(func() { st.Ask = nil }) },
				button, func() { st.Act.Do(st.submitPassword) }, st.Ask.Busy)
		})
	}) {
		st.Ask = nil
	}
}

// replaceKey forgets the recorded host key, saves the new one, and dials
// again: the same trust decision the unknown key card asks, with the record
// it has to displace shown beside the key that came instead.
func (st *State) replaceKey() {
	k := st.Ask
	if k == nil || k.Changed == nil {
		return
	}
	if err := k.Changed.Replace(); err != nil {
		k.Err = T("Could not write known_hosts: ") + err.Error()
		return
	}
	st.askAgain(k)
	st.connectAsk(k, k.Password)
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
	st.askAgain(k)
	st.connectAsk(k, k.Password)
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
	st.askAgain(k)
	st.connectAsk(k, k.Value)
}

// askAgain keeps the card up with the answer given and the dial it started
// still out: a card that vanished left a blank window for as long as a server
// takes to say it turned the password down, which reads as nothing happening.
// The app takes it down when the dial is done with, whether it opened a tab or
// ended in a failure the tab reports (App.answered).
func (st *State) askAgain(k *Ask) {
	k.Err = ""
	k.Busy = true
	st.Ask = k
}

// connectAsk dials again once the question is answered: in the tab it came
// from when a reconnect asked it, on the tunnel when a tunnel asked it, in a
// tab of its own otherwise.
func (st *State) connectAsk(k *Ask, password string) {
	switch {
	case k.TunnelListen != "":
		st.Act.StartTunnelWith(k.Host.ID(), k.TunnelListen, password)
	case k.Session != nil:
		st.Act.ReconnectWith(k.Session, password)
	default:
		st.Act.ConnectNew(k.Host, password)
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

// ConnectView draws the connection form in a window of its own (ADR-67): the
// bar it is dragged by, the tabs and the tree of pages under it, the page
// itself, and the buttons at the bottom. It does not touch State.WindowW/H:
// those are the session window's size, and the docks laid out by it, not this
// window's.
func ConnectView(c *myui.Context, st *State) {
	// Escape is the ✕, as in every window of the app's own (formWindow): it
	// leaves the form the way Cancel does, dropping the copy it was editing.
	st.formWindow(c, st.DialogTitle(), st.Act.CloseForm, func() {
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

// DialogBarHeight is the height of the dialog's own bar: the inset the
// window keeps clear and the bar drawn in it are one number, so a drag
// anywhere on the bar moves the window.
const DialogBarHeight = 40

// dialogBar is the bar the connection form is titled with: windowBar with the
// formWindow draws one of the app's own windows (ADR-67): the theme put on the
// context, the column that is the window, the bar it is dragged by, and the
// Escape key that closes it exactly as the bar's ✕ does. The body is what the
// window holds, drawn between the bar and the bottom edge.
//
// Every window of the app is drawn through this one place, so a window cannot
// forget its bar, and cannot forget that a bar closes: 新建连接 had no Escape
// while each window wired its own.
func (st *State) formWindow(c *myui.Context, title string, close func(), body func()) {
	st.paint(c)
	t := c.Theme()
	myui.Column(c).Fill().Background(t.Background).Children(func() {
		st.windowBar(c, title, close)
		body()
	})
	c.OnShortcut(0, myui.KeyEscape, func() { st.Act.Do(close) })
}

// windowBar is the bar every one of the app's own windows is titled with.
func (st *State) windowBar(c *myui.Context, title string, close func()) {
	t := c.Theme()
	// The bar is the window's title bar: the window has none of its own,
	// so the bar is what drags it, and its ✕ is what closes it. A press
	// starts a drag on the element it lands on, not on that element's
	// parents, so the drag is on the row and on everything in it that is
	// not the ✕: the title and the space beside it both move the window.
	myui.Row(c).Height(DialogBarHeight).Shrink(0).FillWidth().Padding(0, 12).Gap(8).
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
			st.Act.Do(close)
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
