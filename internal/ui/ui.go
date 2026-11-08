// Package ui draws the window: the band with its menus, the rails, the
// panes of terminals, the panel of saved connections, and the dialogs.
//
// It draws a State and does nothing else: a click calls an Actions method,
// which changes the state and asks for a frame. The state lives here, so
// the package that owns the window can be kept free of layout.
package ui

import (
	"sort"
	"strings"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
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

// Actions is what a click does: the window, as the interface sees it.
type Actions interface {
	OpenForm()
	OpenLocal()
	// OpenNew opens another tab of the panel entry, even when one is open.
	OpenNew(id string)
	// OpenLocalNew opens another tab of the local shell, even when one is
	// open; OpenShellNew does the same for a named shell.
	OpenLocalNew()
	OpenShellNew(shell string)
	// OpenShell opens a local shell by name: "cmd" or "powershell".
	OpenShell(shell string, admin bool)
	// NewHostInGroup starts a host in the connection dialog, already in
	// this group.
	NewHostInGroup(group string)
	// NewHostOfKind starts a host of one protocol tab, as the group of local
	// shells does for the shells it holds.
	NewHostOfKind(tab int)
	// MoveHost puts a saved host in another group, empty for none.
	MoveHost(id, group string) bool
	// Ungroup moves every host of this group, and of the levels below it,
	// up one level, so the group is gone and its hosts are not.
	Ungroup(key string)

	// PickPath asks for a file ("command") or a directory ("dir") and puts
	// it in that field of the form, since only the app can open a dialog.
	PickPath(field string)
	Connect(h store.Host, password string)
	// ConnectNew dials h in another tab, even when one is open.
	ConnectNew(h store.Host, password string)
	EditHost(i int)
	DeleteHost(i int)
	CloseTab(pi, ti int)
	CloseCurrent()
	CloseAll()
	CloseOthers(pi, keep int)
	CloseRight(pi, from int)
	Split(sideBySide bool)
	Unsplit()
	Reconnect()
	ClearScreen()
	Submit()
	CloseForm()
	KeepSecret(id, secret string)
	// KeepPassword seals the password with whichever scheme the settings
	// say and keeps it for the host: the prompted one, the vault or this
	// account.
	KeepPassword(id, password string)
	// UnlockVault takes the master password for this run, and LockVault
	// forgets it; VaultLocked is whether it is still needed.
	UnlockVault(password string) error
	LockVault()
	VaultLocked() bool

	// OpenSettings, OpenManage and OpenAbout open their dialog in the
	// window of the dialogs, which the cards cannot do themselves.
	OpenSettings()
	OpenManage()
	OpenAbout()
	SetLang(l string)
	SaveSettings()
	Show(id string) bool
	// OpenPath lists a directory in the panel's file view: the session's
	// own filesystem, or its SFTP server. An empty path asks for its home.
	OpenPath(path string)
	// Download takes a file of the session in front to this machine, asking
	// where; Upload sends the files it asks for to the directory it lists.
	Download(path string)
	Upload()
	// UploadFiles sends the files a drag dropped on the panel to the
	// directory it lists, without asking.
	UploadFiles(paths []string)
	// CancelTransfer stops the copy with that id, if it is still going:
	// the panel's ✕ beside the transfer does it, too.
	CancelTransfer(id int)
	// RunSnippet types a snippet into the terminal in front, and DeleteSnippet
	// forgets it.
	RunSnippet(i int)
	DeleteSnippet(i int)
	// OpenSearch shows the card that looks inside the files under a
	// folder, RunSearch asks it for the lines its boxes name, and
	// CloseSearch puts it away.
	OpenSearch()
	CloseSearch()
	RunSearch()
	// SearchFiles walks the directory the file view lists, for the rows
	// that match, empty asks for the directory again.
	SearchFiles(q string)
	// DeleteTrigger forgets the trigger at i.
	DeleteTrigger(i int)
	// TabColor paints the tab of a host with a name of tabColors, empty for
	// the colour of the theme.
	TabColor(id, color string)
	// Palette is the name of the window's colours (a palette key), empty for
	// mygo's own; it is remembered in the settings.
	Palette(name string)
	// OpenSessionSettings opens 会话 → 首选项 → 会话设置, on a copy of
	// the session the settings hold.
	OpenSessionSettings()
	// ImportSSH adds the hosts ~/.ssh/config names and hosts.json does not
	// have yet, straight into the panel.
	ImportSSH()
	// OpenEditor reads the file at path into the editor card: the one on
	// this machine, or on the server the file view is of.
	OpenEditor(path string)
	// SaveEditor writes what the editor holds back to its path.
	SaveEditor()
	// CloseEditor puts the card away without writing.
	CloseEditor()
	// TogglePin pins the tab at that place of that pane to the front, or
	// lets it go.
	TogglePin(pi, ti int)
	// OpenRename asks what the tab with this key should be called.
	OpenRename(key string)
	// SaveRename keeps the name in the box, and nothing for an empty one.
	SaveRename()
	// CloseRename puts the box away, keeping the old name.
	CloseRename()
	// MoveTab puts the tab at from where to is, in the same pane, and
	// leaves the tab in front in front: dragging a tab is not opening it.
	MoveTab(pi, from, to int)
	// SaveSession keeps the local shell the window opens: its program,
	// arguments, folder and tags; empty fields for the system's own.
	SaveSession(s store.Session)
	// TerminalPalette is the palette of the terminal's colours, apart from
	// the window's: empty follows the window.
	TerminalPalette(name string)
	// RememberUI keeps the panel's side and view, whether it is up, and the
	// rail buttons that are off, so the next start opens the same way.
	RememberUI()
	// RefreshHistory fills the history view for the session in front, with
	// the query the panel is showing; SendHistory types a line into that
	// session and ClearHistory forgets the lines it has.
	RefreshHistory()
	SendHistory(line string)
	ClearHistory()
	HostIndex(id string) int
	Invalidate()
	SyncTitle(s *session.Session)
	TrackSize(s *session.Session)
	Do(fn func())
	Quit()
}

// Form is what the connection dialog edits, as text since the inputs are.
type Form struct {
	Name, Host, Port, User, Key, Password string
	// Group is the panel group the host shows in, empty for ungrouped.
	Group string
	// Color is the tab's colour, Terminal/System/Charset are what the
	// session asks for, Description is a note, SFTP a toggle.
	Color, Terminal, System, Charset, Description string
	SFTP                                          bool
	// Kex, Mac, Cipher and HostKey are the algorithms an SSH session may
	// use, comma separated as typed; empty for what the library prefers.
	Kex, Mac, Cipher, HostKey string
	// Serial is the device a serial session opens and Baud its speed, as
	// they were typed; DataBits, Parity and StopBits are the framing of the
	// line, which a terminal changes for equipment older than 8N1.
	Serial, Baud               string
	DataBits, Parity, StopBits string
	// Forwards are the tunnels the host opens while it is connected.
	Forwards []store.Forward
	// Command, Args and Dir are what a local shell session runs and where
	// it starts; Tags are the words the filter matches besides the name,
	// and TagDraft is the one being typed.
	Command, Args, Dir string
	Tags               []string
	TagDraft           string
}

// tabColors is the palette a tab's colour comes from, in the order the
// dialog offers it. The empty name means the theme's own colour.
var tabColors = []string{"", "blue", "green", "orange", "red", "purple", "gray"}

// colorOf is the colour the palette names, or no colour at all.
func colorOf(name string) myui.Color {
	switch name {
	case "blue":
		return myui.RGBA(0x35, 0x7a, 0xd6, 1)
	case "green":
		return myui.RGBA(0x2f, 0x9e, 0x54, 1)
	case "orange":
		return myui.RGBA(0xd8, 0x86, 0x1f, 1)
	case "red":
		return myui.RGBA(0xc4, 0x3b, 0x3b, 1)
	case "purple":
		return myui.RGBA(0x8b, 0x5c, 0xd6, 1)
	case "gray":
		return myui.RGBA(0x77, 0x7d, 0x86, 1)
	}
	return myui.Color{}
}

// HostKey is a host key a connection stopped at, before known_hosts has
// it: what the dialog shows, and what it records when trusted.
type HostKey interface {
	// Type is the algorithm, as ssh names it.
	Type() string
	// Fingerprint is the key, as ssh shows it.
	Fingerprint() string
	// Trust records the key, so the next connection knows it.
	Trust() error
}

// Ask is a question a connection stopped at: the host key is unknown, or
// the server wants a password the app does not have.
type Ask struct {
	Host     store.Host
	Addr     string  // where the host resolved to, for the dialog to name
	Password string  // what was tried, retried after the answer
	Key      HostKey // the host key in question, when the key is unknown
	Value    string  // the password prompt's field
	Err      string
}

// State is what the window draws, and what a click acts on.
type State struct {
	// Act is the window: what the buttons call.
	Act Actions

	// Tabs is the panes of the window, the tabs in them, and which one has
	// the keyboard.
	Tabs *session.Set
	// Hosts are the saved hosts the panel lists.
	Hosts []store.Host

	// Panels is what each edge of the window shows, by edge name (left,
	// right, top, bottom): the left and the right can show a panel at the
	// same time. PanelOpen, PanelView and PanelDock are the summary of it —
	// whether anything is open, what the last one opened lists, and the edge
	// it is on — for the parts of the interface that talk about one panel.
	Panels map[string]int

	// PanelOpen shows the panel; PanelView is what it lists, and Query
	// filters it. Collapsed remembers the groups it shows folded, and
	// SortBy orders the hosts, by name or by address.
	PanelOpen bool
	PanelView int
	// PanelDock is where the panel sits: "" or "right" for the whole
	// height beside the panes, "left" for the other side, and "left-top",
	// "right-bottom" and the rest for half of one side.
	PanelDock string
	// RailOff turns a button of the left rail off for good: it is not
	// drawn, and a view it opens cannot show either. All on unless it is
	// set; the last slots are the buttons that are not views (new
	// connection, local shell, settings), see rail.go.
	RailOff [railButtonCount]bool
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
	Query        string
	Collapsed    map[string]bool
	SortBy       string
	// Files is what the panel's file view lists, of the session in front.
	Files Files
	// RenameOpen is the box over the tab with RenameKey: what the user
	// calls it, which outranks the program's own title.
	RenameOpen bool
	RenameKey  string
	RenameText string

	// EditorOpen is the file editor card over the panes: the text of the
	// file at EditorPath, as it was read (EditorSaved) and as it is now.
	EditorOpen  bool
	EditorPath  string
	EditorText  string
	EditorSaved string
	EditorErr   string
	// Transfers are the copies in flight and the last ones that ended,
	// oldest first: the panel shows the newest few under the file view.
	Transfers []*Transfer

	// RailSide is the edge each button sits on, by slot: empty is the left.
	// A view's button and the panel it opens are on the same side, which is
	// why this is one array rather than two settings.
	RailSide [railButtonCount]string

	// RailLabels is whether the rail writes the name of each button under
	// its icon: the buttons are the same, the strip is wider.
	RailLabels bool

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

	// MenuOpen is the menu of the band that shows, -1 for none, and MenuHi
	// the item of it the pointer or the keys highlighted. MenuButtons are
	// the labels of the band, which the open menu attaches its panel to.
	MenuOpen int
	MenuHi   int
	// MenuSub is the item whose submenu shows, and MenuSubHover whether the
	// pointer was in that submenu as it was drawn, which keeps it open
	// while the pointer crosses onto it.
	MenuSub        int
	MenuSubHover   bool
	MenuButtons    [3]myui.Element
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

	// Adding shows the connection dialog, FromManage remembers that it was
	// opened from the host list, and Edit is the host it edits, or -1.
	Adding     bool
	FromManage bool
	// NewTab is the kind of session the dialog is adding (TabShell, TabSSH,
	// …) and NewSection the page of it the tree picked.
	NewTab     int
	NewSection string
	Form       Form
	FormErr    string
	// FormErrOn names the field FormErr belongs to, as the form shows it.
	FormErrOn string
	Edit      int

	Managing bool
	About    bool
	Ask      *Ask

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
	// Broadcast sends what is typed in one pane to the servers in the
	// others, as a batch of hosts needs.
	Broadcast bool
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

// HostsIn returns the saved hosts filtered by the panel's query, in the
// panel's order.
func (st *State) HostsIn() []host {
	q := strings.ToLower(strings.TrimSpace(st.Query))
	out := make([]host, 0, len(st.Hosts))
	for _, h := range st.Hosts {
		if q == "" || strings.Contains(strings.ToLower(h.Label()), q) ||
			strings.Contains(strings.ToLower(h.ID()), q) ||
			strings.Contains(strings.ToLower(h.Group), q) ||
			hasTag(h.Tags, q) {
			out = append(out, h)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if st.SortBy == "name" {
			return strings.ToLower(out[i].Label()) < strings.ToLower(out[j].Label())
		}
		// By address: the host first, so the order does not change with
		// the user, then the port.
		hi, hj := strings.ToLower(out[i].Host), strings.ToLower(out[j].Host)
		if hi != hj {
			return hi < hj
		}
		return out[i].DialPort() < out[j].DialPort()
	})
	return out
}

// hasTag is whether one of the host's tags holds q, which is already
// lower case.
func hasTag(tags []string, q string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), q) {
			return true
		}
	}
	return false
}

