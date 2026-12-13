package ui

// actions.go: what the window asks of the app, and the fields a form holds.
// Actions is the one interface between the two: every button, menu item and
// keystroke that does something to the machine ends here, and Form is what the
// interface hands back for a question or a dialog.
// The window never imports internal/app (app imports ui), so this interface is the
// whole contract. Adding a command means adding a line here and implementing it
// there — and the reason each line exists is one screen away, in the caller.

import (
	"sshterm/internal/session"
	"sshterm/internal/store"
)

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
	// OpenShell opens a local shell by the name this machine gives it.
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
	// ReconnectTab is Reconnect for one tab: the banner over a terminal
	// that is not the one in front still dials its own session.
	ReconnectTab(pi, ti int)
	// ReconnectWith dials s again with the password the prompt just took,
	// in the tab s already has: a reconnect that stopped at a question
	// comes back to its own tab, not to a new one.
	ReconnectWith(s *session.Session, password string)
	ClearScreen()
	// Submit saves the connection form and dials the host; SaveForm saves it
	// and closes the window without dialing, since a connection is kept
	// whether or not it is reached now (ADR-85).
	Submit()
	SaveForm()
	CloseForm()
	// CloseSurface closes one of the app's own windows: the ✕ in its bar and
	// the Escape key both come here, so a window closes itself and nothing
	// else (ADR-67).
	CloseSurface(Surface)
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

	// OpenSettings and OpenAbout open their dialog in the window of the
	// dialogs, which the cards cannot do themselves. OpenProjectPage is the
	// button on the card about the window, which opens the project's page in
	// the desktop's browser and says on the card when it cannot.
	OpenSettings()
	OpenAbout()
	OpenProjectPage()
	// OpenSettingsFolder and OpenProgramFolder show where the settings and
	// the executable live, in the desktop's file manager; ResetSettings
	// deletes settings.json and starts the window again, so that the next
	// run reads the defaults.
	OpenSettingsFolder()
	OpenProgramFolder()
	ResetSettings()
	// RediscoverShells asks this machine which shells it has now and brings
	// the panel's rows in step with it, answering what it found and what it
	// added so that the card that pressed it can say so.
	RediscoverShells() (found, added int)
	// ForgetGoneShells deletes the rows of shells this machine no longer
	// has, answering how many it dropped.
	ForgetGoneShells() (dropped int)
	SetLang(l string)
	SaveSettings()
	Show(id string) bool
	// OpenPath lists a directory in the panel's file view: the session's
	// own filesystem, or its SFTP server. An empty path asks for its home.
	OpenPath(path string)
	RevealFile(dir, name string)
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
	// PauseTransfer holds a copy where it is and ResumeTransfer lets it go
	// on, so a slow link can make room for something that matters more.
	PauseTransfer(id int)
	ResumeTransfer(id int)
	// OpenTunnelForm shows the window that keeps the tunnels with nothing
	// picked. CloseTunnelForm is its one button: it writes what the form says
	// and closes, and a write that fails keeps the window open on the reason
	// (ADR-84).
	// NewTunnel puts a new tunnel on its host at once and picks it, which is
	// what the window's "+" asks for: the row it makes is the thing the form
	// then edits. EditTunnel opens the same window on a tunnel the host
	// already keeps, whose form is read-only while it listens, and
	// DuplicateTunnel puts a copy of that one on the host beside it. A form
	// with a change in it is written before any of them takes it away.
	OpenTunnelForm()
	NewTunnel()
	CloseTunnelForm()
	EditTunnel(host, listen string)
	DuplicateTunnel()
	// MoveTunnel puts a tunnel one place up or down among its host's own,
	// which is the order the host opens them in.
	MoveTunnel(host, listen string, delta int)
	// StartTunnel and StopTunnel open and close the tunnel one row of the
	// network view shows, and DeleteTunnel forgets it: a tunnel is named by
	// the host that carries it and the address it listens on.
	StartTunnel(host, listen string)
	// StartTunnelWith is StartTunnel with the password the card just took,
	// which is how a tunnel of a host that keeps nothing to log in with is
	// opened (ADR-66).
	StartTunnelWith(host, listen, password string)
	StopTunnel(host, listen string)
	// StartAllTunnels and StopAllTunnels are the window's own switch, under
	// the form's: every tunnel that has what it takes, and every one that
	// listens (ADR-83).
	StartAllTunnels()
	StopAllTunnels()
	DeleteTunnel(host, listen string)
	// SetTunnelAuto says whether a tunnel opens when the program starts,
	// which is what the switch at the end of the tunnel form records.
	SetTunnelAuto(host, listen string, auto bool)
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
	// Disconnect closes the connection of the session in front and keeps its
	// tab, which is 关闭标签页 without closing it; SaveSessionAs opens the form
	// on that session, so that a connection dialed once can be kept in the
	// panel.
	Disconnect()
	SaveSessionAs()
	// StartLog and StopLog begin and end the file the session in front is
	// kept in while it runs, and OpenLogFolder shows where those files go
	// (ADR-71).
	StartLog()
	StopLog()
	OpenLogFolder()
	// ImportSSH adds the hosts ~/.ssh/config names and hosts.json does not
	// have yet, straight into the panel.
	ImportSSH()
	// OpenEditor reads the file at path into the editor card: the one on
	// this machine, or on the server the file view is of.
	OpenEditor(path string)
	OpenSearchHit(index int)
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
	// RememberUI keeps the docks' views, widths and weights, so the next
	// start opens the same way.
	RememberUI()
	// ResizeDock makes a dock wider (dx above zero) or narrower, and
	// ResetDock puts it back to the width it starts at.
	ResizeDock(side string, dx float32)
	ResetDock(side string)
	// RefreshHistory fills the history view for the session in front, with
	// the query the panel is showing; SendHistory types a line into that
	// session and ClearHistory forgets the lines it has.
	RefreshHistory()
	SendHistory(line string)
	ClearHistory()
	HostIndex(id string) int
	Invalidate()
	SyncTitle()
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
