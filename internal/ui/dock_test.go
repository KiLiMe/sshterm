package ui

import (
	"math"
	"testing"

	"sshterm/internal/session"

	myui "github.com/egoist/mygo/ui"
)

// dockTestRoom is the room the dock's views share in the tests: a window of
// 550 less the 30 the menu bar takes.
const dockTestRoom float32 = 520

func TestADockStartsInEqualParts(t *testing.T) {
	st := &State{}
	keys := dockKeys(ViewHistory, ViewHosts)
	if got := st.dockHeights(keys, dockTestRoom); got[0] != dockTestRoom/2 || got[1] != dockTestRoom/2 {
		t.Fatalf("a dock that was never dragged lays out %v of %v", got, dockTestRoom)
	}
}

func TestADraggedDividerIsKeptAsAWeight(t *testing.T) {
	st := &State{}
	keys := dockKeys(ViewHistory, ViewHosts)
	heights := st.dockHeights(keys, dockTestRoom)
	st.resizeDockStack(keys, 0, 100, dockTestRoom, heights) // the pointer dragged it down
	got := st.dockHeights(keys, dockTestRoom)
	if got[0] < 359.9 || got[0] > 360.1 || got[1] < 159.9 || got[1] > 160.1 {
		t.Fatalf("the divider moved to %v, not 360/160", got)
	}
	// The weights say the same thing, so the next window opens this way.
	again := &State{DockWeights: st.DockWeights}
	if got := again.dockHeights(keys, dockTestRoom); got[0] < 359.9 || got[0] > 360.1 {
		t.Fatalf("the weight says %v, not 360", got[0])
	}
}

func TestAWeightFromTheSettingsDecidesTheShare(t *testing.T) {
	st := &State{DockWeights: map[string]float32{
		ViewName(ViewHistory): 3,
		ViewName(ViewHosts):   1,
	}}
	got := st.dockHeights(dockKeys(ViewHistory, ViewHosts), dockTestRoom)
	if got[0] != 390 || got[1] != 130 {
		t.Fatalf("three against one is %v of %v, not 390/130", got, dockTestRoom)
	}
}

func TestAWeightThatSaysNothingTakesAnEqualPart(t *testing.T) {
	st := &State{DockWeights: map[string]float32{
		ViewName(ViewHistory): 0,
		ViewName(ViewHosts):   -1,
		ViewName(ViewFiles):   float32(math.NaN()),
	}}
	keys := dockKeys(ViewHistory, ViewHosts, ViewFiles)
	if got := st.dockHeights(keys, dockTestRoom); got[0] < 173.3 || got[0] > 173.4 {
		t.Fatalf("three views that say nothing take %v each of %v", got, dockTestRoom)
	}
}

func TestADividerCannotGiveAViewTheWholeDock(t *testing.T) {
	st := &State{}
	keys := dockKeys(ViewHistory, ViewHosts)
	heights := st.dockHeights(keys, dockTestRoom)
	st.resizeDockStack(keys, 0, 10_000, dockTestRoom, heights)
	got := st.dockHeights(keys, dockTestRoom)
	if got[0] < dockTestRoom-dockMinPane || got[1] < dockMinPane-0.01 {
		t.Fatalf("the divider went to %v: a view keeps %v", got, dockMinPane)
	}
	for name, w := range st.DockWeights {
		if !dockWeightFits(w) {
			t.Fatalf("%s got the weight %v", name, w)
		}
	}
}

func TestADoubleClickPutsTheTwoBackToEqualParts(t *testing.T) {
	st := &State{}
	keys := dockKeys(ViewHistory, ViewHosts)
	heights := st.dockHeights(keys, dockTestRoom)
	st.resizeDockStack(keys, 0, 100, dockTestRoom, heights)
	st.resetDockStack(keys, 0, dockTestRoom, st.dockHeights(keys, dockTestRoom))
	if got := st.dockHeights(keys, dockTestRoom); got[0] != dockTestRoom/2 || got[1] != dockTestRoom/2 {
		t.Fatalf("a double click left the two at %v of %v", got, dockTestRoom)
	}
}

func TestAViewThatJoinsTheDockTakesTheWeightOfTheOthers(t *testing.T) {
	st := &State{}
	two := dockKeys(ViewHistory, ViewHosts)
	st.resizeDockStack(two, 0, 104, dockTestRoom, st.dockHeights(two, dockTestRoom)) // 70/30
	// The weights are fractions of the room now, so a third view takes the
	// average of them rather than the whole dock.
	got := st.dockHeights(dockKeys(ViewHistory, ViewHosts, ViewFiles), dockTestRoom)
	if got[0] < 242 || got[0] > 243 {
		t.Fatalf("the third view left the first at %v of %v", got[0], dockTestRoom)
	}
	if got[2] < 173.2 || got[2] > 173.4 {
		t.Fatalf("the third view took %v of %v", got[2], dockTestRoom)
	}
}

func TestTheDockMeasuresItsRoomBelowTheMenuBar(t *testing.T) {
	st := &State{WindowH: 620}
	room := float32(620 - MenuRowHeight - StatusRowHeight)
	if got := st.dockRoom("left"); got != room {
		t.Fatalf("the dock has %vpx of a 620 window, not %v", got, room)
	}
	st.WindowH = 0 // before the window has said how big it is
	if got := st.dockRoom("left"); got != 0 {
		t.Fatalf("a window with no height gives the dock %vpx", got)
	}
}

func TestTheBottomDockMeasuresTheWidthTheSidesLeave(t *testing.T) {
	st := &State{WindowW: 1000, DockLWidth: 240, DockRWidth: 300}
	if got := st.dockRoom("bottom"); got != 1000 {
		t.Fatalf("a window with no side dock gives the bottom dock %vpx", got)
	}
	st.DockLeft, st.DockRight = panes(ViewHosts), panes(ViewSessions)
	want := float32(1000 - (240 + dockHandle) - (300 + dockHandle))
	if got := st.dockRoom("bottom"); got != want {
		t.Fatalf("the bottom dock has %vpx with both sides up, not %v", got, want)
	}
}

func TestThePointerDragsTheDividerBetweenTwoPanels(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	st.DockRight = panes(ViewHistory, ViewHosts)
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 1000, 620)
	tt.Frame()
	heights := st.dockHeights(st.paneKeys("right"), st.dockRoom("right"))
	y := MenuRowHeight + heights[0] + 2
	tt.Press(840, y)
	tt.Move(840, y+60)
	tt.Frame()
	tt.Release(840, y+60)
	tt.Frame()
	if got := st.dockHeights(st.paneKeys("right"), st.dockRoom("right"))[0]; got < heights[0]+59 || got > heights[0]+61 {
		t.Fatalf("the divider moved the first panel to %vpx, not %v", got, heights[0]+60)
	}
	// A double click puts the two back to equal parts.
	y = MenuRowHeight + st.dockHeights(st.paneKeys("right"), st.dockRoom("right"))[0] + 2
	tt.ClickAt(840, y)
	tt.ClickAt(840, y)
	tt.Frame()
	room := st.dockRoom("right")
	if got := st.dockHeights(st.paneKeys("right"), room)[0]; got != room/2 {
		t.Fatalf("a double click left the panels at %vpx of %v", got, room)
	}
}
