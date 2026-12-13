package app

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/sshfixture"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// The card hands the app a form full of text: what it reads as a tunnel, and
// what it refuses, is checked here rather than in the dialog, so a form the
// dialog cannot make wrong is still checked.
func TestTheTunnelFormIsCheckedBeforeItIsSaved(t *testing.T) {
	good := ui.TunnelForm{
		Host: "h1", Name: "web", Kind: "local", Bind: "127.0.0.1",
		Port: "8080", ToHost: "127.0.0.1", ToPort: "80", Auto: true,
	}
	tests := []struct {
		name string
		form ui.TunnelForm
		want string // "" means the form is taken
	}{
		{name: "a local port", form: good},
		{name: "a remote port", form: withKind(good, "remote")},
		{name: "a SOCKS proxy", form: withKind(good, "socks")},
		{name: "no host", form: withHost(good, ""), want: i18n.T("Pick the host that carries the tunnel.")},
		{name: "a listen port that is not a number", form: withPort(good, "http"), want: i18n.T("The listen port must be a number from 0 to 65535, 0 for one the system picks.")},
		// 0 asks the system for a port nobody has, which a tunnel may do.
		{name: "a listen port of zero", form: withPort(good, "0")},
		{name: "a listen port past the range", form: withPort(good, "70000"), want: i18n.T("The listen port must be a number from 0 to 65535, 0 for one the system picks.")},
		// A tunnel can be made before it is finished: what nobody has typed in
		// is kept as it is, and the row says it is not finished.
		{name: "no target port yet", form: withToPort(good, "")},
		{name: "nothing but the address", form: ui.TunnelForm{Host: good.Host, Kind: "local", Bind: "127.0.0.1", Port: "8080"}},
		{name: "a target port that is not a number", form: withToPort(good, "http"), want: i18n.T("The target port must be a number from 1 to 65535.")},
		{name: "no target address", form: withToHost(good, " "), want: i18n.T("The target address is missing.")},
		{name: "a SOCKS proxy needs no target", form: withToPort(withKind(good, "socks"), "")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, spec, err := tunnelSpec(tt.form)
			if tt.want != "" {
				if err == nil {
					t.Fatalf("took a form it should refuse: %+v", spec)
				}
				if err.Error() != tt.want {
					t.Fatalf("refused with %q, want %q", err, tt.want)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused a form it should take: %v", err)
			}
			if host != tt.form.Host {
				t.Fatalf("host reads as %q, want %q", host, tt.form.Host)
			}
			if spec.Name != tt.form.Name {
				t.Fatalf("name reads as %q, want %q", spec.Name, tt.form.Name)
			}
			if want := tt.form.Bind + ":" + tt.form.Port; spec.Listen != want {
				t.Fatalf("listen reads as %q, want %q", spec.Listen, want)
			}
			if spec.Opens() != tt.form.Auto {
				t.Fatalf("open on connect reads as %v, want %v", spec.Opens(), tt.form.Auto)
			}
			if tt.form.Kind == "socks" {
				if !spec.SOCKS || spec.To != "" {
					t.Fatalf("a SOCKS proxy came out as %+v", spec)
				}
				return
			}
			if tt.form.ToHost == "" && tt.form.ToPort == "" {
				// Nothing to reach yet: no address, rather than a lone colon.
				if spec.To != "" {
					t.Fatalf("a tunnel with no target reads %q, want none", spec.To)
				}
			} else if want := tt.form.ToHost + ":" + tt.form.ToPort; spec.To != want {
				t.Fatalf("target reads as %q, want %q", spec.To, want)
			}
			if spec.Remote != (tt.form.Kind == "remote") {
				t.Fatalf("remote reads as %v for a %s tunnel", spec.Remote, tt.form.Kind)
			}
		})
	}
}

func withHost(f ui.TunnelForm, host string) ui.TunnelForm { f.Host = host; return f }

func withKind(f ui.TunnelForm, kind string) ui.TunnelForm { f.Kind = kind; return f }

func withPort(f ui.TunnelForm, port string) ui.TunnelForm { f.Port = port; return f }

func withToHost(f ui.TunnelForm, host string) ui.TunnelForm { f.ToHost = host; return f }

func withToPort(f ui.TunnelForm, port string) ui.TunnelForm { f.ToPort = port; return f }

// A tunnel the store keeps reads back as the box's text, so that one made once
// can be changed rather than made again: both halves of each address, and the
// kind its two flags stand for.
func TestATunnelReadsBackAsTheBoxThatMadeIt(t *testing.T) {
	tests := []struct {
		name string
		spec store.Forward
		want ui.TunnelForm
	}{
		{
			name: "a local port",
			spec: store.Forward{Name: "web", Listen: "127.0.0.1:8080", To: "db:5432"},
			want: ui.TunnelForm{Name: "web", Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "db", ToPort: "5432", Auto: true},
		},
		{
			name: "a remote port",
			spec: store.Forward{Listen: "0.0.0.0:9000", To: "localhost:3000", Remote: true},
			want: ui.TunnelForm{Kind: "remote", Bind: "0.0.0.0", Port: "9000", ToHost: "localhost", ToPort: "3000", Auto: true},
		},
		{
			name: "a SOCKS proxy, which carries no single address",
			spec: store.Forward{Listen: "127.0.0.1:1080", SOCKS: true},
			want: ui.TunnelForm{Kind: "socks", Bind: "127.0.0.1", Port: "1080", Auto: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formOf(tt.spec); got != tt.want {
				t.Fatalf("the form reads as %+v, want %+v", got, tt.want)
			}
			// What the box then makes of it is the tunnel it came from, so a
			// box opened and saved unchanged writes nothing new.
			if back := ui.ForwardOf(formOf(tt.spec)); back.Listen != tt.spec.Listen || back.To != tt.spec.To ||
				back.SOCKS != tt.spec.SOCKS || back.Remote != tt.spec.Remote {
				t.Fatalf("the form makes %+v, want %+v", back, tt.spec)
			}
		})
	}
}

