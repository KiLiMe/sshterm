// tunnels_test.go holds the tunnel list and the box that makes a tunnel: the
// menu a row brings, what the box says the tunnel will be, and what the form
// turns into once it is saved.
package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// english sets the language for a test of the words on the screen.
func english(t *testing.T) {
	t.Helper()
	was := i18n.Lang()
	i18n.Set("en")
	t.Cleanup(func() { i18n.Set(was) })
}

// aTunnel is one tunnel of the host "box", open or not, with or without a
// link up to carry it.
func aTunnel(running, linked bool) Tunnel {
	return Tunnel{
		Host: "h1", HostName: "box", Linked: linked, Running: running, Ready: true,
		Spec: store.Forward{Name: "web", Listen: "127.0.0.1:8080", To: "127.0.0.1:80"},
	}
}

// aHalfTunnel is one that has been made but not filled in: it listens on an
// address the window chose and reaches nowhere yet.
func aHalfTunnel() Tunnel {
	return Tunnel{
		Host: "h1", HostName: "box",
		Spec:    store.Forward{Listen: "127.0.0.1:8080"},
		Missing: i18n.T("Needs a target address"),
	}
}

// TestATunnelRowPicksTheTunnelForTheForm: a press on a row fills the form
// beside it; the glyph on the row's right is the separate thing — the only way a
// tunnel is started and stopped, since one that listens cannot be changed.
func TestATunnelRowPicksTheTunnelForTheForm(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Tunnels = []Tunnel{aTunnel(true, true)}

	tt := myui.NewTester(func(c *myui.Context) { st.tunnelPickList(c) }, 400, 600)
	if err := tt.RightClick("web"); err != nil {
		t.Fatalf("right clicking the row: %v", err)
	}
	isMenu(t, "a tunnel row", tt.Menu(), []string{i18n.T("Copy address")})
	tt.CloseMenu()

	// Pressing a row is what fills the form beside it, listening or not: the
	// form then says a tunnel that listens is read-only.
	st.Tunnels = []Tunnel{aTunnel(false, true)}
	tt = myui.NewTester(func(c *myui.Context) { st.tunnelPickList(c) }, 400, 600)
	if err := tt.Click("web"); err != nil {
		t.Fatalf("clicking the row: %v", err)
	}
	if act.editing != "h1 127.0.0.1:8080" {
		t.Fatalf("the row asked for %q, want the tunnel it shows", act.editing)
	}

	// The tunnel in front of the form is already picked: pressing it again is
	// not how what is typed in the form gets thrown away.
	act.editing = ""
	st.TunnelFrom = &TunnelOrig{Host: "h1", Listen: "127.0.0.1:8080"}
	tt = myui.NewTester(func(c *myui.Context) { st.tunnelPickList(c) }, 400, 600)
	if err := tt.Click("web"); err != nil {
		t.Fatalf("clicking the row that is already picked: %v", err)
	}
	if act.editing != "" {
		t.Fatalf("the picked row was asked for again: %q", act.editing)
	}
}

// TestATunnelRowStartsAndStopsItsTunnel: the glyph on the right of a row is how
// a tunnel listens and how it stops, without touching the form — which is what
// has to happen before the form can be written at all.
func TestATunnelRowStartsAndStopsItsTunnel(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Tunnels = []Tunnel{aTunnel(false, true)}

	tt := myui.NewTester(func(c *myui.Context) { st.tunnelPickList(c) }, 400, 600)
	if err := tt.Click("▶"); err != nil {
		t.Fatalf("clicking the start of a stopped tunnel: %v", err)
	}
	tt.Frame()
	if act.started != "h1 127.0.0.1:8080" {
		t.Fatalf("the row started %q, want the tunnel it shows", act.started)
	}

	st.Tunnels = []Tunnel{aTunnel(true, true)}
	tt = myui.NewTester(func(c *myui.Context) { st.tunnelPickList(c) }, 400, 600)
	if err := tt.Click("■"); err != nil {
		t.Fatalf("clicking the stop of a listening tunnel: %v", err)
	}
	tt.Frame()
	if act.stopped != "h1 127.0.0.1:8080" {
		t.Fatalf("the row stopped %q, want the tunnel it shows", act.stopped)
	}
}

