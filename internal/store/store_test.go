package store

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"sshterm/internal/layout"
)

// configDir points the user configuration directory of this test at a
// directory of its own, so nothing is read from or written to the real one.
func configDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS and Linux fallback
	return dir
}

func TestPaths(t *testing.T) {
	dir := configDir(t)
	hosts, err := ConfigPath()
	if err != nil {
		t.Fatalf("ConfigPath: %v", err)
	}
	settings, err := dataPath("settings.json")
	if err != nil {
		t.Fatalf("dataPath: %v", err)
	}
	if !strings.HasPrefix(hosts, dir) || !strings.HasPrefix(settings, dir) {
		t.Fatalf("paths outside the configuration directory: %q, %q", hosts, settings)
	}
	if filepath.Base(hosts) != "hosts.json" || filepath.Base(settings) != "settings.json" {
		t.Fatalf("unexpected file names: %q, %q", hosts, settings)
	}
	if filepath.Dir(hosts) != filepath.Dir(settings) {
		t.Fatalf("hosts and settings in different directories: %q, %q", hosts, settings)
	}
}

func TestLoadHostsMissing(t *testing.T) {
	configDir(t)
	f, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts: %v", err)
	}
	if len(f.Hosts) != 0 {
		t.Fatalf("hosts from nowhere: %v", f.Hosts)
	}
}

func TestHostsRoundTrip(t *testing.T) {
	dir := configDir(t)
	want := HostsFile{Hosts: []Host{
		{Name: "prod-web", Host: "172.16.0.100", User: "root", Group: "test"},
		{Host: "10.0.0.21", Port: 2222, User: "build", Key: "id_ed25519"},
	}}
	if err := SaveHosts(want); err != nil {
		t.Fatalf("SaveHosts: %v", err)
	}
	path := filepath.Join(dir, "sshterm", "hosts.json")
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(path); err != nil {
			t.Fatalf("stat: %v", err)
		} else if mode := info.Mode().Perm(); mode != 0o600 {
			t.Fatalf("hosts saved %v, want 0600", mode)
		}
	}
	got, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts: %v", err)
	}
	if len(got.Hosts) != 2 || !reflect.DeepEqual(got.Hosts, want.Hosts) {
		t.Fatalf("hosts came back as %+v, want %+v", got.Hosts, want.Hosts)
	}
}

func TestLoadHostsBroken(t *testing.T) {
	dir := configDir(t)
	path := filepath.Join(dir, "sshterm", "hosts.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadHosts(); err == nil {
		t.Fatal("broken hosts read without a word")
	} else if !strings.Contains(err.Error(), path) {
		t.Fatalf("error does not name the file: %v", err)
	}
}

func TestSettings(t *testing.T) {
	configDir(t)
	// Nothing saved yet: the language of the system, passwords not kept.
	if s := LoadSettings("zh"); s.Lang != "zh" || s.SavePasswords {
		t.Fatalf("settings from nowhere: %+v", s)
	}
	want := Settings{Lang: "en", SavePasswords: true, Startup: StartupShell, Last: []string{"local", "shell:cmd"}}
	if err := SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got := LoadSettings("zh")
	if got.Lang != want.Lang || got.SavePasswords != want.SavePasswords || got.Startup != want.Startup {
		t.Fatalf("settings came back as %+v, want %+v", got, want)
	}
	if !slices.Equal(got.Last, want.Last) {
		t.Fatalf("the remembered tabs came back as %v, want %v", got.Last, want.Last)
	}
}

