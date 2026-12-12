// form_test.go is what saving the connection dialog does to a row it was
// opened on: the fields the form has no box for, and the tunnels it carries
// (ADR-79).
package app

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// threeTunnels is one of each kind the tunnel window makes, with the choices
// the connection dialog has no control of: a name, the proxy flag, the
// direction and the switch that keeps it from opening by itself.
func threeTunnels() []store.Forward {
	off := false
	return []store.Forward{
		{Name: "web", Listen: "127.0.0.1:8080", To: "localhost:80", Auto: &off},
		{Name: "proxy", Listen: "127.0.0.1:1080", SOCKS: true, Auto: &off},
		{Name: "home", Listen: "localhost:9000", To: "127.0.0.1:9000", Remote: true, Auto: &off},
	}
}

// tunnelLines says what each tunnel is, since a slice of structs with a
// pointer in it prints as addresses.
func tunnelLines(fs []store.Forward) string {
	var b strings.Builder
	for _, f := range fs {
		fmt.Fprintf(&b, "\n\t%q %s socks=%v remote=%v opens=%v",
			f.Name, f.Label(), f.SOCKS, f.Remote, f.Opens())
	}
	return b.String()
}

// TestAnEditKeepsEveryTunnelAsItWas: the save rebuilt each tunnel from its two
// addresses alone, which dropped the name, the proxy, the direction and the
// switch — and dropped a proxy altogether, since it names no target.
func TestAnEditKeepsEveryTunnelAsItWas(t *testing.T) {
	was := host{Name: "box", Host: "10.0.0.1", Port: 22, Protocol: "ssh", Forwards: threeTunnels()}
	a := formApp(t, tabOfProtocol(was.Protocol), formOfHost(was))
	got, ok := a.hostFromForm()
	if !ok {
		t.Fatalf("the form refused the host: %q", a.FormErr)
	}
	if !reflect.DeepEqual(got.Forwards, was.Forwards) {
		t.Fatalf("the tunnels came back as %s", tunnelLines(got.Forwards))
	}
}

// TestATunnelNobodyFilledIsDropped: a row added and left alone says nothing,
// and is not a tunnel of half an address.
func TestATunnelNobodyFilledIsDropped(t *testing.T) {
	was := host{Host: "10.0.0.1", Port: 22, Forwards: []store.Forward{
		{Listen: "", To: ""},
		{Listen: " 127.0.0.1:8080 ", To: " localhost:80 "},
	}}
	a := formApp(t, tabOfProtocol(was.Protocol), formOfHost(was))
	got, ok := a.hostFromForm()
	if !ok {
		t.Fatalf("the form refused the host: %q", a.FormErr)
	}
	want := []store.Forward{{Listen: "127.0.0.1:8080", To: "localhost:80"}}
	if !reflect.DeepEqual(got.Forwards, want) {
		t.Fatalf("the tunnels came back as %s", tunnelLines(got.Forwards))
	}
}

// TestTheFormToolKeepsEveryTunnelToo: `form.fill` is the dialog's fields as a
// script writes them, so the tunnels it takes have to keep what the dialog's
// save keeps — the name, the proxy, the direction and the switch.
func TestTheFormToolKeepsEveryTunnelToo(t *testing.T) {
	tool := findTool("form.fill")
	if tool == nil {
		t.Fatal("no form.fill tool")
	}
	a := formApp(t, ui.TabSSH, ui.Form{})
	if _, err := tool.fn(a, map[string]any{
		"host": "10.0.0.9",
		"forwards": []any{
			map[string]any{"name": "web", "listen": "127.0.0.1:8080", "to": "localhost:80", "auto": false},
			map[string]any{"name": "proxy", "listen": "127.0.0.1:1080", "socks": true},
		},
	}); err != nil {
		t.Fatalf("form.fill: %v", err)
	}
	got, ok := a.hostFromForm()
	if !ok {
		t.Fatalf("the form refused the host: %q", a.FormErr)
	}
	off := false
	want := []store.Forward{
		{Name: "web", Listen: "127.0.0.1:8080", To: "localhost:80", Auto: &off},
		{Name: "proxy", Listen: "127.0.0.1:1080", SOCKS: true},
	}
	if !reflect.DeepEqual(got.Forwards, want) {
		t.Fatalf("the tunnels came back as %s", tunnelLines(got.Forwards))
	}
}

// TestAnEditKeepsWhatTheFormHasNoBoxFor: a save replaces the whole row, so a
// field the form does not show — that the window discovered this program, that
// the machine no longer has it, the shell name an old row keeps — was wiped by
// saving anything at all. A discovered row that loses the flag is one the
// probe leaves alone for good.
func TestAnEditKeepsWhatTheFormHasNoBoxFor(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	was := host{Name: "zsh", Protocol: "shell", Command: "/usr/bin/zsh", Shell: "zsh",
		Group: "Shell", Discovered: true, Hidden: true, Admin: true}
	a := formApp(t, ui.TabShell, formOfHost(was))
	a.Hosts = []host{was}
	a.Edit = 0
	saved, ok := a.hostFromForm()
	if !ok {
		t.Fatalf("the form refused the host: %q", a.FormErr)
	}
	a.saveHost(saved)
	got := a.Hosts[0]
	if !got.Discovered || !got.Hidden || !got.Admin || got.Shell != "zsh" {
		t.Fatalf("the edit left %+v, want the discovered, hidden, elevated zsh row it was", got)
	}
	if got.Command != "/usr/bin/zsh" || got.Name != "zsh" {
		t.Fatalf("the edit lost the boxes it does show: %+v", got)
	}
}
