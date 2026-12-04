package app

import (
	"slices"
	"testing"
)

func TestAlgorithmList(t *testing.T) {
	got := algorithmList("  aes128-gcm@openssh.com , , chacha20-poly1305@openssh.com  ")
	want := []string{"aes128-gcm@openssh.com", "chacha20-poly1305@openssh.com"}
	if !slices.Equal(got, want) {
		t.Fatalf("algorithmList = %v, want %v", got, want)
	}
	if len(algorithmList(" , ")) != 0 {
		t.Fatal("blank algorithmList should return empty slice")
	}
}

func TestCheckAlgorithms(t *testing.T) {
	if err := checkAlgorithms(nil, nil, nil, nil); err != nil {
		t.Fatalf("empty algorithms should succeed, got %v", err)
	}
	if err := checkAlgorithms([]string{"no-such-kex"}, nil, nil, nil); err == nil {
		t.Fatal("unknown key exchange algorithm should fail")
	}
	if err := checkAlgorithms(nil, []string{"no-such-cipher"}, nil, nil); err == nil {
		t.Fatal("unknown cipher algorithm should fail")
	}
}

// fakeSettings is a ~/.ssh/config holding one host, for the tests that need
// the file to say something without a file in the way.
type fakeSettings map[string]map[string][]string

func (f fakeSettings) Get(alias, key string) string {
	if vs := f[alias][key]; len(vs) > 0 {
		return vs[0]
	}
	return ""
}

func (f fakeSettings) GetAll(alias, key string) []string { return f[alias][key] }

func (f fakeSettings) Default(string) string { return "" }

// TestDialingAHostNamedInSSHConfigResolvesIt: the form may name a Host alias,
// and what ssh would do with that name — the real address, the port, the user,
// the key — is what every way into the host dials. A tunnel's link goes through
// the same door, or it would dial a name that does not resolve.
func TestDialingAHostNamedInSSHConfigResolvesIt(t *testing.T) {
	was := sshFile
	sshFile = fakeSettings{"workstation": {
		"HostName":     {"10.1.2.3"},
		"User":         {"user"},
		"Port":         {"2222"},
		"IdentityFile": {"~/.ssh/id_test"},
	}}
	t.Cleanup(func() { sshFile = was })

	got := dialConfig(config{Host: "workstation"})
	if got.Host != "10.1.2.3" || got.Port != 2222 || got.User != "user" {
		t.Fatalf("dialConfig gave %s:%d as %q, want the alias resolved", got.Host, got.Port, got.User)
	}
	if got.Key == "" {
		t.Fatal("the alias's IdentityFile was not taken")
	}
	// What the form already said wins over the file, as ssh does it.
	got = dialConfig(config{Host: "workstation", Port: 2200, User: "other"})
	if got.Port != 2200 || got.User != "other" {
		t.Fatalf("the form's port and user were overwritten: %d %q", got.Port, got.User)
	}
}
