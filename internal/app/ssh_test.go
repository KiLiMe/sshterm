package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// fakeSSH answers for ~/.ssh/config, so a test does not need the file.
type fakeSSH map[string]string

func (f fakeSSH) Get(alias, key string) string { return f[alias+" "+key] }

func (f fakeSSH) GetAll(alias, key string) []string {
	if v := f[alias+" "+key]; v != "" {
		return []string{v}
	}
	return nil
}

func (f fakeSSH) Default(key string) string {
	switch key {
	case "Port":
		return "22"
	case "IdentityFile":
		return "~/.ssh/identity"
	}
	return ""
}

func withSSH(t *testing.T, f sshSettings) {
	t.Helper()
	old := sshFile
	sshFile = f
	t.Cleanup(func() { sshFile = old })
}

func TestSSHConfigReadsTheAlias(t *testing.T) {
	withSSH(t, fakeSSH{
		"web HostName":     "10.1.2.3",
		"web User":         "deploy",
		"web Port":         "2222",
		"web IdentityFile": "~/.ssh/id_web",
		"web ProxyJump":    "bastion",
	})
	cfg := sshConfig(config{Host: "web"})
	if cfg.Host != "10.1.2.3" {
		t.Fatalf("host is %q, want the HostName of the alias", cfg.Host)
	}
	if cfg.User != "deploy" || cfg.Port != 2222 {
		t.Fatalf("user %q port %d", cfg.User, cfg.Port)
	}
	home, _ := os.UserHomeDir()
	if want := filepath.Join(home, ".ssh", "id_web"); cfg.Key != want {
		t.Fatalf("key is %q, want %q", cfg.Key, want)
	}
	if cfg.Jump != "bastion" {
		t.Fatalf("jump is %q", cfg.Jump)
	}
}

func TestSSHConfigKeepsWhatIsGiven(t *testing.T) {
	withSSH(t, fakeSSH{
		"web HostName":  "10.1.2.3",
		"web User":      "deploy",
		"web Port":      "2222",
		"web ProxyJump": "bastion",
	})
	cfg := sshConfig(config{Host: "web", User: "root", Port: 2200, Key: "/keys/id", Jump: "other"})
	if cfg.User != "root" || cfg.Port != 2200 || cfg.Key != "/keys/id" || cfg.Jump != "other" {
		t.Fatalf("what was given was overwritten: %+v", cfg)
	}
	if cfg.Host != "10.1.2.3" {
		t.Fatalf("the alias was not resolved: %q", cfg.Host)
	}
}

func TestSSHConfigSkipsTheDefaultKey(t *testing.T) {
	withSSH(t, fakeSSH{"web IdentityFile": "~/.ssh/identity"})
	if cfg := sshConfig(config{Host: "web"}); cfg.Key != "" {
		t.Fatalf("key is %q, want none", cfg.Key)
	}
}

func TestSSHConfigProxyJumpNone(t *testing.T) {
	withSSH(t, fakeSSH{"web ProxyJump": "none"})
	if cfg := sshConfig(config{Host: "web"}); cfg.Jump != "" {
		t.Fatalf("jump is %q, want none", cfg.Jump)
	}
}

func TestSSHConfigWithoutAHost(t *testing.T) {
	withSSH(t, fakeSSH{" HostName": "elsewhere"})
	cfg := sshConfig(config{})
	if cfg.Host != "" {
		t.Fatalf("host is %q, want it left empty", cfg.Host)
	}
}

func TestSSHConfigSelfAlias(t *testing.T) {
	// A Host block that names the host as its own HostName is not an alias.
	withSSH(t, fakeSSH{"web HostName": "web"})
	if cfg := sshConfig(config{Host: "web"}); cfg.Host != "web" {
		t.Fatalf("host is %q", cfg.Host)
	}
}

func TestJumpHost(t *testing.T) {
	cases := []struct {
		spec string
		want config
	}{
		{"bastion", config{Host: "bastion"}},
		{"user@bastion", config{User: "user", Host: "bastion"}},
		{"bastion:2222", config{Host: "bastion", Port: 2222}},
		{"user@bastion:2222", config{User: "user", Host: "bastion", Port: 2222}},
		{"[::1]:22", config{Host: "::1", Port: 22}},
	}
	for _, c := range cases {
		if got := jumpHost(c.spec); got != c.want {
			t.Errorf("jumpHost(%q) = %+v, want %+v", c.spec, got, c.want)
		}
	}
}

func TestExpandTokens(t *testing.T) {
	home, _ := os.UserHomeDir()
	cases := []struct{ in, host, want string }{
		{"%d/.ssh/id", "box", home + "/.ssh/id"},
		{"%h.local", "box", "box.local"},
		{"100%%", "box", "100%"},
		{"/keys/id", "box", "/keys/id"},
	}
	for _, c := range cases {
		if got := expandTokens(c.in, c.host); got != c.want {
			t.Errorf("expandTokens(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestWantsPassword(t *testing.T) {
	cases := []struct {
		err  string
		want bool
	}{
		{"ssh: handshake failed: ssh: unable to authenticate, attempted methods [none publickey]", true},
		{"ssh: no credentials for the host", true},
		{"dial tcp 10.0.0.1:22: i/o timeout", false},
	}
	for _, c := range cases {
		if got := wantsPassword(errors.New(c.err)); got != c.want {
			t.Errorf("wantsPassword(%q) = %v, want %v", c.err, got, c.want)
		}
	}
}

func TestSSHConfigValueIsNotTheDefault(t *testing.T) {
	withSSH(t, fakeSSH{"web Port": "22"})
	// Port 22 is what the package says when the file names none, so the
	// form's own default still applies.
	if got := sshValue("web", "Port"); got != "" {
		t.Fatalf("sshValue gave %q, want it treated as unset", got)
	}
	if got := sshValue("web", "User"); got != "" {
		t.Fatalf("sshValue gave %q for a setting the file does not have", got)
	}
}

// TestThePTYTakesTheHostsTerm: what the dialog's Terminal page says is what
// the server is told, and the window's own name when it says nothing.
func TestThePTYTakesTheHostsTerm(t *testing.T) {
	if got := ptyTerm(""); got != "xterm-256color" {
		t.Fatalf("an empty TERM became %q", got)
	}
	if got := ptyTerm("  screen-256color "); got != "screen-256color" {
		t.Fatalf("the host's TERM was not kept: %q", got)
	}
}
