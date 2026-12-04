package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// setMygoPaths points the files mygo keeps for itself — the locale it chose and
// the window's place — at the portable data directory: the data directory
// itself, and a logs folder inside it. An empty dir is a copy that is not
// portable, and leaves mygo at its own choice.
func setMygoPaths(dir string, set func(mygo.PathName, string)) {
	if dir == "" {
		return
	}
	set(mygo.PathUserData, dir)
	set(mygo.PathLogs, filepath.Join(dir, "logs"))
}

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
	// mygo keeps two files of its own — the language it chose and the place
	// the window was — and by default they go where the system says, not
	// beside the program: a portable copy (ADR-33) would leave them on the
	// machine it was plugged into. Put them beside the rest of the data before
	// anything reads or makes them, which is before the lock below: that one
	// keeps its file there too.
	if store.Portable() {
		if dir, err := store.DataDir(); err == nil {
			setMygoPaths(dir, mygo.App.SetPath)
		} else {
			log.Printf("portable: %v", err)
		}
	}

	// The terminals are made in whatever console mygo finds, and it looks once,
	// on the first one: point it at the copy shipped beside the program before
	// there is any.
	useBundledConPTY()

	// Two windows would read the hosts, the settings and the vault at start
	// and then write each of them over the other's copy, and two processes
	// appending to known_hosts can tear a line. So a second launch hands its
	// place to the window that runs and leaves; the first one raises itself.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp(o)
	// The menus the desktop draws take the appearance mygo holds, and it
	// holds the system's until it is told: tell it the theme's before the
	// window opens, so the first right click is already in the page's colors.
	a.syncMenus(a.WindowTheme())
	mygo.App.OnSecondInstance(func([]string, string) { a.raise() })
	mygo.App.WhenReady(func() {
		// Before the first layout: a glyph drawn after it is already the wrong
		// color, and the fix only reaches the glyphs drawn later.
		if !fixTextColor() {
			log.Print("text: no fontconfig to fix, glyphs keep the color cairo gives them")
		}
		a.up(o)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// newApp reads the files and assembles the window's state; the window itself
// comes later, in up.
func newApp(o Options) *App {
	saved, err := store.LoadHosts()
	if err != nil {
		log.Printf("hosts: %v", err)
	}
	// The local terminals are written into the hosts the first time, so
	// that they are rows like any other: the form renames them, the menus
	// move and delete them, and no group of the window's own is left over.
	// A file written before the address box read ssh addresses keeps the whole
	// of it in Host; heal it here, so the panel row, the tab and the workspace
	// all name the same address.
	for i := range saved.Hosts {
		saved.Hosts[i] = healed(saved.Hosts[i])
	}
	hosts, seeded := seedShellHosts(saved.Hosts)
	if seeded {
		saved.Hosts = hosts
		if err := saveHosts(saved); err != nil {
			log.Printf("hosts: %v", err)
		}
	}
	set := store.LoadSettings(i18n.SystemLang())
	i18n.Set(set.Lang)
	speakMygo()
	set.Startup = set.StartupMode()
	// The advanced section of the settings shows both folders, and the
	// interface cannot read either of them itself.
	settingsDir, _ := store.DataDir()
	programDir := ""
	if exe, err := os.Executable(); err == nil {
		programDir = filepath.Dir(exe)
	}
	st := &ui.State{
		Hosts:       hosts,
		Settings:    set,
		SettingsDir: settingsDir,
		ProgramDir:  programDir,
		Remember:    set.SavePasswords,
		Version:     Version,
		Tabs:        session.New(),
		PanelOpen:   true,
		PanelDock:   "left",
		Collapsed:   map[string]bool{},
		SortBy:      "name",
		MenuOpen:    -1,
		MenuHi:      -1,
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
	// The chrome the last window showed: the views stacked in each dock and
	// how wide they were.
	if u := set.UI; u != nil {
		st.RestoreDocks(u.DockLeft, u.DockRight, u.DockBottom)
		st.DockLWidth = u.DockLeftWidth
		st.DockRWidth = u.DockRightWidth
		st.DockBHeight = u.DockBottomHeight
		st.DockWeights = u.DockWeights
		if u.PanelView != "" {
			st.PanelView = ui.ParseView(u.PanelView)
		}
		if u.PanelOpen != nil {
			st.PanelOpen = *u.PanelOpen
		}
		st.SyncPanels()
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
		// The window keeps the system's title bar: it carries the name of the
		// session in front (SyncTitle) and the desktop's own buttons, so the
		// page draws nothing but the row of menus below it.
		TitleBarStyle: mygo.TitleBarDefault,
		Content: myui.View(func(c *myui.Context) {
			// The network view lists what listens, which only the app can
			// see: it is asked once a frame, before the drawing. The title
			// bar and the menus are painted here too, since the theme is
			// known here.
			a.syncTunnels()
			a.syncChrome()
			ui.View(c, a.State)
		}),
	})
	a.Win.OnClosed(a.onClosed)
	// The first frame is built inside NewWindow, before it returns, so the
	// title bar's colors are handed over once more now that the window is
	// there to take them.
	a.syncChrome()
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
		a.Connect(hostFromFlags(o), o.Password)
	} else {
		a.startup()
	}
	// A files view restored from the settings lists the session's own
	// directory, the way opening it from the panel's + does; without a
	// session there is nothing to list yet.
	if a.PanelView == ui.ViewFiles && a.Files.Path == "" && a.Tabs.Active() != nil {
		a.OpenPath("")
	}
	// The tunnels whose hosts ask for them open by themselves: they are the
	// one thing here that does not wait for a tab.
	a.openAutoTunnels()
}

// hostFromFlags is the session the flags name. -host takes the forms the
// host box of the dialog takes, so -host user@example.com:27839 reaches the
// machine that line would anywhere else. A flag has no field to complain
// on, so an address it cannot read is logged and taken as the host it says
// it is.
func hostFromFlags(o Options) host {
	h := host{Key: o.Key}
	addr, err := parseAddress(o.Host)
	if err != nil {
		log.Printf("-host: %v", err)
		h.Host = strings.TrimSpace(o.Host)
		return h
	}
	if merged, err := mergeAddress(addr, o.User, o.Port); err != nil {
		log.Printf("-host: %v", err)
	} else {
		addr = merged
	}
	h.Host, h.User, h.Port = addr.Host, addr.User, addr.Port
	return h
}

// raise brings the window to the front, which is what a second launch asks
// for: the window the user already has, not another one.
func (a *App) raise() {
	if a.Win == nil {
		return // the launch came before the window was made
	}
	a.Win.Restore()
	a.Win.Focus()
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
