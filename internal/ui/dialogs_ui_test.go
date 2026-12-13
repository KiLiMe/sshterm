package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	"github.com/egoist/mygo/ui"
)

// TestTheDialogWearsTheWindowTheme: the dialog is a window of its own, and a
// window's context starts on mygo's light default (the system's). It drew a
// white card inside a dark window until `ConnectView` painted the theme first.
func TestTheDialogWearsTheWindowTheme(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	tt := ui.NewTester(func(c *ui.Context) { ConnectView(c, st) }, 720, 540)
	r, g, b, _ := tt.Image().RGBAAt(2, 30).RGBA()
	ink := defaultLook(SystemDark()).Background
	if uint8(r>>8) != ink.R || uint8(g>>8) != ink.G || uint8(b>>8) != ink.B {
		t.Fatalf("the bar is %02x%02x%02x, not the window's %02x%02x%02x",
			uint8(r>>8), uint8(g>>8), uint8(b>>8), ink.R, ink.G, ink.B)
	}
}

// TestSSHPageShowsAProxyAsAProxy: a forward with SOCKS set has no address of
// its own to reach, so the page says what it is instead of leaving an empty
// second box.
func TestSSHPageShowsAProxyAsAProxy(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	st.Form.Forwards = []store.Forward{
		{Listen: "127.0.0.1:8080", To: "localhost:80"},
		{Listen: "127.0.0.1:1080", SOCKS: true},
	}
	tt := ui.NewTester(func(c *ui.Context) { st.sshPage(c) }, 700, 900)
	if !tt.HasText("SOCKS5") {
		t.Fatal("the proxy row does not say it is a proxy")
	}
	// One tunnel keeps its arrow between the two boxes; the proxy row has
	// none, so the page has exactly one.
	arrows := 0
	for _, s := range tt.Texts() {
		if s == "→" {
			arrows++
		}
	}
	if arrows != 1 {
		t.Fatalf("%d arrows on the page, wanted one", arrows)
	}
}

// TestTheHostBoxSaysWhatItTakes: the box accepts the address ssh accepts, so
// it says so under itself; a person who pastes user@example.com:2222 without
// being told would think the box wanted a bare name.
func TestTheHostBoxSaysWhatItTakes(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	tt := ui.NewTester(func(c *ui.Context) { st.sshPage(c) }, 700, 900)
	want := "Paste it as ssh takes it: user@example.com:2222 fills in the user and the port."
	if !tt.HasText(want) {
		t.Fatalf("the host box does not say what it takes: %q", tt.Texts())
	}
}

// TestATunnelCanTurnAround: the arrow between the two boxes is the direction
// and the control — → reaches an address through the server, ← is listened on
// by the server and carried back here. A row has to fit beside the ×, so the
// direction is the arrow rather than a box of its own.
func TestATunnelCanTurnAround(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	st.Form.Forwards = []store.Forward{{Listen: "127.0.0.1:8080", To: "localhost:80"}}

	tt := ui.NewTester(func(c *ui.Context) { st.sshPage(c) }, 700, 900)
	r, ok := tt.Find("→")
	if !ok {
		t.Fatal("a tunnel row has no direction to turn")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !st.Form.Forwards[0].Remote {
		t.Fatal("clicking the arrow did not make the tunnel remote")
	}
	tt.Frame()
	if !tt.HasText("←") {
		t.Fatal("a remote tunnel does not point back")
	}

	// A SOCKS proxy only ever listens on this machine, so it is given no
	// direction at all.
	st.Form.Forwards = []store.Forward{{Listen: "127.0.0.1:1080", SOCKS: true}}
	tt.Frame()
	if tt.HasText("→") || tt.HasText("←") {
		t.Fatal("a SOCKS proxy is offered a direction it cannot go")
	}
}

// TestTheDialogTreeListsOnlyPagesThatWork: the tree offers the session and,
// for an SSH host, the terminal it is told about. Pages that would only say
// "Not built yet" are not listed at all.
func TestTheDialogTreeListsOnlyPagesThatWork(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH, NewSection: "session"}
	tt := ui.NewTester(func(c *ui.Context) { st.dialogTree(c) }, 240, 400)
	for _, want := range []string{i18n.T("Session"), i18n.T("Terminal")} {
		if !tt.HasText(want) {
			t.Fatalf("the tree has no %q", want)
		}
	}
	for _, gone := range []string{i18n.T("Keyboard"), i18n.T("Bell"), i18n.T("Proxy")} {
		if tt.HasText(gone) {
			t.Fatalf("the tree still promises %q", gone)
		}
	}
	// A shell on this machine is told no terminal, so it gets no page.
	shell := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabShell, NewSection: "session"}
	stt := ui.NewTester(func(c *ui.Context) { shell.dialogTree(c) }, 240, 400)
	if stt.HasText(i18n.T("Terminal")) {
		t.Fatal("a shell is offered a terminal page")
	}
}

