// Package ui draws the window: the sidebar, the docks, the tabs and the pages
// laid over them, and keeps what the drawing needs to know.
//
// It never imports internal/app — the app imports it — so everything it wants
// done to the machine it asks for through Actions (actions.go), which is the
// one contract between the two halves.
//
// Go links a package whole: nothing here is loaded when it is first needed, so
// the file is a boundary for reading, not for loading. That is why the window
// is filed by what a frame is made of: view.go assembles it, dockview.go and
// workarea.go place its parts, panel.go frames a docked view and each content
// fills one, settings*.go is the settings page, dialogs*.go the pages over the
// window, themes*.go the colors.
package ui

import (
	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// host is the saved host the panel lists.
type host = store.Host

// The kinds of session the new-session dialog offers. Only SSH is built;
// the others are the frame the rest will grow in.
const (
	TabShell = iota
	TabSSH
	TabTelnet
	TabTCP
	TabSerial
)

// T is the text of the interface in the chosen language.
func T(s string) string { return i18n.T(s) }

// State is what the window draws, and what a click acts on.
type State struct {
	// Act is the window: what the buttons call.
	Act Actions

	// Tabs is the panes of the window, the tabs in them, and which one has
	// the keyboard.
	Tabs *session.Set
	// Hosts are the saved hosts the panel lists.
	Hosts []store.Host

	// DockLeft and DockRight are the panes of each side of the window, top
	// first, and DockBottom the panes under the page, left first: a dock
	// shows all of them at once, and each pane shows the tabs of the views
	// it holds (ADR-28, ADR-35). DockLWidth and DockRWidth are how wide a
	// side is when it shows anything, and DockBHeight how tall the bottom
	// dock is; the pointer drags all three. PanelOpen, PanelView and
	// PanelDock are the summary of the panes — whether anything is up, what
	// the pane in front lists, and its side — for the parts of the interface
	// that talk about one panel.
	DockLeft, DockRight, DockBottom []pane
	DockLWidth, DockRWidth          float32
	DockBHeight                     float32
	// panesPutAway are the panes of a dock the title bar put away, by dock,
	// so that bringing it back is putting them where they were (ADR-35).
	// They live for this run of the program; the settings hold what shows.
	panesPutAway map[string][]pane
	// DockWeights is how much room a view asks for against the others of its
	// dock, by view name: a drag writes fractions of the dock's height here,
	// the window lays out from them, and the settings keep them (ADR-19).
	DockWeights map[string]float32

	// PanelOpen shows the panel; PanelView is what it lists, and Query
	// filters it. Collapsed remembers the groups it shows folded, and
	// SortBy orders the hosts, by name or by address.
	PanelOpen bool
	PanelView int
	// PanelDock is the side the panel sits on: "left" or "right".
	PanelDock string
	// PaletteOpen is the command palette over the window: PaletteQuery is
	// what was typed to narrow it, PaletteAt the command Enter runs.
	PaletteOpen  bool
	PaletteQuery string
	PaletteAt    int
	// FindOpen is the terminal's search bar over the terminal of the pane in
	// front; FindQuery is what it looks for and FindText what the terminal
	// was last told, so the search runs when the two part.
	FindOpen  bool
	FindQuery string
	FindText  string
	// PaletteFresh is set when the palette opens, so the build puts the
	// caret in the field: the keys typed next are the search.
	PaletteFresh bool
	// EndingsOpen shows the list of the ways the session in front ended,
	// and Endings is that list as it stood when it opened: the card is not
	// a live window onto a session that may end again while it is up.
	EndingsOpen bool
	Endings     []session.Ending
	Query       string
	Collapsed   map[string]bool
	SortBy      string
	// hostsKey is what hostsCache answers: the query, the order, how many
	// hosts there are and the bump InvalidateHosts gives them.
	hostsKey   string
	hostsCache []host
	hostsSeq   int
	// Files is what the panel's file view lists, of the session in front.
	Files Files
	// RenameOpen is the box over the tab with RenameKey: what the user
	// calls it, which outranks the program's own title.
	RenameOpen bool
	RenameKey  string
	RenameText string

	// EditorOpen is the file editor card over the panes: the text of the
	// file at EditorPath, as it was read (EditorSaved) and as it is now.
	EditorOpen     bool
	EditorPath     string
	EditorText     string
	EditorSaved    string
	EditorErr      string
	EditorJumpLine int // pending one-based line to reveal
	// Transfers are the copies in flight and the last ones that ended,
	// oldest first.
	Transfers []*Transfer

	// Tunnels are the tunnels of the saved hosts, and TunnelsRunning whether
	// any of them listens now, which is what the title bar's button says.
	Tunnels        []Tunnel
	TunnelsRunning bool
	// TunnelsOpen shows the window that keeps the tunnels: the list on the
	// left and the form of the one being made or changed on the right. The
	// title bar's button raises it, and so does Ctrl+T. TunnelForm is what
	// the form edits, as text: a port is a number only once the tunnel is
	// made. TunnelErr says what is missing, from the app, which is the only
	// side that can try a port on.
	TunnelsOpen bool
	TunnelForm  TunnelForm
	TunnelErr   string
	// TunnelFrom names the tunnel the form edits, when it edits one and not
	// a new one: the host that keeps it and the address it listened on.
	TunnelFrom *TunnelOrig
	// TunnelDel names the tunnel whose forgetting was asked for once: the
	// second press on "-" does it. It is the window's own, since asking
	// twice is a thing the interface does, not the app.
	TunnelDel string

	// SearchOpen is the card that looks inside the files under a folder:
	// the text, the folder, the two choices and the types, and the lines
	// it found. SearchAt is the row the keys are on, -1 for none.
	SearchOpen    bool
	SearchText    string
	SearchPath    string
	SearchTypes   string
	SearchCase    bool
	SearchHidden  bool
	SearchAt      int
	SearchRunning bool
	SearchNote    string
	SearchHits    []store.SearchHit

	// FocusMode is whether the window draws only the page: no menus, no
	// docks, no status bar. The tab strips stay, since switching session is
	// still the page's own business. F11 or the button on the strip the mode
	// leaves behind turns it off.
	FocusMode bool

	// MenuOpen is the menu of the band that shows, -1 for none, and MenuHi
	// the item of it the pointer or the keys highlighted. MenuButtons are
	// the labels of the band, which the open menu attaches its panel to.
	MenuOpen int
	MenuHi   int
	// MenuSub is the item whose submenu shows, and MenuSubHover whether the
	// pointer was in that submenu as it was drawn, which keeps it open
	// while the pointer crosses onto it.
	MenuSub      int
	MenuSubHover bool

	// MenuPointerIn is whether the pointer was in the open menu as it was
	// drawn last frame. While it is, the row under it is the only one that
	// stands out: the row the keys left behind does not stay lit beside it.
	MenuPointerIn  bool
	MenuButtons    []myui.Element
	MenuTakeFocus  bool
	MenuJustOpened bool

	// SearchFocused is whether the panel's filter is the one typing, so the
	// terminal leaves the keys with it; SearchField is the field of this
	// pass it is asked of. TermFocus is the terminal of the focused pane in
	// this pass, and HasTermFocus says there is one: the keys go back to it
	// when nothing else is typing.
	SearchFocused bool
	// SearchField is a handle, not an element: an element belongs to the
	// pass that built it, and this one is asked about the next pass.
	SearchField    myui.Handle
	HasSearchField bool
	TermFocus      myui.Element
	HasTermFocus   bool

	// Adding says the connection form is up and Edit is the host it edits, or
	// -1.
	Adding bool
	// NewTab is the kind of session the dialog is adding (TabShell, TabSSH,
	// …) and NewSection the page of it the tree picked.
	NewTab     int
	NewSection string
	Form       Form
	FormErr    string
	// FormErrOn names the field FormErr belongs to, as the form shows it.
	FormErrOn string
	Edit      int

	// About is the card about the window, nil while it is shut, and Version is
	// what the settings page names there: the app fills both in, since the
	// interface cannot read the program it is drawn in.
	About   *About
	Version string
	Ask     *Ask
	// Import is what the window of the last import of ~/.ssh/config says, nil
	// while that window is shut: the app fills it in when the import runs
	// (ADR-74).
	Import *ImportReport

	// SessionOpen shows 会话设置: SessionForm is the copy being edited,
	// SessionTagDraft the tag being typed.
	SessionOpen     bool
	SessionForm     store.Session
	SessionTagDraft string

	// Settings is what the app remembers about itself: the language, and
	// whether to keep passwords. SettingsOpen shows its page, SettingsSection
	// is the section of it in front, and SettingsBefore is the copy Cancel
	// puts back — the page writes into Settings as it is used.
	Settings        store.Settings
	SettingsOpen    bool
	SettingsSection int
	SettingsBefore  store.Settings
	// ResetAsk is the advanced section's reset card asking a second time:
	// the same button one more time deletes the file.
	ResetAsk bool
	// ProbeNote is what the advanced section says after it asked the machine
	// for its shells: how many it has and how many were new.
	ProbeNote string
	// SettingsDir is the folder settings.json lives in and ProgramDir the
	// folder the executable is in, for the advanced section of the page:
	// the interface cannot read either of them itself.
	SettingsDir string
	ProgramDir  string

	// Dark is the window's theme, so terminals answer programs' color
	// questions with the colors the window draws. LangLabel is the language
	// picker's choice, named as it shows it, and Remember is the password
	// prompt's checkbox.
	Dark      bool
	LangLabel string
	// WindowW and WindowH are the window's size, measured by view();
	// the dialogs size themselves to fit it.
	WindowW, WindowH float32
	Remember         bool
	// Reconnect is the settings checkbox's value, since the setting itself
	// is a pointer whose nil means yes.
	Reconnect bool
	// Snippets are the lines kept to be typed into a terminal.
	Snippets []store.Snippet

	// Triggers are the output patterns the window answers: a line that holds
	// one gets what the trigger sends typed back.
	Triggers []store.Trigger

	// Vault is whether the saved passwords are sealed with a master
	// password, and VaultPassword is the one the settings dialog holds: the
	// password itself is never written anywhere.
	Vault         bool
	VaultPassword string
	// VaultPrompt is whether the window is asking for the master password
	// at start, VaultUnlock what was typed into that card, and
	// VaultUnlockErr what the vault answered.
	VaultPrompt    bool
	VaultUnlock    string
	VaultUnlockErr string

	// History are the lines typed into the session in front, newest first,
	// as the history view lists them, and HistoryQuery is the text that
	// narrows them.
	History      []HistoryLine
	HistoryQuery string

	// Selected is the panel entry last clicked. A click only chooses the
	// row: it neither opens nor shows a tab, so the panel can be looked at
	// without the session in front changing; a double click opens a tab.
	// The pressed shade goes when the pointer leaves the row.
	Selected string

	// tabScrolls is where each pane's tab strip is scrolled, and the tab
	// it last brought into view.
	tabScrolls map[*session.Pane]*tabScroll
}

// tabScroll is a tab strip's place: the scroll itself, and the tab in
// front as the strip last showed it.
type tabScroll struct {
	scroll  myui.ScrollState
	current int
}

// Active is the session of the tab in front of the focused pane.
func (st *State) Active() *session.Session { return st.Tabs.Active() }

// PaneAt is pane i, or nil.
func (st *State) PaneAt(i int) *session.Pane { return st.Tabs.At(i) }

// All is every session open, pane by pane, tab by tab.
func (st *State) All() []*session.Session { return st.Tabs.All() }

// Has reports whether any session opened from this panel entry is open.
func (st *State) Has(id string) bool { return st.Tabs.Has(id) }

// Count is how many sessions opened from this panel entry are open.
func (st *State) Count(id string) int { return st.Tabs.Count(id) }

// Find is where the session with this key sits: its pane and its tab.
func (st *State) Find(key string) (pi, ti int) { return st.Tabs.Find(key) }

// activeID is the panel entry of the session in front, empty when none.
func (st *State) activeID() string {
	if s := st.Active(); s != nil {
		return s.ID()
	}
	return ""
}

// instanceNo is which tab of its entry this session is, from 1.
func (st *State) instanceNo(s *session.Session) int {
	n := 0
	for _, o := range st.All() {
		if o.ID() == s.ID() {
			n++
			if o == s {
				return n
			}
		}
	}
	return 1
}

// tabScrollOf is pane p's tab strip place, made on its first frame.
func (st *State) tabScrollOf(p *session.Pane) *tabScroll {
	if st.tabScrolls == nil {
		st.tabScrolls = make(map[*session.Pane]*tabScroll)
	}
	ts := st.tabScrolls[p]
	if ts == nil {
		ts = &tabScroll{}
		st.tabScrolls[p] = ts
	}
	return ts
}

// DialogName is the dialog the window shows, if any.
func (st *State) DialogName() string {
	switch {
	case st.Ask != nil:
		return "ask"
	case st.Adding:
		return "connection"
	case st.SettingsOpen:
		return "settings"
	case st.About != nil:
		return "about"
	case st.TunnelsOpen:
		return "tunnels"
	}
	return ""
}

// takeKeys reports whether the terminal may take the keyboard back: a card
// drawn over the window, a menu, the command palette, or the panel's filter has
// it when one of them shows. A window of its own does not take it: the
// terminal behind it is still the user's to type into (ADR-67).
func (st *State) takeKeys() bool {
	return !st.overlayDialog() && st.MenuOpen < 0 && !st.PaletteOpen && !st.SearchFocused
}

// overlayDialog is whether a card is drawn over the window itself, rather than
// in a window of its own.
func (st *State) overlayDialog() bool {
	return st.Ask != nil
}

// View builds a frame of the window.
func View(c *myui.Context, st *State) { st.view(c) }
