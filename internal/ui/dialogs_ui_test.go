package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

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
