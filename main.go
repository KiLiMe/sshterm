// Command sshterm is an SSH client in native UI: the remote shells of the
// hosts it knows in tabs, emulated by the terminal plugin, which is
// Ghostty's libghostty-vt.
//
//	go run .                    # the hosts saved in the config, or a local shell
//	go run . -host example.com  # connect there at start
package main

import (
	"flag"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	var cfg config
	flag.StringVar(&cfg.Host, "host", "", "SSH host to connect to at start")
	flag.IntVar(&cfg.Port, "port", 0, "SSH port; default 22, or the one in ~/.ssh/config")
	flag.StringVar(&cfg.User, "user", "", "SSH user; default from ~/.ssh/config, then the current user")
	flag.StringVar(&cfg.Key, "key", "", "private key file; default from ~/.ssh/config, then ~/.ssh/id_ed25519, id_rsa")
	flag.StringVar(&cfg.Password, "password", "", "password, used when no key works")
	flag.BoolVar(&cfg.InsecureHostKey, "insecure-hostkey", false, "accept any host key")
	flag.Parse()

	saved, err := loadHosts()
	if err != nil {
		log.Printf("hosts: %v", err)
	}
	set := loadSettings()
	lang = set.Lang
	a := &app{
		hosts:    saved.Hosts,
		insecure: cfg.InsecureHostKey,
		settings: set,
		remember: set.SavePasswords,
	}
	a.langLabel = a.labelOf(a.settings.Lang)

	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "sshterm",
			Width:     1000,
			Height:    620,
			MinWidth:  520,
			MinHeight: 320,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.applyMenu()
		a.win.OnClosed(a.closeAll)
		if cfg.Host != "" {
			a.connect(host{Host: cfg.Host, Port: cfg.Port, User: cfg.User, Key: cfg.Key}, cfg.Password)
		} else {
			// The local shell first, which also shows the terminal works
			// before any connection does.
			a.openLocal()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// form is what the dialog edits, as text since the inputs are.
type form struct {
	name, host, port, user, key, password string
}

// ask is a question a connection stopped at: the host key is unknown, or
// the server wants a password the app does not have.
type ask struct {
	host     host
	addr     string // where host resolved to, for the dialog to name
	password string // what was tried, retried after the answer
	key      *unknownHostKey
	value    string // the password prompt's field
	err      string
}

// app is the window: the hosts, the tabs open, and the dialog.
type app struct {
	win      *mygo.Window
	hosts    []host
	insecure bool

	sessions []*session
	current  int

	// sel is the sidebar's choice; handled is the one acted on, so a
	// choice connects once, and again after its tab closes.
	sel     string
	handled string

	adding bool
	// fromManage remembers that the form was opened from the host list, so
	// Cancel returns there instead of to the terminal.
	fromManage bool
	form       form
	formErr    string
	// formErrOn names the field formErr belongs to, as Form shows it there.
	formErrOn string
	// edit is the index of the host the form edits, or -1 for a new one.
	edit int

	managing bool
	ask      *ask

	// settings is what the app remembers about itself: the language, and
	// whether to keep passwords.
	settings     settings
	settingsOpen bool

	// dark is the window's theme, so terminals answer programs' color
	// questions with the colors the window draws.
	dark bool
	// langLabel is the language picker's choice, named as it shows it.
	langLabel string
	// remember is the password prompt's checkbox, which writes the setting.
	remember bool

	// winTitle is the window title last set, so it changes only when the
	// remote title does.
	winTitle string
	// lastSize is the terminal size the status bar last showed, so a new
	// one can ask for a frame.
	lastSize [2]int
}

// do runs fn on the UI thread and redraws, which a click handler needs:
// it runs after the frame it was built in, so the change it makes is not
// on screen until something asks for a frame.
func (a *app) do(fn func()) {
	if a.win == nil {
		fn()
		return
	}
	a.win.Update(fn)
}

// syncTitle puts the active session's remote title in the title bar.
func (a *app) syncTitle(s *session) {
	title := "sshterm"
	if s != nil {
		if t := s.remoteTitle(); t != "" {
			title = t + " — sshterm"
		}
	}
	if a.win == nil {
		// The first frame is built inside NewWindow, before it returns.
		return
	}
	if title == a.winTitle {
		return
	}
	a.winTitle = title
	a.win.SetTitle(title)
}

func (a *app) invalidate() {
	if a.win != nil {
		a.win.Invalidate()
	}
}