// TestTheArrowsMoveATunnelAmongItsHostsOwn: the order of a host's tunnels is
// the order it opens them in, so the arrows under the list are what sets it.
func TestTheArrowsMoveATunnelAmongItsHostsOwn(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	second := aTunnel(false, true)
	second.Spec.Listen, second.Spec.Name = "127.0.0.1:8081", "db"
	st.Tunnels = []Tunnel{aTunnel(false, true), second}
	st.TunnelFrom = &TunnelOrig{Host: "h1", Listen: "127.0.0.1:8080"}

	tt := myui.NewTester(func(c *myui.Context) { st.tunnelPicker(c) }, 300, 600)
	if err := tt.Click("↓"); err != nil {
		t.Fatalf("clicking the arrow that moves the tunnel down: %v", err)
	}
	tt.Frame()
	if act.moved != "127.0.0.1:8080" || act.movedBy != 1 {
		t.Fatalf("the arrow moved %q by %d, want the tunnel in front moved down", act.moved, act.movedBy)
	}

	// The first of a run has nowhere to go up, so its arrow does nothing.
	act.moved = ""
	if err := tt.Click("↑"); err == nil {
		tt.Frame()
	}
	if act.moved != "" {
		t.Fatalf("the arrow at the top of a run moved %q", act.moved)
	}
}

