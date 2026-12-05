package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"
)

// TestAWindowCannotForgetThatEscapeCloses: every window of the app's own is
// drawn through formWindow, so the Escape key comes from one place — 新建连接
// had no Escape while each window wired its own (ADR-67). The bar the ✕ used to
// sit in is the desktop's now (ADR-73), which leaves Escape the one closing the
// page draws, and the one thing here that can be forgotten.
func TestAWindowCannotForgetThatEscapeCloses(t *testing.T) {
	act := &pageActions{}
	st := &State{Act: act}
	tt := myui.NewTester(func(c *myui.Context) {
		st.formWindow(c, func() { st.Act.CloseSurface(SurfaceAbout) }, func() {
			myui.Text(c, "the body")
		})
	}, 400, 300)

	if !tt.HasText("the body") {
		t.Fatalf("the window does not draw its body: %q", tt.Texts())
	}
	// No title and no ✕ of its own: the window's title bar is the desktop's.
	for _, gone := range []string{"A window", T("Close")} {
		if tt.HasText(gone) {
			t.Fatalf("the window still draws %q: %q", gone, tt.Texts())
		}
	}

	tt.Key(0, myui.KeyEscape)
	tt.Frame()
	if len(act.closed) != 1 || act.closed[0] != SurfaceAbout {
		t.Fatalf("Escape asked to close %v, want [SurfaceAbout]", act.closed)
	}
}