// An address is split at its last colon, since an IPv6 address keeps colons of
// its own in front of the port.
func TestAnAddressSplitsAtItsLastColon(t *testing.T) {
	tests := []struct{ addr, host, port string }{
		{"127.0.0.1:8080", "127.0.0.1", "8080"},
		{"db:5432", "db", "5432"},
		{"[::1]:8080", "[::1]", "8080"},
		{"2001:db8::1", "2001:db8:", "1"},
	}
	for _, tt := range tests {
		if host, port := splitAddr(tt.addr); host != tt.host || port != tt.port {
			t.Fatalf("%q splits as %q and %q, want %q and %q", tt.addr, host, port, tt.host, tt.port)
		}
	}
}

// The row a tunnel came from goes when it is edited, and the box may name
// another host: the tunnel is the same one, kept elsewhere.
func TestEditingATunnelOpensTheBoxOnIt(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{
		Name: "box", Host: "10.0.0.2", User: "root",
		Forwards: []store.Forward{{Name: "web", Listen: "127.0.0.1:8080", To: "localhost:80"}},
	}}
	a.EditTunnel(a.Hosts[0].ID(), "127.0.0.1:8080")
	if !a.TunnelsOpen {
		t.Fatal("the box did not open on the tunnel the row names")
	}
	if a.TunnelFrom == nil || a.TunnelFrom.Host != a.Hosts[0].ID() || a.TunnelFrom.Listen != "127.0.0.1:8080" {
		t.Fatalf("the box edits %+v, want the row that was clicked", a.TunnelFrom)
	}
	f := a.TunnelForm
	if f.Name != "web" || f.Port != "8080" || f.ToHost != "localhost" || f.ToPort != "80" || f.Host != a.Hosts[0].ID() {
		t.Fatalf("the box holds %+v, want the tunnel it edits", f)
	}
	// A tunnel that is not there opens nothing.
	a.CloseTunnelForm()
	a.EditTunnel(a.Hosts[0].ID(), "127.0.0.1:9999")
	if a.TunnelsOpen || a.TunnelFrom != nil {
		t.Fatal("the box opened on a tunnel no host keeps")
	}
}

// The shortened list is what the host keeps without the tunnel on that address,
// and the others stay where they were.
func TestDroppingATunnelKeepsTheRest(t *testing.T) {
	list := []store.Forward{{Listen: "127.0.0.1:8080"}, {Listen: "127.0.0.1:9090"}}
	kept := dropForward(list, "127.0.0.1:8080")
	if len(kept) != 1 || kept[0].Listen != "127.0.0.1:9090" {
		t.Fatalf("dropping one leaves %+v, want 127.0.0.1:9090", kept)
	}
	if len(list) != 2 || list[0].Listen != "127.0.0.1:8080" {
		t.Fatalf("the list was changed in place: %+v", list)
	}
}

// A tunnel made now does not open with its session: taking a port is something
// the user asks for, so the box starts with the chip off.
func TestANewTunnelDoesNotOpenWithTheSession(t *testing.T) {
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.OpenTunnelForm()
	if a.TunnelForm.Auto {
		t.Fatal("a tunnel made now opens with the session")
	}
}

// TestATunnelTheBoxKeepsIsNotStarted: OK writes the form and nothing else. The
// "open it when sshterm starts" chip is one thing, and taking a port now is
// another, pressed on the row — saving with the chip on dials nothing
// (ADR-54/82).
func TestATunnelTheBoxKeepsIsNotStarted(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	// Port 9 is nobody's: a dial would fail at once, without a server to run,
	// and the link it failed on would be there to see.
	a.Hosts = []store.Host{{Name: "box", Host: "127.0.0.1", Port: 9, User: "test"}}
	id := a.Hosts[0].ID()
	a.NewTunnel()
	a.TunnelForm.Name, a.TunnelForm.Port = "web", "8080"
	a.TunnelForm.ToHost, a.TunnelForm.ToPort = "127.0.0.1", "80"
	a.CloseTunnelForm()
	if a.runOfOrNil(id) != nil {
		t.Fatal("a tunnel kept without the chip was started")
	}
	a.NewTunnel()
	a.TunnelForm.Name, a.TunnelForm.Port, a.TunnelForm.Auto = "app", "0", true
	a.TunnelForm.ToHost, a.TunnelForm.ToPort = "127.0.0.1", "80"
	a.CloseTunnelForm()
	if r := a.runOfOrNil(id); r != nil {
		t.Fatalf("a tunnel kept with the chip on was started: %+v", r)
	}
	if a.linkOf(id) != nil {
		t.Fatal("saving a tunnel dialed its host")
	}
	if a.Ask != nil {
		t.Fatalf("saving a tunnel asked for a password: %+v", a.Ask)
	}
	// The chip is still what the store keeps: the next start reads it again.
	var opens bool
	for _, f := range a.Hosts[0].Forwards {
		if f.Name == "app" {
			opens = f.Opens()
		}
	}
	if !opens {
		t.Fatal("the chip was not written to the store")
	}
}