// TestTheAddButtonOffersANewTunnelAndACopy: "+" is a menu, because a tunnel is
// made either from nothing or from the one in front, which is the one the user
// already got right, and both are a row in the list at once.
func TestTheAddButtonOffersANewTunnelAndACopy(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	st.Tunnels = []Tunnel{aTunnel(false, true)}
	st.TunnelFrom = &TunnelOrig{Host: "h1", Listen: "127.0.0.1:8080"}

	tt := myui.NewTester(func(c *myui.Context) { st.tunnelPicker(c) }, 300, 600)
	tt.Frame()
	if err := tt.Click("+"); err != nil {
		t.Fatalf("the add button is not under the list: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(i18n.T("Duplicate the tunnel in front")); err != nil {
		t.Fatalf("picking the copy of the tunnel in front: %v", err)
	}
	tt.Frame()
	if !act.duplicated {
		t.Fatal("the copy item did not copy the tunnel in front")
	}

	// The other item makes a tunnel rather than opening an empty form: the
	// list is where a tunnel the user is about to type into has to appear.
	if err := tt.Click("+"); err != nil {
		t.Fatalf("the add button is not under the list: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(i18n.T("New tunnel")); err != nil {
		t.Fatalf("picking a new tunnel: %v", err)
	}
	tt.Frame()
	if !act.created {
		t.Fatal("the new item did not make a tunnel")
	}
}

// TestTheFormSaysNothingUntilATunnelIsPicked: with no row picked the form has
// no tunnel to edit, so it takes nothing typed into it and says how a tunnel is
// made instead.
func TestTheFormSaysNothingUntilATunnelIsPicked(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.Hosts = []store.Host{aCarryingHost()}
	tt := myui.NewTester(func(c *myui.Context) { st.tunnelFields(c) }, 520, 600)
	tt.Frame()
	if !tt.HasText(i18n.T("Press + to make a tunnel: it goes in the list, and this form edits it.")) {
		t.Fatal("the form does not say how a tunnel is made")
	}
}

// aCarryingHost is the host a test tunnel sits on: an SSH one, which is the only
// kind a tunnel can run inside.
func aCarryingHost() store.Host {
	return store.Host{Name: "box", Host: "10.0.0.1", Protocol: "ssh"}
}

// TestTheAddButtonSaysWhenNoHostCanCarryATunnel: a tunnel runs inside an SSH
// connection, so a window of local shells has nothing "+" could put one on. The
// button is out of reach, and the form says why, instead of a menu whose items
// could only report the same thing after the press.
func TestTheAddButtonSaysWhenNoHostCanCarryATunnel(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Hosts = []store.Host{{Name: "zsh", Protocol: "shell", Shell: "zsh"}}

	pick := myui.NewTester(func(c *myui.Context) { st.tunnelPicker(c) }, 300, 600)
	pick.Frame()
	if _, ok := pick.Find("+"); !ok {
		t.Fatal("the add button is not under the list")
	}
	if err := pick.Click("+"); err == nil {
		pick.Frame()
	}
	if menu := pick.Menu(); len(menu) > 0 {
		t.Fatalf("a window with no host to carry a tunnel offered %q", menu)
	}
	if act.created {
		t.Fatal("a window with no host to carry a tunnel made one anyway")
	}

	form := myui.NewTester(func(c *myui.Context) { st.tunnelFields(c) }, 520, 600)
	form.Frame()
	if !form.HasText(T("Save a host first: a tunnel is carried by one.")) {
		t.Fatal("the form does not say that no host can carry a tunnel")
	}
}

// TestTheTunnelErrorSitsAboveTheForm: what the window could not do is said above
// the form, not under its last field: the form is dimmed and scrolls when the
// window is short, so a sentence at its end is a sentence the user has to hunt
// for, and the one thing a refused press must do is say why.
func TestTheTunnelErrorSitsAboveTheForm(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.Hosts = []store.Host{aCarryingHost()}
	st.TunnelErr = "This host already has a tunnel on that address."
	// The error is compared with the form, so the form has to be one.
	st.Tunnels = []Tunnel{{Host: st.Hosts[0].ID(), HostName: "box", Ready: true,
		Spec: store.Forward{Name: "web", Listen: "127.0.0.1:8080", To: "127.0.0.1:80"}}}
	st.TunnelFrom = &TunnelOrig{Host: st.Hosts[0].ID(), Listen: "127.0.0.1:8080"}
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080",
		ToHost: "127.0.0.1", ToPort: "80", Name: "web"}

	tt := myui.NewTester(func(c *myui.Context) { st.tunnelFields(c) }, 520, 240)
	tt.Frame()
	errAt, nameAt := -1, -1
	for i, s := range tt.Texts() {
		switch {
		case s == st.TunnelErr && errAt < 0:
			errAt = i
		case s == T("Name") && nameAt < 0:
			nameAt = i
		}
	}
	if errAt < 0 {
		t.Fatal("the window does not say what went wrong")
	}
	if nameAt < 0 {
		t.Fatal("the form has no name field to compare the error with")
	}
	if errAt > nameAt {
		t.Fatalf("the error is drawn after the form (%d > %d), where the scroll hides it", errAt, nameAt)
	}
}

// TestATunnelsPlaceIsWhereItSitsAmongItsHostsOwn: a tunnel is moved inside its
// own host's run, not in the list of every host there is.
func TestATunnelsPlaceIsWhereItSitsAmongItsHostsOwn(t *testing.T) {
	second := aTunnel(false, true)
	second.Spec.Listen, second.Spec.Name = "127.0.0.1:8081", "db"
	other := aTunnel(false, true)
	other.Host, other.HostName, other.Spec.Listen = "h2", "box2", "127.0.0.1:9000"
	st := &State{Tunnels: []Tunnel{aTunnel(false, true), other, second}}
	if at, count := st.tunnelPlace(second); at != 1 || count != 2 {
		t.Fatalf("the second of two reads as %d of %d", at, count)
	}
	if at, count := st.tunnelPlace(other); at != 0 || count != 1 {
		t.Fatalf("the only one of its host reads as %d of %d", at, count)
	}
}

// TestATunnelRowSaysWhenItIsNotFinished: a tunnel nobody has filled in yet is
// in the list all the same, and says so rather than naming addresses it does not
// have — and the glyph that would start it is not a thing to press.
func TestATunnelRowSaysWhenItIsNotFinished(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Tunnels = []Tunnel{aHalfTunnel()}

	tt := myui.NewTester(func(c *myui.Context) { st.tunnelPickList(c) }, 400, 600)
	// A row with no name goes by the address it listens on, and says what it
	// still lacks instead of "Not finished": the next step is the news.
	if !tt.HasText("127.0.0.1:8080") || !tt.HasText(T("Needs a target address")) {
		t.Fatal("a tunnel that is not finished is not named as one")
	}
	if err := tt.Click("▶"); err != nil {
		t.Fatalf("clicking the start of a tunnel that is not finished: %v", err)
	}
	tt.Frame()
	if act.started != "" {
		t.Fatalf("a tunnel that is not finished was started: %q", act.started)
	}
}

// TestTheFormOfATunnelThatListensIsReadOnly: a tunnel that is listening holds
// its port and cannot be written back, so its form says that instead of taking
// edits it would have to drop.
func TestTheFormOfATunnelThatListensIsReadOnly(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.TunnelsOpen = true
	st.Tunnels = []Tunnel{aTunnel(true, true)}
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80", Name: "web"}
	st.TunnelFrom = &TunnelOrig{Host: "h1", Listen: "127.0.0.1:8080"}
	st.WindowW, st.WindowH = 900, 700
	locked := i18n.T("It is listening: stop it before you change it.")

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if !tt.HasText(locked) {
		t.Fatalf("the form of a tunnel that listens does not say it is read-only: %v", tt.Texts())
	}
	if !tt.HasText(i18n.T("Stop")) {
		t.Fatalf("the form of a tunnel that listens has no button to stop it: %v", tt.Texts())
	}

	// Stopped, the note is gone and the form is the form again.
	st.Tunnels = []Tunnel{aTunnel(false, true)}
	tt = myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if tt.HasText(locked) {
		t.Fatalf("a stopped tunnel's form still says it cannot be changed: %v", tt.Texts())
	}
}

func TestATunnelRowSaysWhatIsWrong(t *testing.T) {
	english(t)
	tn := aTunnel(false, true)
	tn.Code, tn.Err = "E_PORT_IN_USE", "listen tcp 127.0.0.1:8080: bind: address already in use"
	note, bad := tunnelNote(tn)
	if !bad || note != i18n.T("Port already taken") {
		t.Fatalf("note=%q bad=%v, want the port already taken", note, bad)
	}
	if tip := tunnelTip(tn, note); tip != tn.Err {
		t.Fatalf("tip=%q, want the error itself %q", tip, tn.Err)
	}
	// A tunnel that never failed says what it is doing.
	if note, bad := tunnelNote(aTunnel(true, true)); bad || note != i18n.T("Listening") {
		t.Fatalf("note=%q bad=%v, want listening", note, bad)
	}
	if note, _ := tunnelNote(aTunnel(false, false)); note != i18n.T("Stopped") {
		t.Fatalf("note=%q, want a tunnel that is stopped", note)
	}
}

func TestTheTunnelDialogSaysWhatItWillDo(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	st.TunnelsOpen = true
	// The form edits a tunnel the list has: a form with nothing picked is one
	// nothing can be typed into (ADR-56).
	st.Tunnels = []Tunnel{{Host: st.Hosts[0].ID(), HostName: "box", Spec: store.Forward{Name: "web", Listen: "127.0.0.1:8080", To: "127.0.0.1:80"}}}
	st.TunnelFrom = &TunnelOrig{Host: st.Hosts[0].ID(), Listen: "127.0.0.1:8080"}
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80"}

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 520, 640)
	for _, want := range []string{
		i18n.T("Name"), i18n.T("Kind"), i18n.T("Host"),
		i18n.T("Listen port"), i18n.T("Target port"), i18n.T("Target address"),
		i18n.T("This machine only"), i18n.T("Every interface"), i18n.T("Start"),
		i18n.T("Open it when sshterm starts"), i18n.T("Preview"),
		"Local 127.0.0.1:8080 → 127.0.0.1:80",
	} {
		if !tt.HasText(want) {
			t.Fatalf("the box does not say %q; it says %q", want, tt.Texts())
		}
	}

	// A SOCKS proxy carries wherever the client says, so it has no target.
	st.TunnelForm.Kind, st.TunnelForm.Port = "socks", "1080"
	tt = myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 520, 640)
	if tt.HasText(i18n.T("Target port")) || tt.HasText(i18n.T("Target address")) {
		t.Fatalf("a SOCKS proxy still asks for a target; it says %q", tt.Texts())
	}
	if !tt.HasText("SOCKS5 127.0.0.1:1080") {
		t.Fatalf("the preview of a SOCKS proxy is not SOCKS5 127.0.0.1:1080; it says %q", tt.Texts())
	}

	// One window holds the list and the form, so a tunnel already stored is
	// picked in the list instead of being announced by a second title: the
	// window says the address it is editing, in the list and in the preview.
	st.Tunnels = []Tunnel{{Host: st.Hosts[0].ID(), HostName: "box", Spec: store.Forward{Name: "web", Listen: "127.0.0.1:8080", To: "127.0.0.1:80"}}}
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80"}
	st.TunnelFrom = &TunnelOrig{Host: st.Hosts[0].ID(), Listen: "127.0.0.1:8080"}
	tt = myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 520, 640)
	if !tt.HasText("127.0.0.1:8080") {
		t.Fatalf("the window that edits a tunnel does not say which one: %q", tt.Texts())
	}
}

