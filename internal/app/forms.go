// forms.go keeps the windows the app opens beside the session. Each is a
// window of its own, opened where it was left (StateKey) and kept while another
// one is open: a setting changed while a tunnel is watched is the reason they
// are not modal (ADR-67).
package app

import (
	"log"

	mygo "github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/ui"
)

// form is one of the windows the app opens beside the session.
type form int

const (
	// formConnect is the connection form: 新建连接 and 编辑连接.
	formConnect form = iota
	// formAbout is the card 帮助 ▸ 关于 sshterm raises: the version, the
	// commit, the folders.
	formAbout
	// formTunnels is the list of tunnels and the form that edits one: it
	// belongs to the window rather than to the tab in front (ADR-34).
	formTunnels
	// formSettings is the settings: the sections down the left and the cards
	// of the one picked on the right.
	formSettings
	// formSession is 会话设置: the program, its arguments, the folder and the
	// tags of the local shell (ADR-68).
	formSession
	// formImport is the report of an import of ~/.ssh/config: what came in, or
	// why nothing did (ADR-74).
	formImport
)

// formSpec is what the app knows about a form's window: what it is titled, the
// size it opens at and cannot go below, the key its place is kept under, what
// it draws, and what closing it means for the state.
type formSpec struct {
	// title is the window's title, what the desktop draws its bar with
	// (ADR-73): a function, because 新建连接 is 新建会话 or 编辑连接 depending
	// on the form it holds when it is opened.
	title      func(a *App) string
	width      int
	height     int
	minW, minH int
	stateKey   string
	content    func(*myui.Context, *ui.State)
	// closed puts the state back the way it was before the window opened: a
	// flag left standing would keep a window's content on screen after the
	// window is gone.
	closed func(a *App)
}

// specOf is the form's window, as the app opens it.
func (a *App) specOf(f form) formSpec {
	switch f {
	case formConnect:
		return formSpec{
			// The title says which of the two the form is (新建会话 or 编辑连接);
			title:    func(a *App) string { return a.State.DialogTitle() },
			width:    720,
			height:   540,
			minW:     520,
			minH:     360,
			stateKey: "form-connect",
			content:  ui.ConnectView,
			// Closing the form drops the copy it was editing: the form is a
			// draft until Save (ADR-62).
			closed: func(a *App) { a.Adding = false },
		}
	case formAbout:
		return formSpec{
			// The card is a column of eight short rows: a window much taller
			// than that is mostly the background showing.
			title:    func(a *App) string { return ui.T("About sshterm") },
			width:    460,
			height:   430,
			minW:     420,
			minH:     340,
			stateKey: "form-about",
			content:  ui.AboutView,
			closed:   func(a *App) { a.About = nil },
		}
	case formTunnels:
		return formSpec{
			title:    func(a *App) string { return ui.T("Tunnels") },
			width:    860,
			height:   620,
			minW:     700,
			minH:     440,
			stateKey: "form-tunnels",
			content:  ui.TunnelsView,
			// The window's ✕ is the same door as its one button: what the form
			// says is written first (ADR-84). A write that fails can only be
			// logged here, the window being gone already; the button is where
			// the reason keeps it open.
			closed: func(a *App) {
				if err := a.saveTunnelIfChanged(); err != nil {
					log.Printf("tunnels: %v", err)
				}
				a.dropTunnels()
			},
		}
	case formSettings:
		return formSpec{
			// The settings are the one window worth twice the room of the
			// others: four sections, and the cards beside them.
			title:    func(a *App) string { return ui.T("Settings") },
			width:    900,
			height:   680,
			minW:     780,
			minH:     560,
			stateKey: "form-settings",
			content:  ui.SettingsView,
			// Closing the window puts back what the page changed unless Cancel
			// or OK has already settled it: the ✕ is the desktop's (ADR-73),
			// and it has no way to ask first.
			closed: func(a *App) {
				a.State.RestoreSettings()
				a.SettingsOpen = false
			},
		}
	case formSession:
		return formSpec{
			// Four fields and a line of explanation: taller than that is
			// mostly the background showing.
			title:    func(a *App) string { return ui.T("Session settings") },
			width:    620,
			height:   440,
			minW:     520,
			minH:     380,
			stateKey: "form-session",
			content:  ui.SessionView,
			// Closing drops the copy the card was editing: Cancel changes
			// nothing, OK saves before it closes.
			closed: func(a *App) { a.SessionOpen = false },
		}
	case formImport:
		return formSpec{
			// A heading, the file it read and one row per host added: a
			// report of a handful of rows, which scrolls when the file
			// named many more (ADR-74).
			title:    func(a *App) string { return ui.T("Import SSH config") },
			width:    520,
			height:   480,
			minW:     440,
			minH:     340,
			stateKey: "form-import",
			content:  ui.ImportView,
			// The report is the last import, not a live view of the panel:
			// it goes with the window it was drawn in.
			closed: func(a *App) { a.Import = nil },
		}
	}
	panic("no window for this form")
}