// TestTerminalLookSurvivesTheFile keeps the font, its size, the row height
// and the terminal's theme across a save and a load, and fills in the size
// and the row height that a file naming neither leaves out.
func TestTerminalLookSurvivesTheFile(t *testing.T) {
	configDir(t)
	if s := LoadSettings("en"); s.FontSize != DefaultFontSize || s.LineHeight != DefaultLineHeight {
		t.Fatalf("settings from nowhere have a size of %v and a row height of %v", s.FontSize, s.LineHeight)
	}
	want := Settings{Lang: "en", Font: "Cascadia Mono", FontSize: 16, LineHeight: 1.25, TermTheme: "light", Palette: "nord-dark", TermPalette: "dracula-dark", Bell: "none"}
	if err := SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got := LoadSettings("zh")
	if got.Font != want.Font || got.FontSize != want.FontSize || got.LineHeight != want.LineHeight || got.TermTheme != want.TermTheme || got.Palette != want.Palette || got.TermPalette != want.TermPalette || got.Bell != want.Bell {
		t.Fatalf("the terminal's look came back as %+v, want %+v", got, want)
	}
}

func TestStartupMode(t *testing.T) {
	for _, tc := range []struct{ set, want string }{
		{"", StartupNone},
		{StartupNone, StartupNone},
		{StartupLast, StartupLast},
		{StartupShell, StartupShell},
		{"nonsense", StartupNone},
	} {
		if got := (Settings{Startup: tc.set}).StartupMode(); got != tc.want {
			t.Errorf("startup %q came back as %q, want %q", tc.set, got, tc.want)
		}
	}
}

// TestReconnectIsOffUnlessAsked: a file that says nothing about reconnecting
// means it does not (ADR-43), and the pointer is what tells one from the other.
func TestReconnectIsOffUnlessAsked(t *testing.T) {
	off, on := false, true
	for _, tc := range []struct {
		set  *bool
		want bool
	}{
		{nil, false},
		{&off, false},
		{&on, true},
	} {
		if got := (Settings{Reconnect: tc.set}).ReconnectOn(); got != tc.want {
			t.Errorf("reconnect %v came back as %v, want %v", tc.set, got, tc.want)
		}
	}
}

