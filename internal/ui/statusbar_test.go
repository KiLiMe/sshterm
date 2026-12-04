package ui

import (
	"fmt"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// sizedTerm is a terminal of a known size: the status bar reads the screen it
// draws, and nothing else of it.
type sizedTerm struct{ cols, rows int }

func (f *sizedTerm) Send([]byte)       {}
func (f *sizedTerm) Text() string      { return "" }
func (f *sizedTerm) ClearScreen() bool { return true }
func (f *sizedTerm) Size() (int, int)  { return f.cols, f.rows }
func (f *sizedTerm) Title() string     { return "" }
func (f *sizedTerm) Close() error      { return nil }

func drawnSession(name string) *session.Session {
	return &session.Session{
		Host: store.Host{Name: name, Protocol: "shell", Shell: "zsh", Dir: "/home/user"},
		Term: &sizedTerm{cols: 100, rows: 30},
	}
}

// TestTheStatusBarSaysWhatTheSessionIsDoing is the line at the foot of the
// window: the state of the session in front, how it reaches its host, where
// it is, and the size of its screen — the facts WindTerm keeps in the same
// row.
func TestTheStatusBarSaysWhatTheSessionIsDoing(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(drawnSession("one"))
	tt := myui.NewTester(func(c *myui.Context) { st.statusBar(c) }, 900, StatusRowHeight)

	for _, want := range []string{
		i18n.T("Connected"),
		i18n.T("Shell"),
		"/home/user",
		"100 × 30",
		i18n.T("1 session"),
	} {
		if !tt.HasText(want) {
			t.Errorf("the bar does not say %q: %v", want, tt.Texts())
		}
	}
}

// TestTheStatusBarEmptiesWithoutASession: a window with no tab says so
// instead of keeping the last session's words, and it has no size to report.
func TestTheStatusBarEmptiesWithoutASession(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	tt := myui.NewTester(func(c *myui.Context) { st.statusBar(c) }, 900, StatusRowHeight)
	if !tt.HasText(i18n.T("No session")) {
		t.Fatalf("the empty bar does not say so: %v", tt.Texts())
	}
	for _, texts := range tt.Texts() {
		if texts == "0 × 0" {
			t.Fatalf("a window with no session reports a screen of %q", texts)
		}
	}
}

// TestTheStatusBarCountsTheSessions: the window holds tabs of several panes,
// and the count is the count of them all, singular for one.
func TestTheStatusBarCountsTheSessions(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.Tabs.Add(drawnSession("one"))
	st.Tabs.Add(drawnSession("two"))
	tt := myui.NewTester(func(c *myui.Context) { st.statusBar(c) }, 900, StatusRowHeight)
	if !tt.HasText(fmt.Sprintf(i18n.T("%d sessions"), 2)) {
		t.Fatalf("the bar does not count two sessions: %v", tt.Texts())
	}
}