// GroupPath cuts a group name into its levels, so that "dev>web" is a
// group "web" inside "dev". Spaces around a level are not part of it, and
// empty levels are dropped: "dev>>web" is the same group.
func GroupPath(g string) []string {
	var out []string
	for _, part := range strings.Split(g, ">") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// DockName is the place a saved name means: the whole height on the left,
// beside the rail, for an empty or unknown one, since the rail is on the
// left and the panel it opens belongs beside it.
func DockName(name string) string {
	// The old halves and the whole sides fold onto a dock too: the window
	// keeps its panels in the top and the bottom half of each side.
	switch name {
	case "left", "left-top":
		return "left-top"
	case "left-bottom":
		return "left-bottom"
	case "right-top":
		return "right-top"
	case "right", "right-bottom":
		return "right-bottom"
	}
	return "left-top"
}

// viewNames are the names the settings keep of the panel's views, by the
// order of the View constants.
var viewNames = []string{"hosts", "sessions", "files", "snippets", "triggers", "history"}

// ViewName is the name a panel view is saved as; unknown ones are the hosts.
func ViewName(view int) string {
	if view < 0 || view >= len(viewNames) {
		return viewNames[0]
	}
	return viewNames[view]
}

// ParseView reads a saved view name: unknown ones are the hosts, which is
// what the panel shows when nothing was saved.
func ParseView(name string) int {
	for i, n := range viewNames {
		if n == name {
			return i
		}
	}
	return ViewHosts
}

// railNames are the names the settings keep of the rail buttons that open
// no view; the views are saved with the view itself.
var railNames = map[int]string{
	railNewConnection: "new-connection",
	railLocalShell:    "local-shell",
	railSettings:      "settings",
}

// RailSlotName is the name a rail slot is saved as: empty for a view's slot.
func RailSlotName(slot int) string {
	return railNames[slot]
}

// RailSlotFromName reads a saved rail slot name: -1 when it names nothing.
func RailSlotFromName(name string) int {
	for slot, n := range railNames {
		if n == name {
			return slot
		}
	}
	return -1
}

// GroupChoices is every group these hosts are in, by full path and in tree
// order, which is what a "move to" submenu lists.
func GroupChoices(list []host) []string {
	var out []string
	var walk func(n *groupNode)
	walk = func(n *groupNode) {
		for _, k := range n.Kids {
			out = append(out, k.Key)
			walk(k)
		}
	}
	walk(groupTree(list))
	return out
}

// UngroupHosts lifts the hosts of a group, and of everything below it,
// one level up: "prod>web" and "prod>web>old" both become "prod", and a top
// level group's hosts become ungrouped. It says whether anything moved.
func UngroupHosts(list []store.Host, key string) ([]store.Host, bool) {
	path := GroupPath(key)
	if len(path) == 0 {
		return list, false
	}
	// The hosts of a group go to its parent, and the levels below it come
	// along: "prod>web>old" becomes "prod>old" when web is dissolved.
	parent := path[: len(path)-1 : len(path)-1]
	out := append([]store.Host(nil), list...)
	moved := false
	for i, h := range out {
		p := GroupPath(h.Group)
		if len(p) < len(path) {
			continue
		}
		same := true
		for j := range path {
			if !strings.EqualFold(p[j], path[j]) {
				same = false
				break
			}
		}
		if !same {
			continue
		}
		out[i].Group = strings.Join(append(append([]string(nil), parent...), p[len(path):]...), ">")
		moved = true
	}
	return out, moved
}

// groupNode is one level of the session tree: the hosts saved in it and the
// groups below it.
type groupNode struct {
	Key   string // "dev>web", the path it is found by
	Label string // "web", what the row says
	Hosts []host
	Kids  []*groupNode
}

// Count is how many hosts the group holds, its own and its levels' below.
func (n *groupNode) Count() int {
	total := len(n.Hosts)
	for _, k := range n.Kids {
		total += k.Count()
	}
	return total
}

// groupTree arranges hosts into the tree their group names describe. The
// hosts keep the order they came in, and every level is sorted by label.
func groupTree(list []host) *groupNode {
	root := &groupNode{}
	for _, h := range list {
		node := root
		for _, level := range GroupPath(h.Group) {
			key := level
			if node.Key != "" {
				key = node.Key + ">" + level
			}
			next := node.kid(key)
			if next == nil {
				next = &groupNode{Key: key, Label: level}
				node.Kids = append(node.Kids, next)
			}
			node = next
		}
		if node == root {
			root.Hosts = append(root.Hosts, h)
		} else {
			node.Hosts = append(node.Hosts, h)
		}
	}
	root.sortKids()
	return root
}

// kid is the child group with this key, or nil.
func (n *groupNode) kid(key string) *groupNode {
	for _, k := range n.Kids {
		if k.Key == key {
			return k
		}
	}
	return nil
}

// sortKids sorts the levels below this one, by label, case aside.
func (n *groupNode) sortKids() {
	sort.SliceStable(n.Kids, func(i, j int) bool {
		return strings.ToLower(n.Kids[i].Label) < strings.ToLower(n.Kids[j].Label)
	})
	for _, k := range n.Kids {
		k.sortKids()
	}
}

// DialogName is the dialog the window shows, if any.
func (st *State) DialogName() string {
	switch {
	case st.Ask != nil:
		return "ask"
	case st.Adding:
		return "connection"
	case st.Managing:
		return "manage"
	case st.SettingsOpen:
		return "settings"
	case st.About:
		return "about"
	}
	return ""
}

// takeKeys reports whether the terminal may take the keyboard back: a
// dialog, a menu, the command palette, or the panel's filter has it when one
// of them shows.
func (st *State) takeKeys() bool {
	return st.DialogName() == "" && st.MenuOpen < 0 && !st.PaletteOpen && !st.SearchFocused
}

// View builds a frame of the window.
func View(c *myui.Context, st *State) { st.view(c) }
