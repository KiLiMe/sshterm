package ui

import (
	"testing"

	"sshterm/internal/i18n"

	myui "github.com/egoist/mygo/ui"
)

// TestAWindowCannotForgetThatABarCloses: every window of the app's own is drawn
// through formWindow, so the bar and the Escape key come from one place. A
// window written by hand could forget one of them — 新建连接 had no Escape while
// each window wired its own — and this is what says it cannot any more.
func TestAWindowCannotForgetThatABarCloses(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &pageActions{}
	st := &State{Act: act}
	tt := myui.NewTester(func(c *myui.Context) {
		st.formWindow(c, "A window", func() { st.Act.CloseSurface(SurfaceAbout) }, func() {
			myui.Text(c, "the body")
		})
	}, 400, 300)

	for _, want := range []string{"A window", "the body"} {
		if !tt.HasText(want) {
			t.Fatalf("the window does not say %q: %q", want, tt.Texts())
		}
	}

	// The ✕ of the bar, then the Escape key: both ask for the same close.
	tt.Click("Close")
	tt.Frame()
	if len(act.closed) != 1 || act.closed[0] != SurfaceAbout {
		t.Fatalf("the ✕ asked to close %v, want [SurfaceAbout]", act.closed)
	}
	tt.Key(0, myui.KeyEscape)
	tt.Frame()
	if len(act.closed) != 2 || act.closed[1] != SurfaceAbout {
		t.Fatalf("Escape asked to close %v, want [SurfaceAbout SurfaceAbout]", act.closed)
	}
}