// TestTheTunnelBoxFitsAShortWindow draws the box in the smallest window the
// app opens: its fields scroll and its buttons stay in the card, where a
// click can reach them.
func TestTheTunnelBoxFitsAShortWindow(t *testing.T) {
	english(t)
	const w, h = 520, 320
	st := baseList(&idle{})
	st.Hosts = []store.Host{{Name: "box", Host: "10.0.0.2", User: "root"}}
	st.TunnelsOpen = true
	st.TunnelForm = TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80"}
	st.WindowW, st.WindowH = w, h

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, w, h)
	for _, label := range []string{i18n.T("OK"), i18n.T("Apply"), i18n.T("Cancel")} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("the box does not show %q; it says %q", label, tt.Texts())
		}
		t.Logf("%s at %+v", label, r)
		if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
			t.Fatalf("%q is at %+v, outside the %d×%d window", label, r, w, h)
		}
	}
}

func TestATunnelFormBecomesATunnel(t *testing.T) {
	english(t)
	f := TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "8080", ToHost: "db", ToPort: "5432", Auto: true}
	spec := ForwardOf(f)
	if spec.Listen != "127.0.0.1:8080" || spec.To != "db:5432" || spec.SOCKS || spec.Remote {
		t.Fatalf("a local tunnel is %+v, want 127.0.0.1:8080 → db:5432", spec)
	}
	if !spec.Opens() {
		t.Fatal("a tunnel made with Auto on does not open with its session")
	}

	f.Kind, f.Auto = "remote", false
	if spec := ForwardOf(f); !spec.Remote || spec.Opens() {
		t.Fatalf("a remote tunnel made with Auto off is %+v, want remote and not opened", spec)
	}

	// A SOCKS proxy has no target at all, whatever the box still holds.
	f.Kind, f.Port, f.ToHost, f.ToPort = "socks", "1080", "db", "5432"
	spec = ForwardOf(f)
	if !spec.SOCKS || spec.To != "" || spec.Listen != "127.0.0.1:1080" {
		t.Fatalf("a SOCKS proxy is %+v, want 127.0.0.1:1080 with no target", spec)
	}
	if spec.Label() != "127.0.0.1:1080 → SOCKS5" {
		t.Fatalf("label=%q, want it to say it is a SOCKS5 proxy", spec.Label())
	}

	// The name is what the network view calls it; without one it goes by
	// its addresses.
	f.Kind, f.Name = "local", "  web  "
	if spec := ForwardOf(f); spec.Title() != "web" {
		t.Fatalf("title=%q, want the name it was given, trimmed", spec.Title())
	}
	f.Name = ""
	if spec := ForwardOf(f); spec.Title() != spec.Label() {
		t.Fatalf("title=%q, want the addresses %q", spec.Title(), spec.Label())
	}
}

