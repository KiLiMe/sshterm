package app

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/ui"
)

// TestAnAddressTakesWhatSshTakes: the host box reads what ssh reads on a
// command line, and refuses what would otherwise reach the resolver as a
// name no database knows.
func TestAnAddressTakesWhatSshTakes(t *testing.T) {
	cases := []struct {
		in   string
		want address
		fail string
	}{
		{in: "frp.example", want: address{Host: "frp.example"}},
		{in: " user@frp.example ", want: address{User: "user", Host: "frp.example"}},
		{in: "frp.example:27839", want: address{Host: "frp.example", Port: 27839}},
		{in: "user@frp.example:27839", want: address{User: "user", Host: "frp.example", Port: 27839}},
		{in: "user@[::1]:2222", want: address{User: "user", Host: "::1", Port: 2222}},
		{in: "[::1]", want: address{Host: "::1"}},
		{in: "::1", want: address{Host: "::1"}},

		{in: "", fail: "Host is required."},
		{in: "user@", fail: "Host is required."},
		{in: "@host", fail: "An address is user@host: one @, with a name on both sides."},
		{in: "a@b@c", fail: "An address is user@host: one @, with a name on both sides."},
		{in: "host:abc", fail: "Port must be a number from 1 to 65535."},
		{in: "host:0", fail: "Port must be a number from 1 to 65535."},
		{in: "host:70000", fail: "Port must be a number from 1 to 65535."},
		{in: "[::1", fail: "A bracketed host closes its bracket, as [::1]:22."},
		{in: "[::1]x", fail: "A bracketed host takes the port after it, as [::1]:22."},
	}
	for _, c := range cases {
		got, err := parseAddress(c.in)
		if c.fail != "" {
			if err == nil || err.Error() != c.fail {
				t.Errorf("parseAddress(%q) = %+v, %v; want the error %q", c.in, got, err, c.fail)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseAddress(%q): %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseAddress(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
}

// TestTheAddressAndItsBoxesHaveToAgree: a part both the address and a box
// name is settled when they say the same thing, and is a complaint when they
// do not — the tool has no field to point at, so it gets the sentence.
func TestTheAddressAndItsBoxesHaveToAgree(t *testing.T) {
	cases := []struct {
		addr address
		user string
		port int
		want address
	}{
		{address{Host: "h"}, "user", 0, address{User: "user", Host: "h"}},
		{address{User: "user", Host: "h"}, "user", 0, address{User: "user", Host: "h"}},
		{address{Host: "h"}, "", 2222, address{Host: "h", Port: 2222}},
		{address{Host: "h", Port: 2222}, "", 2222, address{Host: "h", Port: 2222}},
	}
	for _, c := range cases {
		got, err := mergeAddress(c.addr, c.user, c.port)
		if err != nil {
			t.Errorf("mergeAddress(%+v, %q, %d): %v", c.addr, c.user, c.port, err)
			continue
		}
		if got != c.want {
			t.Errorf("mergeAddress(%+v, %q, %d) = %+v, want %+v", c.addr, c.user, c.port, got, c.want)
		}
	}
	if _, err := mergeAddress(address{User: "user", Host: "h"}, "root", 0); err == nil ||
		err.Error() != "the address names user, the user is root: keep one" {
		t.Fatalf("two users: %v", err)
	}
	if _, err := mergeAddress(address{Host: "h", Port: 22}, "", 2222); err == nil ||
		err.Error() != "the address names port 22, the port is 2222: keep one" {
		t.Fatalf("two ports: %v", err)
	}
}

// TestAHostSavedBeforeFillsItsBoxes: a row saved before the form had a box for
// each part has the whole address in the host box, and comes back as the three
// parts — the dialer is handed a name with no user stuck to it.
func TestAHostSavedBeforeFillsItsBoxes(t *testing.T) {
	// The file the user already has: the whole address in the host box, no
	// user, no port. Dialing it looked up `user@frp.example` as a name.
	got := healed(host{Host: "user@frp.example", Port: 27839, Protocol: "ssh"})
	if got.Host != "frp.example" || got.User != "user" || got.Port != 27839 {
		t.Fatalf("healed = %+v", got)
	}
	// What the dialer is handed, since that is where the name went out with
	// the user still stuck to it.
	if where := sshConfigOf(got, "", false).addr(); where != "frp.example:27839" {
		t.Fatalf("the healed host dials %q", where)
	}
	// What the file already says wins: there is nobody to ask about a
	// disagreement, and a row that refused to open would be worse.
	got = healed(host{Host: "user@frp.example", User: "root", Port: 2222})
	if got.Host != "frp.example" || got.User != "root" || got.Port != 2222 {
		t.Fatalf("healed with both boxes filled = %+v", got)
	}
	// Nothing to heal: a clean host, and the entries that are not addresses.
	clean := host{User: "user", Host: "frp.example", Port: 27839}
	if got := healed(clean); got.Host != "frp.example" || got.User != "user" || got.Port != 27839 {
		t.Fatalf("a clean host came back as %+v", got)
	}
	if got := healed(host{Protocol: "shell"}); got.Host != "" || got.Protocol != "shell" {
		t.Fatalf("a shell came back as %+v", got)
	}
	if got := healed(host{Host: "a@b@c"}); got.Host != "a@b@c" {
		t.Fatalf("a name that is not an address came back as %+v", got)
	}
}

// TestTheFormSplitsAPastedAddress: the whole point — a line copied out of a
// shell goes into one box and the user and the port come out beside it.
func TestTheFormSplitsAPastedAddress(t *testing.T) {
	a := formApp(t, ui.TabSSH, ui.Form{Host: "user@frp.example:27839"})
	h, ok := a.hostFromForm()
	if !ok {
		t.Fatalf("the form refused the address: %q", a.FormErr)
	}
	if h.Host != "frp.example" || h.User != "user" || h.Port != 27839 {
		t.Fatalf("the form saved %q@%q:%d", h.User, h.Host, h.Port)
	}
}

// TestTheFormTakesTheBoxesAsTheyAre: the separate fields still work alone,
// and an address that names nothing extra leaves them as typed.
func TestTheFormTakesTheBoxesAsTheyAre(t *testing.T) {
	a := formApp(t, ui.TabSSH, ui.Form{Host: "frp.example", User: "user", Port: "27839"})
	h, ok := a.hostFromForm()
	if !ok {
		t.Fatalf("the form refused the boxes: %q", a.FormErr)
	}
	if h.Host != "frp.example" || h.User != "user" || h.Port != 27839 {
		t.Fatalf("the form saved %q@%q:%d", h.User, h.Host, h.Port)
	}
}

// TestTheFormRefusesTwoAnswers: the address says user and the user box says
// root: the complaint lands on the address box, where the second answer was
// pasted.
func TestTheFormRefusesTwoAnswers(t *testing.T) {
	cases := []struct {
		tab      int
		form     ui.Form
		want, on string
	}{
		{ui.TabSSH, ui.Form{Host: "user@frp.example", User: "root"},
			"The address names user, the user is root: keep one.", "host"},
		{ui.TabSSH, ui.Form{Host: "frp.example:22", Port: "2222"},
			"The address names port 22, the port is 2222: keep one.", "host"},
		{ui.TabSSH, ui.Form{Host: "frp.example:abc"},
			"Port must be a number from 1 to 65535.", "host"},
		{ui.TabTelnet, ui.Form{Host: "user@frp.example"},
			"Only an SSH session has a user: leave the @ out of the address.", "host"},
	}
	for _, c := range cases {
		a := formApp(t, c.tab, c.form)
		if _, ok := a.hostFromForm(); ok {
			t.Fatalf("%+v was taken", c.form)
		}
		if a.FormErr != c.want || a.FormErrOn != c.on {
			t.Fatalf("%+v complained %q on %q, want %q on %q", c.form, a.FormErr, a.FormErrOn, c.want, c.on)
		}
	}
}

// formApp is the window a form without a window looks like: the page, and
// the fields as typed, with the complaints in English.
func formApp(t *testing.T, tab int, form ui.Form) *App {
	t.Helper()
	was := i18n.Lang()
	i18n.Set("en")
	t.Cleanup(func() { i18n.Set(was) })
	return &App{State: &ui.State{NewTab: tab, Form: form}}
}
