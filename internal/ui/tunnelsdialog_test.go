// tunnelsdialog_test.go is the card the title bar's tunnel button raises: the
// button on the row, and what the card makes of a list of tunnels.
package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// TestTheTitleBarOpensTheTunnels: the tunnels have no panel of their own any
// more (ADR-34), so the button on the menu row is the way in, and there is no
// other way to reach them. The window is the app's to open (ADR-67), so the
// button asks for it and the app's own window is not this test's business.
func TestTheTitleBarOpensTheTunnels(t *testing.T) {
	english(t)
	fake := &idle{}
	st := &State{Act: fake, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	tt := myui.NewTester(func(c *myui.Context) { st.menuBar(c) }, 900, MenuRowHeight)
	if err := tt.Click(i18n.T("Tunnels")); err != nil {
		t.Fatalf("clicking the tunnel button: %v", err)
	}
	tt.Frame()
	if !fake.tunnels {
		t.Fatal("the button did not ask for the tunnel window")
	}
}

// TestTheCardListsTheTunnels: the card is the list, plus the way to make one
// more. The rows are the panel's own rows, so what they say is checked in
// tunnels_test.go; here the card only has to put them on screen.
func TestTheCardListsTheTunnels(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, WindowW: 900, WindowH: 700}
	st.TunnelsOpen = true
	st.Tunnels = []Tunnel{
		aTunnel(true, true),
		{Host: "h2", HostName: "other", Spec: store.Forward{Name: "db", Listen: "127.0.0.1:5432", To: "localhost:5432"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	// The hosts are group headings, which the list writes in capitals the way
	// every group heading in the app is written.
	// The list picks what the form edits, so with nothing picked the right
	// side is the one sentence and the button that makes a tunnel.
	for _, want := range []string{"web", "db", "OTHER", i18n.T("Tunnels"), i18n.T("New tunnel"), i18n.T("OK")} {
		if !tt.HasText(want) {
			t.Fatalf("the card does not say %q: %v", want, tt.Texts())
		}
	}
}

// TestTheFormHasRoomInATightWindow: the card is 720 wide and the form beside
// the list scrolls, so what matters at the smallest window the app is allowed
// is that the status line, the fields and the button at the bottom all still
// get drawn — the window is 640 tall in the screenshot the change was checked
// against (ADR-61).
func TestTheFormHasRoomInATightWindow(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, WindowW: 900, WindowH: 640}
	st.TunnelsOpen = true
	st.Tunnels = []Tunnel{aTunnel(false, true)}
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80", Name: "web"}
	st.TunnelFrom = &TunnelOrig{Host: "h1", Listen: "127.0.0.1:8080"}
	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 640)
	// The room the form is given is what the window leaves once the bar, the
	// padding, the gaps, the hint and the buttons are paid for, so the last
	// fields of the form have to be on screen too: a scroll that ends after the
	// first three fields is a form half of which is never seen.
	for _, want := range []string{
		"web", "127.0.0.1:8080", i18n.T("Start"), i18n.T("Name"), i18n.T("OK"),
		i18n.T("Listen port"), i18n.T("Target port"), i18n.T("Listen on"), i18n.T("Preview"),
	} {
		if !tt.HasText(want) {
			t.Fatalf("a 640-tall window does not show %q: %v", want, tt.Texts())
		}
	}
}

// TestTheStatusSaysWhatWentWrong: a tunnel whose link failed says so in its
// code, and the failure itself is on the card under that line, not only in a
// tooltip: the button that tries again sits beside it, so the words belong
// there (ADR-66).
func TestTheStatusSaysWhatWentWrong(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, WindowW: 900, WindowH: 700}
	st.TunnelsOpen = true
	tn := aTunnel(false, true)
	tn.Code = "E_NO_CREDS"
	tn.Err = "no credentials: give a key or a password"
	st.Tunnels = []Tunnel{tn}
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80", Name: "web"}
	st.TunnelFrom = &TunnelOrig{Host: "h1", Listen: "127.0.0.1:8080"}
	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	for _, want := range []string{
		i18n.T("No key or password for this host"),
		"no credentials: give a key or a password",
		i18n.T("Start"),
	} {
		if !tt.HasText(want) {
			t.Fatalf("the card does not say %q: %v", want, tt.Texts())
		}
	}
}

// TestTheListFillsTheWindowBesideTheForm: the left side is as tall as the form
// it stands beside, so "+" and "−" sit at the bottom of the column instead of
// hanging under the last row with a long empty box below them.
func TestTheListFillsTheWindowBesideTheForm(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1, WindowW: 760, WindowH: 620}
	st.TunnelsOpen = true
	st.Tunnels = []Tunnel{aTunnel(false, true)}
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80", Name: "web"}
	st.TunnelFrom = &TunnelOrig{Host: "h1", Listen: "127.0.0.1:8080"}
	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 760, 620)
	row, ok := tt.Find("web")
	plus, hadPlus := tt.Find("+")
	if !ok || !hadPlus {
		t.Fatalf("the window does not show the row and the +: %v", tt.Texts())
	}
	if gap := plus.Y - row.Y; gap < 200 {
		t.Fatalf("the \"+\" sits %.0f below the row, want it at the bottom of the column", gap)
	}
}

// TestTheTunnelWindowHasABarOfItsOwn: the window brings no title bar of its own
// (ADR-67), so the bar is what says what the window is, and its ✕ puts the
// window away — the same as Cancel, since a form nobody wrote is a copy.
func TestTheTunnelWindowHasABarOfItsOwn(t *testing.T) {
	english(t)
	act := &closing{idle: &idle{}}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tunnelFormBox(st, aTunnel(false, true))

	tt := myui.NewTester(func(c *myui.Context) { TunnelsView(c, st) }, 900, 700)
	if !tt.HasText(i18n.T("Tunnels")) {
		t.Fatalf("the window has no title, texts were %q", tt.Texts())
	}
	tt.Click("Close")
	tt.Frame()
	if !act.cancelled {
		t.Fatal("the ✕ did not put the window away")
	}
	if act.saved {
		t.Fatal("the ✕ wrote what was typed")
	}
}

// TestAWindowOfItsOwnLeavesTheKeyboard: the tunnel window is not drawn over the
// session (ADR-67), so the terminal behind it keeps the keyboard — typing in
// the session while the list of tunnels is open has to reach the pty.
func TestAWindowOfItsOwnLeavesTheKeyboard(t *testing.T) {
	st := &State{Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.TunnelsOpen = true
	if !st.takeKeys() {
		t.Fatal("the tunnel window took the keyboard from the terminal")
	}
	st.Adding = true
	if !st.takeKeys() {
		t.Fatal("the connection form took the keyboard from the terminal: it is a window of its own now (ADR-67)")
	}
	st.Ask = &Ask{}
	if st.takeKeys() {
		t.Fatal("a card over the window left the keyboard to the terminal")
	}
}