// TestATunnelOnAPickedPortSaysWhichOneItGot: a tunnel that asks for port 0 is
// listed as asking for any port until it listens, and by the port the system
// gave it after: the row is where that number shows.
func TestATunnelOnAPickedPortSaysWhichOneItGot(t *testing.T) {
	english(t)
	spec := store.Forward{Name: "web", Listen: "127.0.0.1:0", To: "127.0.0.1:80"}
	if got, want := tunnelAddress(Tunnel{Spec: spec}), "127.0.0.1:"+T("any")+" → 127.0.0.1:80"; got != want {
		t.Fatalf("a tunnel that is off reads as %q, want %q", got, want)
	}
	on := Tunnel{Spec: spec, Running: true, At: "127.0.0.1:52341"}
	if got, want := tunnelAddress(on), "127.0.0.1:52341 → 127.0.0.1:80"; got != want {
		t.Fatalf("a tunnel that listens reads as %q, want %q", got, want)
	}
	// The preview says the same about a 0 typed in the form.
	preview := TunnelForm{Kind: "local", Bind: "127.0.0.1", Port: "0", ToHost: "127.0.0.1", ToPort: "80"}
	if got, want := tunnelPreview(preview), "Local 127.0.0.1:"+T("any")+" → 127.0.0.1:80"; got != want {
		t.Fatalf("a preview of port 0 reads as %q, want %q", got, want)
	}
}