// TestATunnelThatListensIsNotWrittenBack: the window of a tunnel that is
// listening cannot change it, and closing it writes nothing.
func TestATunnelThatListensIsNotWrittenBack(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{
		Name: "box", Host: "10.0.0.2", User: "root",
		Forwards: []store.Forward{{Name: "web", Listen: "127.0.0.1:8080", To: "localhost:80"}},
	}}
	id := a.Hosts[0].ID()
	// A listener that is really listening: that, and not a flag, is what a
	// running tunnel is.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	a.runOf(id).forwards = append(a.runOf(id).forwards,
		&forwarder{spec: a.Hosts[0].Forwards[0], ln: ln})
	a.EditTunnel(id, "127.0.0.1:8080")
	a.TunnelForm.ToPort = "81"
	a.CloseTunnelForm()
	if got := a.Hosts[0].Forwards[0].To; got != "localhost:80" {
		t.Fatalf("the tunnel that listens was written back as %q", got)
	}
	if !a.TunnelsOpen {
		t.Fatal("the window closed on a form it could not keep")
	}
	if a.TunnelErr == "" {
		t.Fatal("the form does not say why it could not be kept")
	}
}

// TestAWindowThatWasNeverTypedInJustCloses: the window opens on a form of its
// own, and a form nobody touched is not a tunnel. Closing it writes nothing and
// says nothing, which is what a window with one button has to do.
func TestAWindowThatWasNeverTypedInJustCloses(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	a.OpenTunnelForm()
	a.CloseTunnelForm()
	if a.TunnelsOpen {
		t.Fatal("a window with nothing in it stayed open")
	}
	if a.TunnelErr != "" {
		t.Fatalf("a window with nothing in it said %q", a.TunnelErr)
	}
	if len(a.Hosts[0].Forwards) != 0 {
		t.Fatalf("a form nobody touched made %+v", a.Hosts[0].Forwards)
	}
}

// TestAnUnfinishedTunnelGoesWithTheWindow: the form is read-only until a row is
// picked, so a half-typed tunnel comes only from behind the window — and it has
// no row in the list, so it must not hold the window shut either.
func TestAnUnfinishedTunnelGoesWithTheWindow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	a.OpenTunnelForm()
	a.TunnelForm.Name = "web" // no port, so it is not a tunnel yet
	a.CloseTunnelForm()
	if a.TunnelsOpen {
		t.Fatal("a form that was never finished held the window shut")
	}
	if len(a.Hosts[0].Forwards) != 0 {
		t.Fatalf("a form that was never finished made %+v", a.Hosts[0].Forwards)
	}
}

// TestACopiedTunnelIsANewOne: "duplicate" puts a copy on the host at once and
// picks it, so saving it keeps both — which needs a second address, since a host
// keeps one tunnel per address.
func TestACopiedTunnelIsANewOne(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{
		Name: "box", Host: "10.0.0.2", User: "root",
		Forwards: []store.Forward{{Name: "web", Listen: "127.0.0.1:8080", To: "localhost:80"}},
	}}
	id := a.Hosts[0].ID()
	a.EditTunnel(id, "127.0.0.1:8080")
	a.DuplicateTunnel()
	if a.TunnelFrom == nil {
		t.Fatal("a copy is not picked, so the form does not edit it")
	}
	if want := fmt.Sprintf(i18n.T("%s copy"), "web"); a.TunnelForm.Name != want {
		t.Fatalf("a copy is called %q, want %q", a.TunnelForm.Name, want)
	}
	// The address of the tunnel it was copied from is taken, so the copy
	// takes the next one, and both are already on the host.
	if a.TunnelForm.Port != "8081" {
		t.Fatalf("a copy listens on %q, want 8081", a.TunnelForm.Port)
	}
	if len(a.Hosts[0].Forwards) != 2 {
		t.Fatalf("the copy was not written as it was made: the host keeps %+v", a.Hosts[0].Forwards)
	}
	a.CloseTunnelForm()
	if a.TunnelsOpen {
		t.Fatal("the window stayed open on a copy that is a tunnel")
	}
	if len(a.Hosts[0].Forwards) != 2 {
		t.Fatalf("the host keeps %+v", a.Hosts[0].Forwards)
	}
	if a.Hosts[0].Forwards[0].Listen != "127.0.0.1:8080" || a.Hosts[0].Forwards[1].Listen != "127.0.0.1:8081" {
		t.Fatalf("the copy is not beside the tunnel it was copied from: %+v", a.Hosts[0].Forwards)
	}
}

// TestACopyOfANamelessTunnelStaysUnnamed: a tunnel with no name shows its address
// in the list (ADR-61), so a copy of one must not be called " copy" — it can be
// nameless too, and the two are told apart by their addresses.
func TestACopyOfANamelessTunnelStaysUnnamed(t *testing.T) {
	configIn(t, t.TempDir())
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{
		Name: "box", Host: "10.0.0.2", User: "root",
		Forwards: []store.Forward{{Listen: "127.0.0.1:8080", To: "localhost:80"}},
	}}
	id := a.Hosts[0].ID()
	a.EditTunnel(id, "127.0.0.1:8080")
	a.DuplicateTunnel()
	if a.TunnelFrom == nil {
		t.Fatal("a copy is not picked, so the form does not edit it")
	}
	if a.TunnelForm.Name != "" {
		t.Fatalf("a copy of a tunnel with no name is called %q, want no name", a.TunnelForm.Name)
	}
	if a.TunnelForm.Port != "8081" {
		t.Fatalf("a copy listens on %q, want 8081", a.TunnelForm.Port)
	}
}

