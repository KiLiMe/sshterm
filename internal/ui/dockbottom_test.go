// dockbottom_test.go is the dock under the page (ADR-35): the title bar's
// menu that shows it and puts it away, and the handle that makes it taller.
package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
)

// TestTheTitleBarTicksTheDocks: the button lists the three docks, and a click
// on one takes it away or puts it back as it was.
func TestTheTitleBarTicksTheDocks(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.DockBottom = []pane{{Views: []int{ViewHosts, ViewFiles}}, {Views: []int{ViewHistory}}}
	tt := myui.NewTester(func(c *myui.Context) { st.menuBar(c) }, 900, MenuRowHeight)
	tt.Frame()
	if err := tt.Click(i18n.T("Panes")); err != nil {
		t.Fatalf("the panes button is not on the row: %v", err)
	}
	tt.Frame()
	want := []string{i18n.T("Left pane"), i18n.T("Right pane"), i18n.T("Bottom pane")}
	items := tt.Menu()
	if len(items) != len(want) {
		t.Fatalf("the menu lists %q, want %q", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("the menu lists %q, want %q", items, want)
		}
	}
	// The bottom dock is up, so ticking it puts it away — panes, tabs and
	// all of it.
	if err := tt.ChooseMenuItem(i18n.T("Bottom pane")); err != nil {
		t.Fatalf("picking the bottom dock: %v", err)
	}
	tt.Frame()
	if got := st.Docks()["bottom"]; len(got) != 0 {
		t.Fatalf("the bottom dock still holds %v", got)
	}
	// And ticking it again brings back what was in it, not a default view.
	if err := tt.Click(i18n.T("Panes")); err != nil {
		t.Fatalf("opening the panes menu again: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(i18n.T("Bottom pane")); err != nil {
		t.Fatalf("picking the bottom dock again: %v", err)
	}
	tt.Frame()
	back := st.Docks()["bottom"]
	if len(back) != 2 || len(back[0]) != 2 || back[0][0] != "hosts" || back[1][0] != "history" {
		t.Fatalf("the bottom dock came back as %v, want the hosts and files over the history", back)
	}
}

// TestATickedDockThatWasNeverUpShowsItsOwnView: a dock the settings never
// filled takes the view it usually holds, so that ticking it shows something.
func TestATickedDockThatWasNeverUpShowsItsOwnView(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	tt := myui.NewTester(func(c *myui.Context) { st.menuBar(c) }, 900, MenuRowHeight)
	tt.Frame()
	if err := tt.Click(i18n.T("Panes")); err != nil {
		t.Fatalf("the panes button is not on the row: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(i18n.T("Bottom pane")); err != nil {
		t.Fatalf("picking the bottom dock: %v", err)
	}
	tt.Frame()
	if got := st.Docks()["bottom"]; len(got) != 1 || got[0][0] != "transfers" {
		t.Fatalf("a bottom dock that was never up holds %v, want the transfers", got)
	}
}

// TestThePointerDragsTheDockUnderThePage: the handle above the dock drags it
// taller as the pointer goes up, and the size is the settings' once the
// pointer lets go.
func TestThePointerDragsTheDockUnderThePage(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.DockBottom = panes(ViewTransfers)
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	// The handle is the 5px strip right above the dock: the window less the
	// menu row, the status row and the dock's 220, less the handle itself.
	y := float32(600-StatusRowHeight-dockBottomHeight-dockHandle) + 2
	tt.Press(450, y)
	tt.Move(450, y-60)
	tt.Frame()
	tt.Release(450, y-60)
	tt.Frame()
	if act.resizedSide != "bottom" || act.resizedBy != 60 {
		t.Fatalf("the handle asked for %q by %v, want the bottom dock by 60", act.resizedSide, act.resizedBy)
	}
	if !act.remembered {
		t.Error("letting go of the handle did not write the size to the settings")
	}
}

// TestThePointerDragsTheDividerUnderThePage: two panes under the page stand
// side by side, and the handle between them gives the one before the width
// the one after it loses — a share of the width, kept as a weight (ADR-35).
func TestThePointerDragsTheDividerUnderThePage(t *testing.T) {
	english(t)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.DockBottom = []pane{{Views: []int{ViewTransfers}}, {Views: []int{ViewHistory}}}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	room := st.dockRoom("bottom")
	widths := st.dockHeights(st.paneKeys("bottom"), room)
	x := widths[0] + 2                       // the middle of the handle, past its 2px padding
	y := float32(600) - st.dockHeight() + 40 // a line of the dock under the page
	tt.Press(x, y)
	tt.Move(x+60, y)
	tt.Frame()
	tt.Release(x+60, y)
	tt.Frame()
	if w := st.DockWeights[dockKey("bottom", 0)]; w <= 0 {
		t.Fatalf("the handle left no weight for the first pane: %v", st.DockWeights)
	}
	if !act.remembered {
		t.Error("letting go of the divider did not write the weights to the settings")
	}
}

// TestThePanesButtonSaysWhenADockIsPutAway: the button looks pressed while a
// dock waits to be brought back, so that the way back is visible.
func TestThePanesButtonSaysWhenADockIsPutAway(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New()}
	st.DockRight = panes(ViewSessions)
	if st.docksPutAway() {
		t.Fatal("the button says a dock is put away while both sides are up")
	}
	st.toggleDock("right")
	if !st.docksPutAway() {
		t.Fatal("the button does not say the right dock is put away")
	}
	st.toggleDock("right")
	if st.docksPutAway() || len(st.DockRight) != 1 {
		t.Fatalf("the right dock did not come back: %v", st.Docks())
	}
}

// TestThePaneUnderThePageFillsTheDock: the pane takes the whole of the dock.
// Laid out as an ordinary child of a row it would sit in the middle of the
// dock, as wide as its note — mygo's Row centres its children and gives them
// their content's width — and a page that kept its own height would push the
// dock's foot out of the window.
func TestThePaneUnderThePageFillsTheDock(t *testing.T) {
	english(t)
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.DockBottom = panes(ViewTransfers)
	const w, h = 1000, 620
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, w, h)
	tt.Frame()
	top := float32(h) - StatusRowHeight - st.dockHeight()

	// The line over the pane sits at the dock's top, not partway down it.
	gear, ok := tt.Find(i18n.T("Panel options"))
	if !ok {
		t.Fatal("the gear of the pane under the page is not drawn")
	}
	if gear.Y < top || gear.Y > top+8 {
		t.Fatalf("the header sits at %v, %v px into a dock that starts at %v", gear.Y, gear.Y-top, top)
	}

	// The line of counts is at its foot, inside the window: a page taller
	// than the room it was given used to push it under the window's edge.
	stat, ok := tt.Find("0 items")
	if !ok {
		t.Fatal("the line of counts is not drawn")
	}
	if stat.Y+stat.H > float32(h) {
		t.Fatalf("the line of counts runs to %v, past the window's %v", stat.Y+stat.H, h)
	}
	if stat.Y < top+st.dockHeight()/2 {
		t.Fatalf("the line of counts is at %v, not at the dock's foot (%v)", stat.Y, top+st.dockHeight())
	}

	// The header runs the dock's width, so the gear is past the middle of it.
	if gear.X+gear.W < float32(w)*0.8 {
		t.Fatalf("the header ends at %v in a dock %v wide", gear.X+gear.W, w)
	}

	// And the note of the empty view is centred in the pane, not in its own
	// width at the left of it.
	note, ok := tt.Find(i18n.T("No transfers yet"))
	if !ok {
		t.Fatal("the note of the empty view is not drawn")
	}
	if mid := note.X + note.W/2; mid < float32(w)*0.4 || mid > float32(w)*0.6 {
		t.Fatalf("the note is centred at %v in a window %v wide", mid, w)
	}
}