// openForm opens the form's window, or brings the one it already has to the
// front: a second 关于 is not a second window.
func (a *App) openForm(f form) {
	if a.Win == nil {
		return
	}
	spec := a.specOf(f)
	title := spec.title(a)
	if w := a.forms[f]; w != nil {
		w.SetTitle(title)
		w.Focus()
		return
	}
	if a.forms == nil {
		a.forms = map[form]*mygo.Window{}
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     title,
		Width:     spec.width,
		Height:    spec.height,
		MinWidth:  spec.minW,
		MinHeight: spec.minH,
		// It stays above the session it belongs to and goes when that one
		// goes, but the session keeps taking clicks: that is what not being
		// modal buys.
		Parent: a.Win,
		// The title bar is the desktop's, as it is on the session window
		// (ADR-17, ADR-73): it draws the title, the buttons and the drag, and
		// the page starts under it — that is what brings 贴靠、双击最大化、
		// 系统的窗口菜单 and high DPI for free.
		//
		// Where the form was left is where it opens again, even off the
		// screen.
		StateKey: spec.stateKey,
		Content:  myui.View(func(c *myui.Context) { spec.content(c, a.State) }),
	})
	a.forms[f] = w
	// The desktop draws this bar in its own blue otherwise; the frame hands it
	// the theme's colors as it does for the session's (caption.go).
	tintCaption(w.NativeHandle(), chromeOf(a.WindowTheme()))
	// Closing the window, by its own ✕ or by ours, is the same thing.
	w.OnClosed(func() {
		if a.forms[f] != w {
			return
		}
		delete(a.forms, f)
		spec.closed(a)
		a.Invalidate()
	})
}

// closeFormWindow closes the form's window: the state is put back here, before
// the window is gone, so nothing is drawn from a window that no longer exists.
// With no window to close — a test, or a window that never opened — the state
// is still put right: a flag left standing keeps a card on screen that no
// window shows (ADR-67).
func (a *App) closeFormWindow(f form) {
	w := a.forms[f]
	delete(a.forms, f)
	a.specOf(f).closed(a)
	if w != nil {
		w.Close()
	}
}

// showTunnels raises the tunnel window, keeping what is typed in it when it is
// already up: the button that raises it is not a way to throw that away
// (ADR-53).
func (a *App) showTunnels() {
	a.TunnelsOpen = true
	a.openForm(formTunnels)
	a.Invalidate()
}

// hideTunnels puts the tunnel window away, and the form with it.
func (a *App) hideTunnels() {
	if a.hasForm(formTunnels) {
		a.closeFormWindow(formTunnels)
		return
	}
	a.dropTunnels()
	a.Invalidate()
}

// dropTunnels puts the state back the way it was before the window opened.
func (a *App) dropTunnels() {
	a.TunnelForm, a.TunnelsOpen, a.TunnelErr, a.TunnelFrom = ui.TunnelForm{}, false, "", nil
	a.TunnelDel = ""
}

// hasForm is whether the form's window is open.
func (a *App) hasForm(f form) bool { return a.forms[f] != nil }

// formNames are the names the control interface calls the forms by.
var formNames = map[form]string{
	formConnect:  "connection",
	formSettings: "settings",
	formTunnels:  "tunnels",
	formSession:  "session",
	formAbout:    "about",
	formImport:   "import",
}

// Windows names the app's own windows that are open, in a fixed order. More
// than one is the point of ADR-67 — a setting changed while a tunnel is
// watched — so this answers all of them, where DialogName answers the one a
// script that knew the old shape expects.
func (a *App) Windows() []string {
	var open []string
	for f := formConnect; f <= formImport; f++ {
		if a.hasForm(f) {
			open = append(open, formNames[f])
		}
	}
	return open
}

// invalidateForms asks for a frame in every window the app keeps open.
func (a *App) invalidateForms() {
	for _, w := range a.forms {
		w.Invalidate()
	}
}

// CloseSurface closes one of the app's own windows, as its ✕ and its Escape
// key do (ADR-67).
func (a *App) CloseSurface(s ui.Surface) {
	switch s {
	case ui.SurfaceAbout:
		a.closeFormWindow(formAbout)
	case ui.SurfaceSession:
		a.closeFormWindow(formSession)
	case ui.SurfaceTunnels:
		a.hideTunnels()
	case ui.SurfaceSettings:
		a.closeFormWindow(formSettings)
	case ui.SurfaceImport:
		a.closeFormWindow(formImport)
	}
}