// TestMovingATunnelMovesItAmongItsHostsOwn: the order of a host's tunnels is the
// order it opens them in, so the arrows are the user's and they are saved.
func TestMovingATunnelMovesItAmongItsHostsOwn(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{
		Name: "box", Host: "10.0.0.2", User: "root",
		Forwards: []store.Forward{
			{Name: "web", Listen: "127.0.0.1:8080", To: "localhost:80"},
			{Name: "db", Listen: "127.0.0.1:5432", To: "localhost:5432"},
		},
	}}
	id := a.Hosts[0].ID()
	a.MoveTunnel(id, "127.0.0.1:5432", -1)
	if a.Hosts[0].Forwards[0].Name != "db" {
		t.Fatalf("the tunnels read %+v", a.Hosts[0].Forwards)
	}
	path, err := store.ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the hosts: %v", err)
	}
	if strings.Index(string(body), `"db"`) > strings.Index(string(body), `"web"`) {
		t.Fatalf("the order was not saved: %s", body)
	}
	// Off the end of the run is nowhere to go, and nothing is written.
	a.MoveTunnel(id, "127.0.0.1:5432", -1)
	if a.Hosts[0].Forwards[0].Name != "db" {
		t.Fatalf("a tunnel moved off the end of the run: %+v", a.Hosts[0].Forwards)
	}
}

// The chip at the end of the form is a decision the host keeps: turning it off
// says the tunnel no longer opens when the program starts, and that is what
// hosts.json says next start. Turning it on writes the choice without opening
// the tunnel (ADR-82).
func TestTurningATunnelOffIsSaved(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{
		Name: "box", Host: "10.0.0.2", User: "root",
		Forwards: []store.Forward{{Name: "web", Listen: "127.0.0.1:8080", To: "localhost:80"}},
	}}
	// A tunnel made before the field existed opens with the session.
	if !a.Hosts[0].Forwards[0].Opens() {
		t.Fatal("a tunnel with no auto field does not open with the session")
	}
	id := a.Hosts[0].ID()
	a.SetTunnelAuto(id, "127.0.0.1:8080", true)
	if r := a.runOfOrNil(id); r != nil {
		t.Fatalf("turning the chip on started the tunnel: %+v", r)
	}
	a.SetTunnelAuto(id, "127.0.0.1:8080", false)
	if a.Hosts[0].Forwards[0].Opens() {
		t.Fatal("the tunnel still opens with the session")
	}
	path, err := store.ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the hosts: %v", err)
	}
	if !strings.Contains(string(body), `"auto": false`) {
		t.Fatalf("hosts.json does not keep the choice: %s", body)
	}
}

// TestATunnelDialsItsOwnLink: a tunnel needs no tab. It makes a link of its own
// to its host and carries it there, and when that link cannot be made the row
// says so instead of going quiet or opening a terminal to say it in.
func TestATunnelDialsItsOwnLink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	pump := uiThread(a)
	// Port 9 is nobody's: the dial fails at once, without a server to run.
	a.Hosts = []store.Host{{
		Name: "box", Host: "127.0.0.1", Port: 9, User: "test",
		Forwards: []store.Forward{{Name: "web", Listen: "127.0.0.1:0", To: "localhost:80"}},
	}}
	id := a.Hosts[0].ID()
	a.TunnelsOpen = true // the rows are what this test reads
	a.StartTunnel(id, "127.0.0.1:0")

	deadline := time.Now().Add(20 * time.Second)
	for {
		pump()
		a.syncTunnels()
		if len(a.Tunnels) != 1 {
			t.Fatalf("tunnels are %d, want the one that was started", len(a.Tunnels))
		}
		if tn := a.Tunnels[0]; tn.Code != "" {
			if tn.Running {
				t.Fatal("a tunnel whose link failed says it is listening")
			}
			if tn.Err == "" {
				t.Fatal("the row does not say why the link failed")
			}
			if tn.Code != codeNoCreds {
				t.Fatalf("the row says %q, want %q: this host has no key and no kept password", tn.Code, codeNoCreds)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the link never failed: %+v", a.Tunnels[0])
		}
		time.Sleep(10 * time.Millisecond)
	}
	if tabs := a.Tabs.All(); len(tabs) != 0 {
		t.Fatalf("the tunnel opened %d tabs", len(tabs))
	}
}

