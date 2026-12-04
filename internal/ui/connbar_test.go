package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// bannerActions is what the banner's buttons ask for: the tab to dial again,
// and the work they queue, which runs at once here.
type bannerActions struct {
	idle
	reconnected [2]int
}

func (b *bannerActions) ReconnectTab(pi, ti int) { b.reconnected = [2]int{pi, ti} }

// TestTheBannerSaysWhyTheSessionEnded: the reason, the way back to the host,
// the details and the cross that puts the banner away.
func TestTheBannerSaysWhyTheSessionEnded(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	s := &session.Session{Host: store.Host{Name: "web01", Host: "10.0.0.1"}}
	s.EndWith("dial tcp 10.0.0.1:22: connectex: No connection could be made")
	act := &bannerActions{}
	st := &State{Act: act, Tabs: session.New()}
	st.Tabs.AddTo("", s)
	tt := myui.NewTester(func(c *myui.Context) { st.connBar(c, 0, 0) }, 800, connBarHeight)
	tt.Frame()
	if !tt.HasText(i18n.T("The session is closed")) {
		t.Fatalf("the banner says %v", tt.Texts())
	}
	if !tt.HasText("connectex") {
		t.Fatalf("the banner drops the reason: %v", tt.Texts())
	}
	if err := tt.Click(i18n.T("Reconnect")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if act.reconnected != [2]int{0, 0} {
		t.Fatalf("reconnect asked for tab %v", act.reconnected)
	}
	if err := tt.Click(i18n.T("Put the banner away")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.EndingShown() {
		t.Fatal("the cross did not put the banner away")
	}
}

// TestTheDetailsListEveryEnding: the card behind the details shows all the
// reasons, the time of each, and Done closes it.
func TestTheDetailsListEveryEnding(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	s := &session.Session{Host: store.Host{Name: "web01", Host: "10.0.0.1"}}
	s.EndWith("first drop")
	s.EndWith("second drop")
	act := &bannerActions{}
	st := &State{Act: act, Tabs: session.New()}
	st.Tabs.AddTo("", s)
	st.openEndings(s)
	if !st.EndingsOpen {
		t.Fatal("the details did not open")
	}
	tt := myui.NewTester(func(c *myui.Context) { st.endingsDialog(c) }, 720, 480)
	tt.Frame()
	for _, why := range []string{"first drop", "second drop"} {
		if !tt.HasText(why) {
			t.Fatalf("the details leave out %q: %v", why, tt.Texts())
		}
	}
	if err := tt.Click(i18n.T("Done")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.EndingsOpen {
		t.Fatal("Done left the card up")
	}
}
