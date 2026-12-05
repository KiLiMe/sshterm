package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"
)

// pageActions is the card's button, watched: the interface asks the app to
// open the project's page, and cannot see for itself whether a browser came
// up, so the call is what a test can hold.
type pageActions struct {
	idle
	opened int
	closed []Surface
}

func (a *pageActions) OpenProjectPage() { a.opened++ }

// CloseSurface is the ✕ in the bar and the Done button: the card is drawn in a
// window it cannot close, so it asks the app to (ADR-67).
func (a *pageActions) CloseSurface(s Surface) { a.closed = append(a.closed, s) }

// TestTheCardSaysWhatTheBuildIs: the version, the commit, what it was built
// against and where it keeps its files all come from the app, so the card is
// only as right as what it is handed.
func TestTheCardSaysWhatTheBuildIs(t *testing.T) {
	act := &pageActions{}
	st := &State{Act: act}
	st.About = &About{
		Version:  "0.1.0",
		Revision: "1740a9f",
		Mygo:     "0.8.3",
		Go:       "go1.25.1",
		Platform: "windows/amd64",
		Terminal: "系统自带的 ConPTY",
		Portable: true,
		Settings: `C:\Users\me\AppData\Roaming\sshterm\settings.json`,
		Logs:     `C:\Users\me\AppData\Roaming\sshterm\logs`,
		Project:  "github.com/KiLiMe/sshterm",
	}
	tt := myui.NewTester(func(c *myui.Context) { aboutCard(c, st) }, 720, 540)
	for _, want := range []string{
		"v0.1.0",
		"1740a9f",
		"0.8.3",
		"go1.25.1 windows/amd64",
		"系统自带的 ConPTY",
		T("Portable"),
		`C:\Users\me\AppData\Roaming\sshterm\settings.json`,
		`C:\Users\me\AppData\Roaming\sshterm\logs`,
		"github.com/KiLiMe/sshterm",
	} {
		if !tt.HasText(want) {
			t.Fatalf("the card does not name %q, texts were %q", want, tt.Texts())
		}
	}
}

// TestACopyWithoutDataBesideItSaysInstalled: the same card on a copy that
// keeps its files in the user's configuration directory.
func TestACopyWithoutDataBesideItSaysInstalled(t *testing.T) {
	st := &State{Act: &pageActions{}}
	st.About = &About{Version: "0.1.0"}
	tt := myui.NewTester(func(c *myui.Context) { aboutCard(c, st) }, 720, 540)
	if !tt.HasText(T("Installed")) {
		t.Fatalf("the card does not say how it runs, texts were %q", tt.Texts())
	}
	if tt.HasText(T("Portable")) {
		t.Fatalf("a copy without a data directory calls itself portable, texts were %q", tt.Texts())
	}
}

// TestABuildWithoutACommitLeavesThoseLinesOut: a binary built outside a
// checkout has no commit to name, and a window that keeps no logs has no
// folder to point at. A line saying "" is worse than no line.
func TestABuildWithoutACommitLeavesThoseLinesOut(t *testing.T) {
	st := &State{Act: &pageActions{}}
	st.About = &About{Version: "0.1.0", Terminal: "系统自带的 ConPTY"}
	tt := myui.NewTester(func(c *myui.Context) { aboutCard(c, st) }, 720, 540)
	if tt.HasText(T("Commit")) || tt.HasText(T("Session logs")) {
		t.Fatalf("the card names a line it has no value for, texts were %q", tt.Texts())
	}
	if !tt.HasText(T("License")) {
		t.Fatalf("the card keeps the lines it does have: %q", tt.Texts())
	}
}

// TestTheProjectButtonAsksTheAppOnce: opening a page is the app's work, and
// the card has to hand it over rather than draw a link.
func TestTheProjectButtonAsksTheAppOnce(t *testing.T) {
	act := &pageActions{}
	st := &State{Act: act}
	st.About = &About{Version: "0.1.0", Project: "github.com/KiLiMe/sshterm"}
	tt := myui.NewTester(func(c *myui.Context) { aboutCard(c, st) }, 720, 540)
	tt.Click(T("Open the project page"))
	tt.Frame()
	if act.opened != 1 {
		t.Fatalf("the project's page was asked for %d times, want 1", act.opened)
	}
}

// TestTheCardSaysWhyThePageDidNotOpen: the app writes the reason where the
// card draws it, since a silent button is a button that is clicked again.
func TestTheCardSaysWhyThePageDidNotOpen(t *testing.T) {
	note := "打不开项目主页：no browser is set"
	st := &State{Act: &pageActions{}}
	st.About = &About{Version: "0.1.0", Note: note}
	tt := myui.NewTester(func(c *myui.Context) { aboutCard(c, st) }, 720, 540)
	if !tt.HasText(note) {
		t.Fatalf("the card does not say why, texts were %q", tt.Texts())
	}
}

// TestDoneShutsTheCard: the card is a window of its own, so Done is the app
// closing that window, and the card can only ask (ADR-67).
func TestDoneShutsTheCard(t *testing.T) {
	act := &pageActions{}
	st := &State{Act: act}
	st.About = &About{Version: "0.1.0"}
	tt := myui.NewTester(func(c *myui.Context) { aboutCard(c, st) }, 720, 540)
	tt.Click("Done")
	tt.Frame()
	if len(act.closed) != 1 || act.closed[0] != SurfaceAbout {
		t.Fatalf("Done asked to close %v, want [SurfaceAbout]", act.closed)
	}
}

// TestTheAboutWindowClosesOnEscape: the window brings a title bar of its own
// from the desktop, ✕ included (ADR-73), so what the page draws is the card —
// and Escape is the closing it has to get right.
func TestTheAboutWindowClosesOnEscape(t *testing.T) {
	act := &pageActions{}
	st := &State{Act: act}
	st.About = &About{Version: "0.1.0"}
	tt := myui.NewTester(func(c *myui.Context) { AboutView(c, st) }, 460, 620)
	if !tt.HasText("sshterm") {
		t.Fatalf("the window has no card, texts were %q", tt.Texts())
	}
	tt.Key(0, myui.KeyEscape)
	tt.Frame()
	if len(act.closed) != 1 || act.closed[0] != SurfaceAbout {
		t.Fatalf("Escape asked to close %v, want [SurfaceAbout]", act.closed)
	}
}