// tunnelFormBox is the box showing one tunnel that is already stored, which is
// the only way the form and its status line are on screen at all.
func tunnelFormBox(st *State, tn Tunnel) {
	st.Tunnels = []Tunnel{tn}
	st.TunnelForm = TunnelForm{Host: tn.Host, Name: tn.Spec.Name, Kind: "local",
		Auto: tn.Spec.Opens(),
		Bind: "127.0.0.1", Port: "8080", ToHost: "127.0.0.1", ToPort: "80"}
	if tn.Spec.SOCKS {
		st.TunnelForm.Kind, st.TunnelForm.Port = "socks", "1080"
	}
	st.TunnelFrom = &TunnelOrig{Host: tn.Host, Listen: tn.Spec.Listen}
	st.TunnelsOpen = true
}

// TestTheWindowStartsAndStopsEveryTunnel: the button under the form is the
// window's own switch — every tunnel at once, where Start and Stop are one
// tunnel's — and it reads as what pressing it would do (ADR-83).
func TestTheWindowStartsAndStopsEveryTunnel(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aTunnel(false, true)
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if err := tt.Click(i18n.T("Start all")); err != nil {
		t.Fatalf("clicking Start all: %v", err)
	}
	if !act.startedAll {
		t.Fatal("Start all did not ask for every tunnel")
	}

	tn.Running = true
	tunnelFormBox(st, tn)
	tt = myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if !tt.HasText(i18n.T("Stop all")) {
		t.Fatalf("a listening tunnel does not turn the switch into Stop all: %v", tt.Texts())
	}
	if err := tt.Click(i18n.T("Stop all")); err != nil {
		t.Fatalf("clicking Stop all: %v", err)
	}
	if !act.stoppedAll {
		t.Fatal("Stop all did not ask for every tunnel")
	}
}

// TestTheWindowSwitchIsOutOfReachWithNothingToStart: a tunnel that is still
// being made is not something Start all can do anything with, so the button is
// there, out of reach, and says why.
func TestTheWindowSwitchIsOutOfReachWithNothingToStart(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aHalfTunnel()
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)
	st.TunnelForm.ToHost, st.TunnelForm.ToPort = "", ""

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	_ = tt.Click(i18n.T("Start all"))
	if act.startedAll {
		t.Fatal("Start all asked for a tunnel that cannot listen")
	}
}