// TestATunnelCarriesConnectionsWithoutATab: the whole of ADR-34 in one test —
// no tab is open, the tunnel dials its host by itself, and a connection made to
// the address it listens on comes out at the far side of the fixture.
func TestATunnelCarriesConnectionsWithoutATab(t *testing.T) {
	echo := echoServer(t)
	srv := startFixture(t, sshfixture.Options{})
	// The tunnel dials with the password the host keeps: the master password
	// seals one without the key file of a plain Protect, and what this test is
	// about is the tunnel, not where the password is.
	const master = "master"
	secret, err := sealVault(master, "test")
	if err != nil {
		t.Fatalf("seal the password: %v", err)
	}
	dir := t.TempDir()
	t.Setenv("AppData", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	pump := uiThread(a)
	a.Insecure = true
	a.Hosts = []store.Host{{
		Name: "box", Host: "127.0.0.1", Port: srv.Port(), User: "test", Secret: secret,
		Forwards: []store.Forward{{Name: "web", Listen: "127.0.0.1:0", To: echo.Addr().String()}},
	}}
	a.Settings.Vault = true
	if err := a.UnlockVault(master); err != nil {
		t.Fatalf("unlock the vault: %v", err)
	}
	id := a.Hosts[0].ID()
	a.TunnelsOpen = true // the rows are what this test reads
	a.StartTunnel(id, "127.0.0.1:0")

	deadline := time.Now().Add(20 * time.Second)
	var listening string
	for listening == "" {
		pump()
		if f := a.runOfOrNil(id).forwardOn("127.0.0.1:0"); f != nil && f.ln != nil {
			listening = f.ln.Addr().String()
		}
		if l := a.linkOf(id); l != nil && l.why != nil {
			t.Fatalf("the link failed: %v", l.why)
		}
		if time.Now().After(deadline) {
			t.Fatal("the tunnel never listened")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if tabs := a.Tabs.All(); len(tabs) != 0 {
		t.Fatalf("the tunnel opened %d tabs", len(tabs))
	}

	c, err := net.Dial("tcp", listening)
	if err != nil {
		t.Fatalf("dial the tunnel: %v", err)
	}
	defer c.Close()
	if _, err := c.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	buf := make([]byte, 5)
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.ReadFull(c, buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(buf) != "ping\n" {
		t.Fatalf("the far side heard %q", buf)
	}
	// The link is the tunnels', so it goes when the last of them is stopped.
	a.StopTunnel(id, "127.0.0.1:0")
	if a.linkOf(id) != nil {
		t.Fatal("the link outlived its last tunnel")
	}
}

// TestATunnelAsksForThePasswordItNeeds: a host that keeps nothing to log in
// with has no link to borrow, and that failure is the one a question can mend.
// The row says so in its own code, and the password the card takes dials the
// link, so the tunnel listens without a tab ever opening (ADR-66).
func TestATunnelAsksForThePasswordItNeeds(t *testing.T) {
	srv := startFixture(t, sshfixture.Options{})
	dir := t.TempDir()
	t.Setenv("AppData", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir) // no ~/.ssh/id_* to fall back on
	a := &App{State: &ui.State{Tabs: session.New()}}
	pump := uiThread(a)
	a.Insecure = true
	a.Hosts = []store.Host{{
		Name: "box", Host: "127.0.0.1", Port: srv.Port(), User: "test",
		Forwards: []store.Forward{{Name: "web", Listen: "127.0.0.1:0", To: "127.0.0.1:9"}},
	}}
	id := a.Hosts[0].ID()
	a.TunnelsOpen = true // the rows are what this test reads
	a.StartTunnel(id, "127.0.0.1:0")

	deadline := time.Now().Add(10 * time.Second)
	for a.Ask == nil {
		pump()
		if time.Now().After(deadline) {
			t.Fatal("the tunnel did not ask for the password its link needs")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if a.Ask.TunnelListen != "127.0.0.1:0" || a.Ask.Host.ID() != id {
		t.Fatalf("the card asks about %q on %q, want the tunnel on its host", a.Ask.TunnelListen, a.Ask.Host.ID())
	}
	if a.Ask.Session != nil {
		t.Fatal("the card of a tunnel names a tab")
	}
	a.syncTunnels()
	if got := a.Tunnels[0].Code; got != codeNoCreds {
		t.Fatalf("the row says %q, want %q", got, codeNoCreds)
	}

	// The card answered: the password it took is the one the link dials with.
	a.Ask.Busy = true
	a.StartTunnelWith(id, "127.0.0.1:0", "test")
	listening := ""
	for listening == "" {
		pump()
		if f := a.runOfOrNil(id).forwardOn("127.0.0.1:0"); f != nil && f.ln != nil {
			listening = f.ln.Addr().String()
		}
		if l := a.linkOf(id); l != nil && l.why != nil {
			t.Fatalf("the link failed with the password the card took: %v", l.why)
		}
		if time.Now().After(deadline) {
			t.Fatal("the tunnel never listened with the password it was given")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if a.Ask != nil {
		t.Fatal("the card stayed up after its tunnel's link was answered")
	}
	if tabs := a.Tabs.All(); len(tabs) != 0 {
		t.Fatalf("the tunnel opened %d tabs", len(tabs))
	}
	a.StopTunnel(id, "127.0.0.1:0")
}

// TestAFailedLinkIsForgottenWhenTheBoxCloses: the words about a link that
// failed are for the box that shows them; once it is closed the tunnel is only
// stopped again, instead of red until the next try (ADR-66).
func TestAFailedLinkIsForgottenWhenTheBoxCloses(t *testing.T) {
	a := &App{State: &ui.State{}}
	a.Hosts = []store.Host{{
		Name:     "box",
		Host:     "10.0.0.1",
		Forwards: []store.Forward{{Listen: "127.0.0.1:8080", To: "127.0.0.1:80"}},
	}}
	l := a.linkTo(a.Hosts[0].ID())
	l.why, l.code = errors.New("no credentials: give a key or a password"), codeNoCreds
	a.TunnelsOpen = true
	a.syncTunnels()
	if got := a.Tunnels[0].Code; got != codeNoCreds {
		t.Fatalf("the row says %q, want %q while the box is open", got, codeNoCreds)
	}
	a.TunnelsOpen = false
	a.syncTunnels()
	if got := a.Tunnels[0].Code; got != "" {
		t.Fatalf("the row still says %q with the box closed", got)
	}
}

// TestALinkGoesWithItsLastTunnel: a link is borrowed by the tunnels of a host,
// so it is kept while one of them runs and let go with the last. What is
// checked here is the bookkeeping: no server is dialed, the forwarders only say
// what they listen on.
func TestALinkGoesWithItsLastTunnel(t *testing.T) {
	a := &App{State: &ui.State{}}
	r := a.runOf("h1")
	r.forwards = []*forwarder{
		{spec: store.Forward{Name: "web", Listen: "127.0.0.1:8080"}},
		{spec: store.Forward{Name: "db", Listen: "127.0.0.1:5432"}},
	}
	a.linkTo("h1")
	if !a.stopTunnelOn("h1", "127.0.0.1:8080") {
		t.Fatal("stopping a tunnel that runs said it did not")
	}
	if a.runOfOrNil("h1") != r || len(r.forwards) != 1 {
		t.Fatalf("the tunnels are %v with %d of them, want them kept with 1", a.runOfOrNil("h1") != nil, len(r.forwards))
	}
	if a.stopTunnelOn("h1", "127.0.0.1:5432") != true {
		t.Fatal("stopping the last tunnel said it did not")
	}
	if a.runOfOrNil("h1") != nil {
		t.Fatal("the tunnels outlived their last tunnel")
	}
	if a.linkOf("h1") != nil {
		t.Fatal("the link outlived its last tunnel")
	}
}

// TestOpeningTheTunnelsWithNothingPickedIsBlank: the window the title bar and
// Ctrl+T raise starts on nothing, not on whatever the last tunnel left in the
// form.
func TestOpeningTheTunnelsWithNothingPickedIsBlank(t *testing.T) {
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.TunnelForm = ui.TunnelForm{Kind: "socks", Bind: "0.0.0.0", Port: "9999", ToHost: "db", ToPort: "1", Name: "old", Auto: true}
	a.OpenTunnels()
	if a.TunnelForm != (ui.TunnelForm{}) {
		t.Fatalf("the form holds %+v, want nothing", a.TunnelForm)
	}
}

// TestANewTunnelIsInTheListAtOnce: "+" makes a tunnel rather than a form the
// window has to remember, so the row it makes is there to be clicked, started
// and edited before anything is typed in it.
func TestANewTunnelIsInTheListAtOnce(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	id := a.Hosts[0].ID()

	a.NewTunnel()
	if len(a.Hosts[0].Forwards) != 1 {
		t.Fatalf("a new tunnel was not written: the host keeps %+v", a.Hosts[0].Forwards)
	}
	spec := a.Hosts[0].Forwards[0]
	if spec.Listen != "127.0.0.1:8080" {
		t.Fatalf("a new tunnel listens on %q, want 127.0.0.1:8080", spec.Listen)
	}
	// Nothing is typed into it yet: the address is chosen because it is how a
	// host tells its tunnels apart, and the rest waits for the form.
	if spec.Name != "" || spec.To != "" {
		t.Fatalf("a new tunnel came filled in: %+v", spec)
	}
	if a.TunnelFrom == nil || a.TunnelFrom.Host != id || a.TunnelFrom.Listen != spec.Listen {
		t.Fatalf("the form is not on the tunnel it made: %+v", a.TunnelFrom)
	}

	// The second one takes the next free address, so both are readable in the
	// list even before either is named.
	a.NewTunnel()
	if len(a.Hosts[0].Forwards) != 2 {
		t.Fatalf("the second tunnel was not written: the host keeps %+v", a.Hosts[0].Forwards)
	}
	if a.Hosts[0].Forwards[1].Listen != "127.0.0.1:8081" {
		t.Fatalf("the second tunnel listens on %q, want 127.0.0.1:8081", a.Hosts[0].Forwards[1].Listen)
	}
}

// TestATunnelThatIsNotFinishedIsKeptAsItIs: a tunnel can be made before it is
// finished, so closing the window on one that carries no address to reach keeps
// it — and does not try to listen on what it does not have.
func TestATunnelThatIsNotFinishedIsKeptAsItIs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	id := a.Hosts[0].ID()

	a.NewTunnel()
	a.CloseTunnelForm()
	if a.TunnelsOpen {
		t.Fatal("a tunnel nothing was typed into could not be closed")
	}
	if len(a.Hosts[0].Forwards) != 1 || a.Hosts[0].Forwards[0].To != "" {
		t.Fatalf("the half-made tunnel was not kept: %+v", a.Hosts[0].Forwards)
	}

	// Off the list it looks the same as before, and starting it says why it
	// cannot rather than binding an address it has not got.
	a.StartTunnel(id, a.Hosts[0].Forwards[0].Listen)
	if f := a.runOfOrNil(id).forwardOn(a.Hosts[0].Forwards[0].Listen); f != nil {
		t.Fatalf("a tunnel with nowhere to go was started: %+v", f)
	}
	if a.TunnelErr == "" {
		t.Fatal("starting a tunnel that is not finished said nothing")
	}
}

// TestATunnelThatIsNotFinishedIsNotOpened: a tunnel that is still being made is
// kept all the same, and nothing asks for it to listen — not the chip, which is
// read at the program's start, and not the save (ADR-57/82).
func TestATunnelThatIsNotFinishedIsNotOpened(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	id := a.Hosts[0].ID()
	a.NewTunnel()
	a.TunnelForm.Auto = true
	a.CloseTunnelForm()
	if r := a.runOfOrNil(id); r != nil && len(r.wanted) > 0 {
		t.Fatalf("a tunnel with nowhere to go was asked for: %+v", r.wanted)
	}
}

// TestANewTunnelNeedsAHost: a tunnel is carried by an SSH connection, so "+"
// with none to carry it says so in the window and writes nothing.
func TestANewTunnelNeedsAHost(t *testing.T) {
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.NewTunnel()
	if a.TunnelErr == "" {
		t.Fatal("a tunnel with no host to carry it said nothing")
	}
	if !a.TunnelsOpen {
		t.Fatal("the window that says why is not up")
	}
}

// configIn points the store at dir, which is where hosts.json is written.
func configIn(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
}

// blockedConfig points the store at a path a directory cannot be made of, so
// every save fails the way a full disk or a locked folder does.
func blockedConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	configIn(t, blocked)
}

// forwardOf finds the tunnel a host keeps on listen.
func forwardOf(t *testing.T, a *App, host, listen string) store.Forward {
	t.Helper()
	for _, h := range a.Hosts {
		if h.ID() != host {
			continue
		}
		for _, f := range h.Forwards {
			if f.Listen == listen {
				return f
			}
		}
	}
	t.Fatalf("no tunnel on %s", listen)
	return store.Forward{}
}

// TestARefusedWriteLeavesTheTunnelsAsTheyWere: the box stays up with what was
// typed, the list still holds the tunnel it had, and the second close saves
// once instead of appending the same tunnel again.
func TestARefusedWriteLeavesTheTunnelsAsTheyWere(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	id := a.Hosts[0].ID()
	a.NewTunnel()
	a.TunnelForm.ToHost, a.TunnelForm.ToPort = "127.0.0.1", "80"
	a.CloseTunnelForm()
	if a.TunnelsOpen {
		t.Fatalf("the first tunnel was not saved: %q", a.TunnelErr)
	}
	listen := a.Hosts[0].Forwards[0].Listen

	blockedConfig(t)
	a.EditTunnel(id, listen)
	a.TunnelForm.Name = "renamed"
	a.CloseTunnelForm()
	if !a.TunnelsOpen || a.TunnelErr == "" {
		t.Fatalf("a write that failed closed the box: open=%v err=%q", a.TunnelsOpen, a.TunnelErr)
	}
	if got := forwardOf(t, a, id, listen).Name; got != "" {
		t.Fatalf("a write that failed left %q in the list", got)
	}
	if a.TunnelForm.Name != "renamed" {
		t.Fatalf("the typed name was dropped: %q", a.TunnelForm.Name)
	}

	configIn(t, dir)
	a.CloseTunnelForm()
	if a.TunnelsOpen {
		t.Fatalf("the second close did not save: %q", a.TunnelErr)
	}
	if n := len(a.Hosts[0].Forwards); n != 1 {
		t.Fatalf("the second close left %d tunnels", n)
	}
	if got := forwardOf(t, a, id, listen).Name; got != "renamed" {
		t.Fatalf("the saved name is %q", got)
	}
}

// TestPickingAnotherTunnelWaitsForTheButtons: the form is a buffer and only the
// window's buttons write it, so picking another row neither saves behind the
// user's back nor drops what was typed: it waits, and says why (ADR-62).
func TestPickingAnotherTunnelWaitsForTheButtons(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	id := a.Hosts[0].ID()
	made := make([]string, 0, 2)
	for _, port := range []string{"8081", "8082"} {
		a.NewTunnel()
		a.TunnelForm.Name, a.TunnelForm.Port = "t"+port, port
		a.TunnelForm.ToHost, a.TunnelForm.ToPort = "127.0.0.1", "80"
		a.CloseTunnelForm()
		if a.TunnelsOpen {
			t.Fatalf("tunnel on %s was not saved: %q", port, a.TunnelErr)
		}
		made = append(made, "127.0.0.1:"+port)
	}

	a.EditTunnel(id, made[0])
	a.TunnelForm.Name = "db"
	a.EditTunnel(id, made[1])
	if a.TunnelFrom == nil || a.TunnelFrom.Listen != made[0] {
		t.Fatalf("the box moved to %+v with a change nothing wrote", a.TunnelFrom)
	}
	if !a.TunnelsOpen || a.TunnelErr == "" {
		t.Fatalf("the refused switch said nothing: open=%v err=%q", a.TunnelsOpen, a.TunnelErr)
	}
	if got := forwardOf(t, a, id, made[0]).Name; got == "db" {
		t.Fatalf("picking another row wrote %q behind the user's back", got)
	}

	// Apply writes what is typed and leaves the box where it is.
	a.ApplyTunnel()
	if !a.TunnelsOpen || a.TunnelErr != "" {
		t.Fatalf("applying closed the box, or said %q", a.TunnelErr)
	}
	if got := forwardOf(t, a, id, made[0]).Name; got != "db" {
		t.Fatalf("applying left the first tunnel named %q", got)
	}
	if a.TunnelFrom == nil || a.TunnelFrom.Listen != made[0] {
		t.Fatalf("applying moved the box to %+v", a.TunnelFrom)
	}

	// With nothing left to write, the other row is free to be picked.
	a.EditTunnel(id, made[1])
	if a.TunnelFrom == nil || a.TunnelFrom.Listen != made[1] {
		t.Fatalf("the box is on %+v, not on the other tunnel", a.TunnelFrom)
	}
}

// TestCancelDropsWhatWasTyped: the button that goes away without writing leaves
// the tunnel exactly as the store has it, and the next opening reads that back.
func TestCancelDropsWhatWasTyped(t *testing.T) {
	dir := t.TempDir()
	configIn(t, dir)
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	id := a.Hosts[0].ID()
	a.NewTunnel()
	a.TunnelForm.Name, a.TunnelForm.Port = "web", "8081"
	a.TunnelForm.ToHost, a.TunnelForm.ToPort = "127.0.0.1", "80"
	a.CloseTunnelForm()

	a.EditTunnel(id, "127.0.0.1:8081")
	a.TunnelForm.Name, a.TunnelForm.ToHost, a.TunnelForm.ToPort = "gone", "10.0.0.9", "81"
	a.CancelTunnel()
	if a.TunnelsOpen || a.TunnelFrom != nil || a.TunnelErr != "" {
		t.Fatalf("cancel left the box open: open=%v from=%+v err=%q", a.TunnelsOpen, a.TunnelFrom, a.TunnelErr)
	}
	spec := forwardOf(t, a, id, "127.0.0.1:8081")
	if spec.Name != "web" || spec.To != "127.0.0.1:80" {
		t.Fatalf("cancel wrote %+v over what was stored", spec)
	}

	// Opening the window again shows the stored tunnel, not what was dropped.
	a.EditTunnel(id, "127.0.0.1:8081")
	if a.TunnelForm.Name != "web" || a.TunnelForm.ToHost != "127.0.0.1" || a.TunnelForm.ToPort != "80" {
		t.Fatalf("the form came back as %+v", a.TunnelForm)
	}
}

// TestAllTunnelsStartAndStopTogether: the window's own switch starts every
// tunnel that has what it takes and stops every one that listens, link and all
// (ADR-83). One that is still being made is left alone.
func TestAllTunnelsStartAndStopTogether(t *testing.T) {
	echo := echoServer(t)
	srv := startFixture(t, sshfixture.Options{})
	dir := t.TempDir()
	configIn(t, dir)
	secret, err := store.Protect("test")
	if err != nil {
		t.Fatal(err)
	}
	a := &App{State: &ui.State{Tabs: session.New()}}
	pump := uiThread(a)
	a.Insecure = true
	to := echo.Addr().String()
	// Two addresses that are free now: a host names its tunnels by their
	// listen address, so two on port 0 would be one tunnel to the app.
	freePort := func() string {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := ln.Addr().String()
		_ = ln.Close()
		return addr
	}
	web, db := freePort(), freePort()
	a.Hosts = []store.Host{{
		Name: "box", Host: "127.0.0.1", Port: srv.Port(), User: "test", Secret: secret,
		Forwards: []store.Forward{
			{Name: "web", Listen: web, To: to},
			{Name: "db", Listen: db, To: to},
			{Name: "half", Listen: "127.0.0.1:0"},
		},
	}}
	id := a.Hosts[0].ID()
	a.TunnelsOpen = true
	a.StartAllTunnels()

	deadline := time.Now().Add(20 * time.Second)
	for listening := 0; listening < 2; {
		pump()
		listening = 0
		if r := a.runOfOrNil(id); r != nil {
			for _, f := range r.forwards {
				if f.ln != nil {
					listening++
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("Start all left %d tunnels listening, want 2", listening)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if r := a.runOfOrNil(id); len(r.wanted) != 0 {
		t.Fatalf("a tunnel that cannot listen was asked for: %+v", r.wanted)
	}

	a.StopAllTunnels()
	pump()
	if r := a.runOfOrNil(id); r != nil {
		t.Fatalf("Stop all left a tunnel behind: %+v", r.forwards)
	}
	if l := a.linkOf(id); l != nil {
		t.Fatalf("Stop all left the link up: %+v", l)
	}
}

// TestATunnelThatFailedTriesAgain: a tunnel that could not take its port keeps
// a forwarder that is not running; pressing Start again has to try again, not
// hand back the failure (ADR-83's button depends on it).
func TestATunnelThatFailedTriesAgain(t *testing.T) {
	srv := startFixture(t, sshfixture.Options{})
	dir := t.TempDir()
	configIn(t, dir)
	secret, err := store.Protect("test")
	if err != nil {
		t.Fatal(err)
	}
	// Hold the port so the first try fails with the address in use.
	hold, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	held := hold.Addr().String()
	a := &App{State: &ui.State{Tabs: session.New()}}
	pump := uiThread(a)
	a.Insecure = true
	a.Hosts = []store.Host{{
		Name: "box", Host: "127.0.0.1", Port: srv.Port(), User: "test", Secret: secret,
		Forwards: []store.Forward{{Name: "web", Listen: held, To: "localhost:80"}},
	}}
	id := a.Hosts[0].ID()
	a.TunnelsOpen = true
	a.StartTunnel(id, held)

	deadline := time.Now().Add(20 * time.Second)
	for {
		pump()
		if f := a.runOfOrNil(id).forwardOn(held); f != nil && f.code != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the tunnel never reported the port already taken")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := hold.Close(); err != nil {
		t.Fatal(err)
	}
	a.StartTunnel(id, held)
	deadline = time.Now().Add(10 * time.Second)
	for {
		pump()
		if f := a.runOfOrNil(id).forwardOn(held); f != nil && f.ln != nil {
			return
		}
		if time.Now().After(deadline) {
			f := a.runOfOrNil(id).forwardOn(held)
			t.Fatalf("Start did not try again: code=%q ln=%v", f.code, f.ln)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
