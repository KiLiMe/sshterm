package app

import (
	"errors"
	"io"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// TestEndTextSaysWhy: what the reader got is the reason, unless the far end
// simply closed, which has words of its own.
func TestEndTextSaysWhy(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	if got := endText(nil); got != i18n.T("The connection ended") {
		t.Fatalf("a quiet end is %q", got)
	}
	if got := endText(io.EOF); got != i18n.T("The connection ended") {
		t.Fatalf("an EOF is %q", got)
	}
	err := errors.New("read tcp 10.0.0.1:22: connection reset by peer")
	if got := endText(err); got != err.Error() {
		t.Fatalf("a drop is %q", got)
	}
}

// TestWhoSaysHowTheSessionEnded: an SSH session is watched for its drop, so
// its exit code would only repeat the connection; a program says so itself.
func TestWhoSaysHowTheSessionEnded(t *testing.T) {
	cases := []struct {
		name string
		h    store.Host
		want bool
	}{
		{"ssh", store.Host{Host: "10.0.0.1"}, true},
		{"local shell", store.Host{Name: "Local shell"}, false},
		{"shell host", store.Host{Host: "D:/work", Protocol: "shell"}, false},
		{"telnet", store.Host{Host: "10.0.0.2", Protocol: "telnet"}, false},
	}
	for _, c := range cases {
		if got := reportsItsOwnEnd(&session.Session{Host: c.h}); got != c.want {
			t.Errorf("%s reports its own end: %v", c.name, got)
		}
	}
}

// TestTheExitOfAReplacedTerminalIsNotTheSessions: a reconnect closes the
// terminal it replaces before the new one is built (revive), and the closed
// one's reader then reports an exit — of a terminal the tab no longer shows.
// Recording it would mark the session that just came back as ended, with the
// banner over a shell that is running: reconnecting a live local terminal
// regressed exactly that way. Until New hands the terminal over, self is nil
// and the exit is the session's own.
func TestTheExitOfAReplacedTerminalIsNotTheSessions(t *testing.T) {
	s := &session.Session{Host: store.Host{Name: "Local shell"}}
	old := &terminal.Terminal{}
	current := &terminal.Terminal{}

	if staleExit(s, nil) {
		t.Fatal("the exit of the terminal still being built was dropped")
	}
	s.Term = old
	if staleExit(s, old) {
		t.Fatal("the exit of the terminal the tab shows was dropped")
	}
	s.Term = current
	if !staleExit(s, old) {
		t.Fatal("the exit of the terminal a reconnect replaced was recorded")
	}
}

// TestOneDialAtATime: the wait that follows a dial reports a drop of its own,
// so a second dial of the same session is not started.
func TestOneDialAtATime(t *testing.T) {
	a := &App{}
	s := &session.Session{Host: store.Host{Host: "10.0.0.1"}}
	if !a.holdRedial(s) {
		t.Fatal("the first dial was turned down")
	}
	if a.holdRedial(s) {
		t.Fatal("a second dial started beside the first")
	}
	a.releaseRedial(s)
	if !a.holdRedial(s) {
		t.Fatal("the dial after the release was turned down")
	}
}

// TestAClosedTabIsNotDialed: the banner of a tab the user closed has nothing
// to dial.
func TestAClosedTabIsNotDialed(t *testing.T) {
	a := &App{}
	s := &session.Session{Host: store.Host{Host: "10.0.0.1"}}
	s.SetClosed()
	a.reconnect(s)
	a.redialMu.Lock()
	defer a.redialMu.Unlock()
	if len(a.redialing) != 0 {
		t.Fatal("a closed tab was dialed again")
	}
}

// TestADialAsksInTheTabItCameFrom: a reconnect that stopped at a password —
// or at a host key known_hosts has no record of — asks in the tab it is, so
// the answer dials that tab; a dial opening a tab of its own asks in a new
// one. A failure that is not a question asks nothing.
func TestADialAsksInTheTabItCameFrom(t *testing.T) {
	h := store.Host{Host: "10.0.0.1", User: "user", Port: 22}
	s := &session.Session{Host: h}
	noCreds := errors.New("no credentials: give a key or a password")

	if q := dialAsk(h, "10.0.0.1:22", "", s, noCreds); q == nil || q.Session != s {
		t.Fatalf("the question of a reconnect is %+v, wanted it in the tab it came from", q)
	}
	if q := dialAsk(h, "10.0.0.1:22", "", nil, noCreds); q == nil || q.Session != nil {
		t.Fatalf("a dial of its own asked in %v", q)
	}
	if q := dialAsk(h, "10.0.0.1:22", "", s, errors.New("dial tcp 10.0.0.1:22: connect: connection refused")); q != nil {
		t.Fatalf("a plain failure asked %+v", q)
	}
}

// TestTheCardGoesDownWhenItsDialIsDone: a card stays up while the password it
// took is being dialed, so the end of that dial is what takes it down — a tab
// that opened, or a failure the tab reports. A card of another host, or one
// that is not dialing, is not the dial's to close.
func TestTheCardGoesDownWhenItsDialIsDone(t *testing.T) {
	h := store.Host{Host: "10.0.0.1", User: "user", Port: 22}
	other := store.Host{Host: "10.0.0.2", User: "user", Port: 22}

	a := &App{State: &ui.State{Ask: &ui.Ask{Host: h, Addr: "10.0.0.1:22", Busy: true}}}
	a.answered(h)
	if a.Ask != nil {
		t.Fatal("the card of the dial that is done stayed up")
	}

	one := &ui.Ask{Host: other, Addr: "10.0.0.2:22", Busy: true}
	a.Ask = one
	a.answered(h)
	if a.Ask != one {
		t.Fatal("a dial of one host took down the card of another")
	}

	waiting := &ui.Ask{Host: h, Addr: "10.0.0.1:22"}
	a.Ask = waiting
	a.answered(h)
	if a.Ask != waiting {
		t.Fatal("a card that was not dialing was taken down by a dial")
	}
}