// TestTheStatusLineStartsAndStopsTheTunnel: the form says whether the tunnel
// listens and gives the one button that changes it, so the row's 11px glyph is
// no longer the only way — and a tunnel that listens says why it cannot change.
func TestTheStatusLineStartsAndStopsTheTunnel(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aTunnel(false, true)
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if !tt.HasText(i18n.T("Stopped")) || !tt.HasText("127.0.0.1:8080") {
		t.Fatalf("the status line does not say the tunnel is stopped: %v", tt.Texts())
	}
	if err := tt.Click(i18n.T("Start")); err != nil {
		t.Fatalf("clicking Start: %v", err)
	}
	if want := tn.Host + " 127.0.0.1:8080"; act.started != want {
		t.Fatalf("Start asked for %q, want %q", act.started, want)
	}

	tn.Running = true
	tunnelFormBox(st, tn)
	tt = myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if err := tt.Click(i18n.T("Stop")); err != nil {
		t.Fatalf("clicking Stop: %v", err)
	}
	if want := tn.Host + " 127.0.0.1:8080"; act.stopped != want {
		t.Fatalf("Stop asked for %q, want %q", act.stopped, want)
	}
	if !tt.HasText(i18n.T("It is listening: stop it before you change it.")) {
		t.Fatalf("a listening tunnel does not say it cannot change: %v", tt.Texts())
	}
}

// TestATunnelThatIsNotFinishedCannotStart: the button is there, out of reach,
// and says what it waits for — a press that silently does nothing is worse.
func TestATunnelThatIsNotFinishedCannotStart(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aHalfTunnel()
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)
	st.TunnelForm.ToHost, st.TunnelForm.ToPort = "", ""

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	// mygo does not report a press on a button out of reach; what the press
	// must not do is ask for a start.
	_ = tt.Click(i18n.T("Start"))
	if act.started != "" {
		t.Fatalf("Start asked to start %q", act.started)
	}
}

// TestTheFormSaysWhatIsWrongBeforeTheSave: the box answers as the port is
// typed, so the save that would refuse it is not the first to know.
func TestTheFormSaysWhatIsWrongBeforeTheSave(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aTunnel(false, true)
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)

	draw := func() *myui.Tester {
		return myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	}

	st.TunnelForm.Port = "80x"
	if want := i18n.T("The listen port must be a number from 0 to 65535, 0 for one the system picks."); !draw().HasText(want) {
		t.Fatalf("a listen port that is not a number says nothing: %v", draw().Texts())
	}
	st.TunnelForm.Port = "8080"
	st.TunnelForm.ToPort = "70000"
	if want := i18n.T("The target port must be a number from 1 to 65535."); !draw().HasText(want) {
		t.Fatalf("a target port out of range says nothing: %v", draw().Texts())
	}
	st.TunnelForm.ToPort, st.TunnelForm.ToHost = "80", ""
	if want := i18n.T("The target address is missing."); !draw().HasText(want) {
		t.Fatalf("a tunnel with no target address says nothing: %v", draw().Texts())
	}

	// A second tunnel of the same host on the same address is refused by the
	// save; the box says it first.
	other := aTunnel(false, true)
	other.Host = tn.Host
	other.Spec.Listen = "127.0.0.1:9090"
	st.Tunnels = []Tunnel{tn, other}
	st.TunnelForm.ToHost, st.TunnelForm.Port = "127.0.0.1", "9090"
	if want := i18n.T("This host already has a tunnel on that address."); !draw().HasText(want) {
		t.Fatalf("an address another tunnel already uses says nothing: %v", draw().Texts())
	}
}

// TestEveryInterfaceSaysWhatItOpens: 0.0.0.0 is the choice that reaches
// further than this machine, and the box says so where it is chosen.
func TestEveryInterfaceSaysWhatItOpens(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aTunnel(false, true)
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)
	st.TunnelForm.Bind = "0.0.0.0"

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if want := i18n.T("Every interface: anything on this network can reach the port."); !tt.HasText(want) {
		t.Fatalf("0.0.0.0 says nothing about the network: %v", tt.Texts())
	}
}

