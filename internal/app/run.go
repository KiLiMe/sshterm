package app

import (
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/ui"
)

// Options is what the command line asks for.
type Options struct {
	// Host is connected to at start, when it is not empty.
	Host     string
	Port     int
	User     string
	Key      string
	Password string
	Insecure bool
	// Capture is where a screenshot of the window is written before it
	// quits, for checking the layout without a desktop.
	Capture string
	// MCP is where the control interface is served, and MCPStdio is
	// whether it is served on the standard input and output instead.
	MCP      string
	MCPStdio bool
}

// Run opens the window and runs it until it closes.
func Run(o Options) {
	a := newApp(o)
	mygo.App.WhenReady(func() { a.up(o) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// newApp reads the files and assembles the window's state; the window itself
// comes later, in up.
func newApp(o Options) *App {
	saved, err := loadHosts()
	if err != nil {
		log.Printf("hosts: %v", err)
	}
	// The local terminals are written into the hosts the first time, so
	// that they are rows like any other: the form renames them, the menus
	// move and delete them, and no group of the window's own is left over.
	hosts, seeded := seedShellHosts(saved.Hosts)
	if seeded {
		saved.Hosts = hosts
		if err := saveHosts(saved); err != nil {
			log.Printf("hosts: %v", err)
		}
	}
	set := loadSettings()
	i18n.Set(set.Lang)
	set.Startup = set.StartupMode()
	st := &ui.State{
		Hosts:     hosts,
		Settings:  set,
		Remember:  set.SavePasswords,
		Version:   Version,
		Tabs:      session.New(),
		PanelOpen: true,
		PanelDock: "left",
		Collapsed: map[string]bool{},
		SortBy:    "name",
		MenuOpen:  -1,
		MenuHi:    -1,
	}
	a := &App{State: st, Insecure: o.Insecure}
	a.loadSnippets()
	a.loadTriggers()
	a.loadHistory()
	st.Act = a
	st.LangLabel = st.LabelOf(st.Settings.Lang)
	// A vault that sealed something is asked for once the window is up: it
	// is what opens the saved passwords, and the run starts without them.
	st.VaultPrompt = set.Vault && a.VaultCountSealed() > 0
	// The chrome the last window showed: the panel's side and view, whether
	// it was up, and the rail buttons that were turned off.
	if u := set.UI; u != nil {
		if u.Dock != "" {
			st.PanelDock = ui.DockName(u.Dock)
		}
		for name, side := range u.RailSides {
			st.RailSide[ui.ParseView(name)] = side
		}
		if len(u.Panels) > 0 {
			st.Panels = map[string]int{}
			for edge, name := range u.Panels {
				if ui.EdgeName(edge) {
					st.Panels[edge] = ui.ParseView(name)
				}
			}
			st.SyncPanels()
		} else if u.PanelView != "" {
			st.PanelView = ui.ParseView(u.PanelView)
		}
		if u.PanelOpen != nil {
			st.PanelOpen = *u.PanelOpen
		}
		if u.Labels != nil {
			st.RailLabels = *u.Labels
		}
		for _, name := range u.Rail {
			if slot := ui.RailSlotFromName(name); slot >= 0 {
				st.RailOff[slot] = true
			}
		}
	}
	return a
}

// up opens the window and starts what the flags asked for.
func (a *App) up(o Options) {
	a.Win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "sshterm",
		Width:     1000,
		Height:    620,
		MinWidth:  520,
		MinHeight: 320,
		StateKey:  "main",
		// The page draws the title bar, so the tabs and the panel reach
		// the top of the window.
		TitleBarStyle:  mygo.TitleBarHidden,
		TitleBarHeight: 40,
		Content:        myui.View(func(c *myui.Context) { ui.View(c, a.State) }),
	})
	a.Win.OnClosed(a.onClosed)
	if o.MCP != "" {
		a.serveMCP(o.MCP)
	}
	if o.MCPStdio {
		go a.serveStdio()
	}
	if o.Capture != "" {
		go a.captureTo(o.Capture)
	}
	if o.Host != "" {
		a.Connect(host{Host: o.Host, Port: o.Port, User: o.User, Key: o.Key}, o.Password)
	} else {
		a.startup()
	}
	// A files view restored from the settings lists the session's own
	// directory, the way opening it from the rail does; without a session
	// there is nothing to list yet.
	if a.PanelView == ui.ViewFiles && a.Files.Path == "" && a.Tabs.Active() != nil {
		a.OpenPath("")
	}
}

// captureTo writes one screenshot and closes the window. The first frames
// lay the window out; a screenshot before that shows the empty background.
func (a *App) captureTo(path string) {
	time.Sleep(1500 * time.Millisecond)
	png, err := a.Win.CapturePage()
	if err != nil {
		log.Printf("capture: %v", err)
	} else if err := os.WriteFile(path, png, 0o644); err != nil {
		log.Printf("capture: %v", err)
	}
	a.Win.Close()
}