func TestSettingsWithoutLanguage(t *testing.T) {
	dir := configDir(t)
	path := filepath.Join(dir, "sshterm", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(Settings{SavePasswords: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings("zh"); got.Lang != "zh" || !got.SavePasswords {
		t.Fatalf("settings came back as %+v, want the system language", got)
	}
}

func TestHostIdentity(t *testing.T) {
	tests := []struct {
		host  Host
		id    string
		label string
		port  int
	}{
		{Host{Host: "example.com"}, "example.com:22", "example.com", 22},
		{Host{Host: "example.com", User: "root"}, "root@example.com:22", "root@example.com", 22},
		{Host{Host: "example.com", User: "root", Port: 2222}, "root@example.com:2222", "root@example.com", 2222},
		{Host{Host: "10.0.0.1", Name: "db"}, "10.0.0.1:22", "db", 22},
	}
	for _, tt := range tests {
		if got := tt.host.ID(); got != tt.id {
			t.Errorf("ID(%+v) = %q, want %q", tt.host, got, tt.id)
		}
		if got := tt.host.Label(); got != tt.label {
			t.Errorf("Label(%+v) = %q, want %q", tt.host, got, tt.label)
		}
		if got := tt.host.DialPort(); got != tt.port {
			t.Errorf("DialPort(%+v) = %d, want %d", tt.host, got, tt.port)
		}
	}
}

// TestSecret keeps a password the way the platform allows: DPAPI under this
// Windows account, or AES-GCM under the key of this data directory elsewhere
// (ADR-65): never in the open, and two seals of the same one differ. What the
// key file itself has to be is checked where it exists, in secret_other_test.go.
func TestSecret(t *testing.T) {
	configDir(t)
	secret, err := Protect("hunter2")
	if err != nil {
		t.Fatalf("Protect: %v", err)
	}
	if secret == "hunter2" || strings.Contains(secret, "hunter2") {
		t.Fatalf("the password was kept in the open: %q", secret)
	}
	again, err := Protect("hunter2")
	if err != nil {
		t.Fatalf("Protect again: %v", err)
	}
	if again == secret {
		t.Fatalf("the same password sealed to the same bytes twice: %q", secret)
	}
	plain, err := Unprotect(secret)
	if err != nil {
		t.Fatalf("Unprotect: %v", err)
	}
	if plain != "hunter2" {
		t.Fatalf("Unprotect = %q, want hunter2", plain)
	}
}

func TestWorkspaceRoundTrip(t *testing.T) {
	dir := configDir(t)
	ws := Workspace{
		Layout: &layout.Node{Dir: layout.Row, Ratio: 40,
			First: layout.Of("p1"), Second: layout.Of("p2")},
		Tabs:  map[string][]string{"p1": {"root@a:22"}, "p2": {"local"}},
		Focus: "p2",
	}
	if err := SaveWorkspace(ws); err != nil {
		t.Fatalf("SaveWorkspace: %v", err)
	}
	path, err := WorkspacePath()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(path, dir) {
		t.Fatalf("the workspace went to %q, want under %q", path, dir)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("the workspace is %v, want 0600", info.Mode().Perm())
	}
	back, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace: %v", err)
	}
	if back.Focus != "p2" || back.Layout.Ratio != 40 {
		t.Fatalf("workspace read back as %+v", back)
	}
	if got := back.Tabs["p1"]; len(got) != 1 || got[0] != "root@a:22" {
		t.Fatalf("tabs read back as %v", back.Tabs)
	}
	if leaves := back.Layout.Leaves(); len(leaves) != 2 || leaves[0] != "p1" {
		t.Fatalf("layout read back as %v", leaves)
	}
}

func TestWorkspaceOfNoFile(t *testing.T) {
	configDir(t)
	ws, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace of nothing: %v", err)
	}
	if ws.Layout != nil || len(ws.Tabs) != 0 {
		t.Fatalf("a window that never saved a workspace read back %+v", ws)
	}
}

func TestWorkspaceRepairsItself(t *testing.T) {
	configDir(t)
	path, err := WorkspacePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	// A split with one side, a share past the drag limit, and no focus.
	body := `{"layout":{"dir":"row","ratio":3,"first":{"pane":"p1"}},"tabs":{"p1":["local"]}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	ws, err := LoadWorkspace()
	if err != nil {
		t.Fatalf("LoadWorkspace: %v", err)
	}
	if ws.Layout == nil || !ws.Layout.IsLeaf() || ws.Layout.Pane != "p1" {
		t.Fatalf("a broken layout read back as %+v", ws.Layout)
	}
}

func TestForwardsSurviveTheFile(t *testing.T) {
	dir := configDir(t)
	f := HostsFile{Hosts: []Host{{
		Host: "example.com",
		Forwards: []Forward{
			{Listen: "127.0.0.1:8080", To: "localhost:80"},
			{Listen: "127.0.0.1:5432", To: "db.internal:5432"},
			{Listen: "127.0.0.1:1080", SOCKS: true},
		},
	}}}
	if err := SaveHosts(f); err != nil {
		t.Fatalf("SaveHosts: %v", err)
	}
	got, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts: %v", err)
	}
	if len(got.Hosts) != 1 || len(got.Hosts[0].Forwards) != 3 {
		t.Fatalf("forwards came back as %+v", got.Hosts)
	}
	if got.Hosts[0].Forwards[1].To != "db.internal:5432" {
		t.Fatalf("second forward is %+v", got.Hosts[0].Forwards[1])
	}
	if proxy := got.Hosts[0].Forwards[2]; !proxy.SOCKS || proxy.To != "" {
		t.Fatalf("the proxy came back as %+v", proxy)
	}
	_ = dir
}

// A shell host has no address: what it runs and where it starts are what
// the file has to keep, along with the words the filter matches.
func TestShellHostSurvivesTheFile(t *testing.T) {
	configDir(t)
	f := HostsFile{Hosts: []Host{{
		Name:     "pwsh dev",
		Protocol: "shell",
		Command:  "pwsh.exe",
		Args:     "-NoLogo -NoProfile",
		Dir:      "C:/Users/me/source",
		Tags:     []string{"dev", "windows"},
	}}}
	if err := SaveHosts(f); err != nil {
		t.Fatalf("SaveHosts: %v", err)
	}
	got, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts: %v", err)
	}
	if len(got.Hosts) != 1 {
		t.Fatalf("hosts came back as %+v", got.Hosts)
	}
	h := got.Hosts[0]
	if h.Protocol != "shell" || h.Command != "pwsh.exe" || h.Args != "-NoLogo -NoProfile" {
		t.Fatalf("program came back as %+v", h)
	}
	if h.Dir != "C:/Users/me/source" || len(h.Tags) != 2 || h.Tags[1] != "windows" {
		t.Fatalf("dir and tags came back as %+v", h)
	}
	if h.ID() != "shell:pwsh dev" {
		t.Fatalf("id is %q", h.ID())
	}
}

// A serial host keeps the framing of its line: 8N1 unless the equipment on
// the other end needs another, and a host saved before the fields existed
// answers 8N1 to the helpers rather than zeroes.
func TestSerialFramingSurvivesTheFile(t *testing.T) {
	configDir(t)
	f := HostsFile{Hosts: []Host{
		{Name: "console", Protocol: "serial", Serial: "COM3", Baud: 9600,
			SerialBits: "7", SerialParity: "Even", SerialStop: "2"},
		{Name: "old console", Protocol: "serial", Serial: "COM4"},
		{Name: "garbled", Protocol: "serial", Serial: "COM5",
			SerialBits: "9", SerialParity: "weird", SerialStop: "3"},
	}}
	if err := SaveHosts(f); err != nil {
		t.Fatalf("SaveHosts: %v", err)
	}
	got, err := LoadHosts()
	if err != nil {
		t.Fatalf("LoadHosts: %v", err)
	}
	if len(got.Hosts) != 3 {
		t.Fatalf("hosts came back as %+v", got.Hosts)
	}
	h := got.Hosts[0]
	if h.SerialDataBits() != 7 || h.SerialParityName() != "Even" || h.SerialStopName() != "2" {
		t.Fatalf("framing came back as %+v", h)
	}
	if h.BaudRate() != 9600 {
		t.Fatalf("speed came back as %d", h.BaudRate())
	}
	for _, h := range got.Hosts[1:] {
		if h.SerialDataBits() != 8 || h.SerialParityName() != "None" || h.SerialStopName() != "1" {
			t.Fatalf("%s is not 8N1: %+v", h.Name, h)
		}
	}
	if got.Hosts[1].BaudRate() != 115200 {
		t.Fatalf("a host without a speed is not 115200: %d", got.Hosts[1].BaudRate())
	}
}

func TestVaultSealsAndOpens(t *testing.T) {
	sealed, err := SealVault("hunter2", "s3cret")
	if err != nil {
		t.Fatalf("SealVault: %v", err)
	}
	if !IsVaultSecret(sealed) {
		t.Fatalf("IsVaultSecret(%q) = false", sealed)
	}
	if strings.Contains(sealed, "s3cret") {
		t.Fatalf("the secret is in the clear: %q", sealed)
	}
	plain, err := OpenVault("hunter2", sealed)
	if err != nil {
		t.Fatalf("OpenVault: %v", err)
	}
	if plain != "s3cret" {
		t.Fatalf("OpenVault = %q, want s3cret", plain)
	}
	// The same password sealed twice must not give the same bytes: the salt
	// is per secret.
	again, err := SealVault("hunter2", "s3cret")
	if err != nil {
		t.Fatalf("SealVault: %v", err)
	}
	if again == sealed {
		t.Fatal("two seals of the same password are equal")
	}
}

func TestVaultRefusesTheWrongPassword(t *testing.T) {
	sealed, err := SealVault("hunter2", "s3cret")
	if err != nil {
		t.Fatalf("SealVault: %v", err)
	}
	if _, err := OpenVault("hunter3", sealed); err == nil {
		t.Fatal("OpenVault with the wrong password did not fail")
	}
	if _, err := OpenVault("", sealed); err == nil {
		t.Fatal("OpenVault with no password did not fail")
	}
	if _, err := OpenVault("hunter2", "not-a-vault-secret"); err == nil {
		t.Fatal("OpenVault of a secret of this account did not fail")
	}
	if _, err := SealVault("", "s3cret"); err == nil {
		t.Fatal("SealVault with no password did not fail")
	}
}

// TestTheChromeSurvivesTheFile keeps the panel's side and view, whether it
// was up, and the rail buttons that were off across a save and a load: the
// window opens the way it was left.
func TestTheChromeSurvivesTheFile(t *testing.T) {
	configDir(t)
	if s := LoadSettings("en"); s.UI != nil {
		t.Fatalf("settings from nowhere remember a chrome: %+v", s.UI)
	}
	closed := false
	want := Settings{Lang: "en", UI: &UI{
		PanelOpen:     &closed,
		PanelView:     "files",
		DockLeft:      DockOrder{{"files"}},
		DockRight:     DockOrder{{"sessions"}},
		DockLeftWidth: 240,
		DockWeights:   map[string]float32{"files": 2.5},
	}}
	if err := SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got := LoadSettings("en")
	if got.UI == nil || got.UI.PanelView != "files" || got.UI.DockLeftWidth != 240 {
		t.Fatalf("the chrome came back as %+v, want %+v", got.UI, want.UI)
	}
	if got.UI.PanelOpen == nil || *got.UI.PanelOpen {
		t.Fatalf("the panel's openness came back as %v, want false", got.UI.PanelOpen)
	}
	sameDock := func(x, y DockOrder) bool {
		return slices.EqualFunc(x, y, func(a, b []string) bool { return slices.Equal(a, b) })
	}
	if !sameDock(got.UI.DockLeft, DockOrder{{"files"}}) || !sameDock(got.UI.DockRight, DockOrder{{"sessions"}}) {
		t.Fatalf("the docks came back as %v / %v, want %v / %v", got.UI.DockLeft, got.UI.DockRight, want.UI.DockLeft, want.UI.DockRight)
	}
	if !maps.Equal(got.UI.DockWeights, want.UI.DockWeights) {
		t.Fatalf("the weights came back as %v, want %v", got.UI.DockWeights, want.UI.DockWeights)
	}
}

// TestTheSessionSurvivesTheFile keeps the local shell 会话设置 names across a
// save and a load, and reads a file without one as no choice at all.
func TestTheSessionSurvivesTheFile(t *testing.T) {
	configDir(t)
	if s := LoadSettings("en"); s.Session != nil {
		t.Fatalf("settings from nowhere name a session: %+v", s.Session)
	}
	want := Settings{Lang: "en", Session: &Session{Program: `C:\Program Files\PowerShell\7\pwsh.exe`, Args: "-NoLogo", Dir: `C:\src`, Tags: []string{"dev", "work"}}}
	if err := SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got := LoadSettings("en")
	if got.Session == nil {
		t.Fatal("the session came back nil")
	}
	if got.Session.Program != want.Session.Program || got.Session.Args != want.Session.Args ||
		got.Session.Dir != want.Session.Dir || !slices.Equal(got.Session.Tags, want.Session.Tags) {
		t.Fatalf("the session came back as %+v, want %+v", *got.Session, *want.Session)
	}
}

// TestTheTerminalChoicesSurviveTheFile: the pointer's and the wheel's
// settings travel with the font.
func TestTheTerminalChoicesSurviveTheFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	s := Settings{Font: "Consolas", CopyOnSelect: true, RightClick: "copyOrPaste", Scrollback: 25}
	if err := SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	got := LoadSettings("en")
	if !got.CopyOnSelect || got.RightClick != "copyOrPaste" || got.Scrollback != 25 {
		t.Fatalf("got %+v", got)
	}
}