// TestTheTerminalPageIsTheServersTerm: the page holds the TERM the server is
// told, and nothing that only looks like a setting.
func TestTheTerminalPageIsTheServersTerm(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH, NewSection: "terminal"}
	tt := ui.NewTester(func(c *ui.Context) { st.dialogPage(c) }, 700, 500)
	if !tt.HasText(i18n.T("What the server is told TERM is.")) {
		t.Fatal("the terminal page does not say what the field does")
	}
	if tt.HasText(i18n.T("Charset")) || tt.HasText(i18n.T("System")) {
		t.Fatal("the terminal page offers settings nothing acts on")
	}
}

// TestTelnetTakesItsOwnPort: turning to telnet brings 23 with it, unless the
// user wrote a port of their own.
func TestTelnetTakesItsOwnPort(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	st.Form.Port = "22"
	st.ChooseTab(TabTelnet)
	if st.Form.Port != "23" {
		t.Fatalf("telnet came up on %q, wanted 23", st.Form.Port)
	}
	st.Form.Port = "2323"
	st.ChooseTab(TabSSH)
	if st.Form.Port != "2323" {
		t.Fatalf("a port the user wrote changed to %q", st.Form.Port)
	}
	st.ChooseTab(TabTCP)
	if st.Form.Port != "2323" {
		t.Fatalf("a plain socket dropped the port: %q", st.Form.Port)
	}
}

// TestTheAlgorithmPageBelongsToSSH: the SSH algorithms are a handshake's,
// so the page is listed for SSH alone and shows the four lists when picked.
func TestTheAlgorithmPageBelongsToSSH(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	tt := ui.NewTester(func(c *ui.Context) { st.dialogTree(c) }, 220, 500)
	if !tt.HasText(i18n.T("SSH")) {
		t.Fatal("the tree does not offer the SSH page")
	}
	st.NewTab = TabTelnet
	tt.Frame()
	if tt.HasText(i18n.T("SSH")) {
		t.Fatal("telnet is offered SSH algorithms, which it never uses")
	}

	st.NewTab, st.NewSection = TabSSH, "ssh"
	page := ui.NewTester(func(c *ui.Context) { st.dialogPage(c) }, 760, 700)
	for _, s := range []string{"Key exchanges", "MACs", "Ciphers", "Host keys"} {
		if !page.HasText(i18n.T(s)) {
			t.Fatalf("the algorithm page has no %q", s)
		}
	}
}

// fakeChangedKey is a host key that differs from the record, with no server
// behind it: the card needs the two fingerprints and a way to replace.
type fakeChangedKey struct{ replaced bool }

func (f *fakeChangedKey) Type() string        { return "ssh-ed25519" }
func (f *fakeChangedKey) Fingerprint() string { return "SHA256:now" }
func (f *fakeChangedKey) Old() []string       { return []string{"ssh-ed25519 SHA256:was"} }
func (f *fakeChangedKey) Replace() error      { f.replaced = true; return nil }

// TestASrphfsogForATunnelStartsThatTunnel: a tunnel borrows a link of its own
// (ADR-60), so the answer to its question starts the tunnel, opens no tab, and
// the card says which tunnel is waiting on it (ADR-66).
func TestASrphfsogForATunnelStartsThatTunnel(t *testing.T) {
	act := &idle{}
	st := &State{Act: act, Tabs: session.New()}
	h := store.Host{Name: "box", Host: "10.0.0.1", User: "user"}
	st.Ask = &Ask{Addr: "10.0.0.1:22", Host: h, TunnelListen: "127.0.0.1:8080"}
	tt := ui.NewTester(func(c *ui.Context) { st.askDialog(c) }, 700, 600)
	tt.Frame()
	if !tt.HasText("The tunnel needs this to open: 127.0.0.1:8080") {
		t.Fatalf("the card does not name the tunnel it asks for: %v", tt.Texts())
	}
	st.Ask.Value = "hunter2"
	if err := tt.Click("Start the tunnel"); err != nil {
		t.Fatalf("no button to start the tunnel: %v", err)
	}
	if want := h.ID() + " 127.0.0.1:8080"; act.started != want {
		t.Fatalf("the answer started %q, want the tunnel %q", act.started, want)
	}
	if act.tunnelPW != "hunter2" {
		t.Fatalf("the tunnel was dialed with %q, want the password the card took", act.tunnelPW)
	}
}