// closing is an Actions whose Do runs at once and whose two ways out are
// recorded: the box goes out through the same door however it is dismissed.
type closing struct {
	*idle
	cancelled bool
	saved     bool
}

func (c *closing) Do(fn func())     { fn() }
func (c *closing) CancelTunnel()    { c.cancelled = true }
func (c *closing) CloseTunnelForm() { c.saved = true }

// TestDismissingTheBoxDropsWhatWasTyped: Escape and a press on the shade leave
// the box without going past its buttons, so the box cancels by itself instead
// of leaving the typed words in a form nobody sees — and instead of writing
// them, which is what only OK and Apply do (ADR-62).
func TestDismissingTheBoxDropsWhatWasTyped(t *testing.T) {
	english(t)
	act := &closing{idle: &idle{}}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aTunnel(false, true)
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if act.cancelled {
		t.Fatal("the box was closed while it was still open")
	}
	// Escape is the modal's own way out: it takes the card down without
	// touching Act, so the box has to notice and cancel by itself.
	tt.Key(0, myui.KeyEscape)
	tt.Frame()
	if !act.cancelled {
		t.Fatal("dismissing the box skipped the cancel")
	}
	if act.saved {
		t.Fatal("dismissing the box wrote what was typed")
	}
}

// forgetting is an Actions that records the tunnel it was asked to forget.
type forgetting struct {
	*idle
	forgot []string
}

func (f *forgetting) DeleteTunnel(host, listen string) { f.forgot = append(f.forgot, host+" "+listen) }

// TestForgettingATunnelAsksTwice: "-" is one press away from any row, and what
// it forgets is not on the screen afterwards; the second press is the answer.
func TestForgettingATunnelAsksTwice(t *testing.T) {
	english(t)
	act := &forgetting{idle: &idle{}}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aTunnel(false, true)
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if err := tt.Click("-"); err != nil {
		t.Fatalf("clicking -: %v", err)
	}
	if len(act.forgot) != 0 {
		t.Fatalf("the first press forgot %q", act.forgot)
	}
	if err := tt.Click(i18n.T("Forget?")); err != nil {
		t.Fatalf("the box does not ask again: %v", tt.Texts())
	}
	if want := tn.Host + " 127.0.0.1:8080"; len(act.forgot) != 1 || act.forgot[0] != want {
		t.Fatalf("the second press forgot %q, want %q", act.forgot, want)
	}
}

// TestTheFooterSaysWhatThereIsToWrite: the box writes only through its
// buttons, so the one sentence at the bottom says what state the form is in,
// and Apply is out of reach until there is something for it to keep.
func TestTheFooterSaysWhatThereIsToWrite(t *testing.T) {
	english(t)
	act := &applying{idle: &idle{}}
	st := baseList(act)
	st.Hosts = []store.Host{aCarryingHost()}
	tn := aTunnel(false, true)
	tn.Host = st.Hosts[0].ID()
	tunnelFormBox(st, tn)

	tt := myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if !tt.HasText(i18n.T("Nothing changed yet.")) {
		t.Fatalf("a form with nothing typed does not say so: %v", tt.Texts())
	}
	tt.Click(i18n.T("Apply"))
	if act.applied {
		t.Fatal("Apply kept a form with nothing typed in it")
	}

	st.TunnelForm.Name = "web2"
	tt = myui.NewTester(func(c *myui.Context) { (func(c *myui.Context) { TunnelsView(c, st) })(c) }, 900, 700)
	if !tt.HasText(i18n.T("Changed: Apply keeps it, OK keeps it and closes, Cancel drops it.")) {
		t.Fatalf("a changed form does not say what the buttons would do: %v", tt.Texts())
	}
	tt.Click(i18n.T("Apply"))
	if !act.applied {
		t.Fatal("Apply did nothing with a change waiting to be kept")
	}
}

// applying is an Actions that records the Apply button.
type applying struct {
	*idle
	applied bool
}

func (ap *applying) Do(fn func()) { fn() }
func (ap *applying) ApplyTunnel() { ap.applied = true }