// TestAChangedKeyCardShowsBothFingerprints: a key that differs from the one
// known_hosts has is a question with a record to replace, so the card shows
// what is there beside what came, and the button replaces the record rather
// than asking the user to go and edit the file by hand.
func TestAChangedKeyCardShowsBothFingerprints(t *testing.T) {
	key := &fakeChangedKey{}
	st := &State{Act: &idle{}, Tabs: session.New()}
	st.Ask = &Ask{Addr: "workstation:22", Changed: key}
	tt := ui.NewTester(func(c *ui.Context) { st.askDialog(c) }, 700, 600)
	for _, want := range []string{"Host key changed", "SHA256:was", "SHA256:now"} {
		if !tt.HasText(want) {
			t.Fatalf("the card does not say %q", want)
		}
	}
	if err := tt.Click("Replace the saved key and connect"); err != nil {
		t.Fatalf("no button to replace the record: %v", err)
	}
	if !key.replaced {
		t.Fatal("the button did not replace the record")
	}
	// The card stays up while the dial it started is out, and leaves it to the
	// dial to take it down: an answered question that vanished on his own left
	// a blank window for as long as the server took.
	if st.Ask == nil || !st.Ask.Busy {
		t.Fatalf("the card of the question that was answered is %+v, wanted it still up and dialing", st.Ask)
	}
}

// TestAPasswordForAReconnectGoesBackToItsTab: a tab that dropped and stopped
// at a password question is dialed again in that tab, where its scrollback
// and its place are, not in another tab that a second login would open.
func TestAPasswordForAReconnectGoesBackToItsTab(t *testing.T) {
	act := &idle{}
	s := &session.Session{Host: store.Host{Host: "10.0.0.1", User: "user"}}
	st := &State{Act: act, Tabs: session.New()}
	st.Ask = &Ask{Addr: "10.0.0.1:22", Session: s}
	tt := ui.NewTester(func(c *ui.Context) { st.askDialog(c) }, 700, 600)
	tt.Frame()
	st.Ask.Value = "hunter2"
	if err := tt.Click("Connect"); err != nil {
		t.Fatalf("no button to answer the password: %v", err)
	}
	if act.reconnected != s || act.reconnectPW != "hunter2" {
		t.Fatalf("the answer dialed %v with %q, wanted the tab it came from with the password", act.reconnected, act.reconnectPW)
	}
	if act.connected != "" {
		t.Fatalf("a reconnect opened a new tab of %q", act.connected)
	}
	if st.Ask == nil || !st.Ask.Busy {
		t.Fatalf("the card of the password that was answered is %+v, wanted it still up and dialing", st.Ask)
	}
}

// TestTheCardSaysTheDialIsRunning: a server can take seconds to say it turned a
// password down, and the card used to close the moment it was answered, leaving
// a blank window that reads as nothing happening. It stays, says it is dialing,
// and holds the button that would ask a second dial for the same password.
func TestTheCardSaysTheDialIsRunning(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("zh")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New()}
	st.Ask = &Ask{Addr: "10.0.0.1:22", Host: store.Host{Host: "10.0.0.1", User: "user"}, Value: "hunter2", Busy: true}
	tt := ui.NewTester(func(c *ui.Context) { st.askDialog(c) }, 700, 600)
	tt.Frame()
	if !tt.HasText("正在连接…") {
		t.Fatal("the card does not say the dial it started is running")
	}
	if err := tt.Click("连接"); err == nil {
		// A held button either does not answer the click or does not exist to
		// click; either way the answer must not dial twice.
		if act.connected != "" || act.reconnected != nil {
			t.Fatal("the held button dialed a second time for one password")
		}
	}
	if act.connected != "" || act.reconnected != nil {
		t.Fatal("the card dialed while it was already dialing")
	}
}

// TestAFirstDialStillOpensATabWhenThePasswordIsAnswered: the same card, from a
// dial that was opening a tab, keeps opening one.
func TestAFirstDialStillOpensATabWhenThePasswordIsAnswered(t *testing.T) {
	act := &idle{}
	st := &State{Act: act, Tabs: session.New()}
	st.Ask = &Ask{Addr: "10.0.0.1:22", Host: store.Host{Host: "10.0.0.1", User: "user"}}
	tt := ui.NewTester(func(c *ui.Context) { st.askDialog(c) }, 700, 600)
	tt.Frame()
	st.Ask.Value = "hunter2"
	if err := tt.Click("Connect"); err != nil {
		t.Fatalf("no button to answer the password: %v", err)
	}
	if act.connected == "" {
		t.Fatal("the answer did not open a tab")
	}
	if act.reconnected != nil {
		t.Fatal("a first dial dialed a tab that was already there")
	}
}

// TestTheFormKeepsAndConnectsAsTwoPresses: keeping a connection and opening it
// are two buttons, so a save never dials by itself (ADR-85).
func TestTheFormKeepsAndConnectsAsTwoPresses(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	tt := ui.NewTester(func(c *ui.Context) { ConnectView(c, st) }, 720, 540)
	count := map[string]int{}
	for _, s := range tt.Texts() {
		count[s]++
	}
	for _, want := range []string{i18n.T("Save only"), i18n.T("Save and connect"), i18n.T("Cancel")} {
		// Once each: a button built and then replaced is laid out twice, which
		// is a row of five presses where three were meant.
		if got := count[want]; got != 1 {
			t.Fatalf("%q is on the form %d times: %v", want, got, tt.Texts())
		}
	}
}
