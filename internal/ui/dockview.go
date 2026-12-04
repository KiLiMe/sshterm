package ui

// dockview.go: the dock column and the arithmetic on sizes.
// It measures how wide a dock is, splits its height between the views stacked in
// it, and answers the pointer drags that change both (dockStack, dockSplitter,
// dockRoom, dockHeights, resizeDockStack, resetDockStack, dockWeightFits,
// setDockWeight). view.go reaches it through docksAndBody and dockHandle; nothing
// here draws a session, and nothing here reads a tag or a host.
// Go compiles the whole package at once, so there is no "load this only when a
// dock exists": the boundary that saves context is the file. Changing how a dock
// is measured needs this file and the numbers in dockwidth.go, nothing else.

import (
	"math"
	"strconv"

	myui "github.com/egoist/mygo/ui"
)

// dockColumn is one side of the window: the panes stacked in it, top first,
// each taking its share of the height, and the handle that drags its width.
func (st *State) dockColumn(c *myui.Context, side string) {
	if len(st.dockPanes(side)) == 0 {
		return
	}
	if side == "right" {
		st.dockHandle(c, side)
		st.dockStack(c, side)
		return
	}
	st.dockStack(c, side)
	st.dockHandle(c, side)
}

// dockLayout is what the panes of a dock share this frame: the room they
// divide, the keys their weights are kept under, and what each of them already
// takes of it. It is built once, so that a splitter drags the numbers its
// boxes were laid out with instead of asking the window for them again.
type dockLayout struct {
	side    string
	across  bool
	keys    []string
	room    float32
	heights []float32
}

// dockStack is the dock of one side: its panes one above the other, each as
// tall as its weight says, parted by a handle the pointer drags to give one of
// them more room and the one under it less (ADR-19). The bottom dock lies the
// other way round: its panes stand side by side, and a weight is a share of
// the width (ADR-35).
func (st *State) dockStack(c *myui.Context, side string) {
	panes := st.dockPanes(side)
	if len(panes) == 0 {
		return
	}
	t := c.Theme()
	across := side == "bottom"
	var b myui.Element
	if across {
		// The line that parts the dock from the page is on the side the
		// page is: above it.
		b = myui.Row(c).Height(st.dockHeight()).FillWidth().Shrink(0).
			Background(t.Surface).BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	} else {
		border := [4]float32{0, 1, 0, 0}
		if side == "right" {
			border = [4]float32{0, 0, 0, 1}
		}
		left, right := st.sideDockWidths()
		width := left
		if side == "right" {
			width = right
		}
		b = myui.Column(c).Width(width).FillHeight().Shrink(0).
			Background(t.Surface).BorderWidth(border[0], border[1], border[2], border[3]).BorderColor(t.Border)
	}
	b.Key("dock-" + side)
	b.Children(func() {
		l := dockLayout{side: side, across: across, room: st.dockRoom(side), keys: st.paneKeys(side)}
		l.heights = st.dockHeights(l.keys, l.room)
		for i := range panes {
			i := i
			// One key per pane, and only one: a key laid on twice would
			// be two elements sharing one state.
			var box myui.Element
			if across {
				// A Row centers its children vertically (mygo's Row), so
				// the box of a pane beside another has to say it takes
				// the dock's height: without it the tabs and the body
				// float in the middle of the dock, a band of bare
				// surface above them.
				box = myui.Row(c).MinWidth(dockMinPane).FillHeight()
			} else {
				box = myui.Column(c).MinHeight(dockMinPane)
			}
			if i == len(panes)-1 {
				// The last one takes what the others left, so rounding
				// cannot leave a line of bare dock after it.
				box = box.Grow(1)
			} else if across {
				box = box.Shrink(0).Width(l.heights[i])
			} else {
				box = box.Shrink(0).Height(l.heights[i])
			}
			box.Key("dock-pane-" + side + "-" + strconv.Itoa(i)).Children(func() { st.pane(c, side, i) })
			if i < len(panes)-1 {
				st.dockSplitter(c, l, i)
			}
		}
	})
}

// dockSplitter is the handle between two panes of a dock: it is 5px across so
// that the pointer can find it, and shows the 1px line the two panes part on.
// Dragging it gives the pane before the room the one after it loses, a double
// click puts the two back to equal parts, and what is left is written to the
// weights once the pointer lets go.
func (st *State) dockSplitter(c *myui.Context, l dockLayout, at int) {
	t := c.Theme()
	across := l.across
	// One element, built for the dock it parts: a box made beside this one
	// would be a second child of the same parent with the same key.
	var h myui.Element
	if across {
		h = myui.Row(c).Padding(0, 2).Width(dockSplitter).FillHeight().Shrink(0).
			Cursor(myui.CursorResizeEW)
	} else {
		h = myui.Column(c).Padding(2, 0).Height(dockSplitter).FillWidth().Shrink(0).
			Cursor(myui.CursorResizeNS)
	}
	h = h.Key("dock-splitter-" + l.side + "-" + strconv.Itoa(at))
	h.Children(func() {
		// The line is only a line: the pointer belongs to the handle.
		var line myui.Element
		if across {
			line = myui.Box(c).Width(1).FillHeight()
		} else {
			line = myui.Box(c).Height(1).FillWidth()
		}
		line.Background(t.Border).PassThrough()
	})
	if dx, dy, held := h.Dragged(); held {
		moved := dy
		if across {
			moved = dx
		}
		if moved != 0 {
			st.resizeDockStack(l.keys, at, moved, l.room, l.heights)
		}
	}
	if _, _, done := h.DragEnded(); done {
		st.Act.RememberUI()
	}
	if h.DoubleClicked() {
		st.resetDockStack(l.keys, at, l.room, l.heights)
		st.Act.RememberUI()
	}
}

// dockRoom is the room the dock's panes share: the window less the menu bar
// (internal/ui/chrome.go:23) and the status bar (internal/ui/statusbar.go:20)
// for a side, and the width the two sides leave for the dock under the page.
func (st *State) dockRoom(side string) float32 {
	if side != "bottom" {
		return max(st.WindowH-MenuRowHeight-StatusRowHeight, 0)
	}
	left, right := st.sideDockWidths()
	room := st.WindowW - left - right
	for _, side := range []string{"left", "right"} {
		if st.dockShown(side) {
			room -= dockHandle
		}
	}
	return max(room, 0)
}

// dockHeights is the height each of keys takes out of the room, as its weight
// against the weights of the rest. A pane without a weight takes the average of
// the ones that have one, so that joining a dock whose weights are fractions of
// the room (which a drag writes) does not take the whole of it.
func (st *State) dockHeights(keys []string, room float32) []float32 {
	heights := make([]float32, len(keys))
	if len(keys) == 0 {
		return heights
	}
	weights := make([]float32, len(keys))
	total, known := float32(0), 0
	for i, k := range keys {
		if w, ok := st.DockWeights[k]; ok && dockWeightFits(w) {
			weights[i], total, known = w, total+w, known+1
		}
	}
	fill := float32(1)
	if known > 0 {
		fill = total / float32(known)
	}
	for i := range weights {
		if weights[i] == 0 {
			weights[i], total = fill, total+fill
		}
	}
	for i := range heights {
		heights[i] = weights[i] / total * room
	}
	return heights
}

// resizeDockStack moves the parting between the views at at and at+1 by dy: the
// one above grows, the one under it shrinks, and neither goes under the least a
// view can be. Every height becomes a fraction of the room, so the next frame
// lays out the same pixels and the next start opens the same way.
func (st *State) resizeDockStack(keys []string, at int, dy, room float32, heights []float32) {
	if at+1 >= len(keys) || room <= 0 {
		return
	}
	top, bottom := heights[at], heights[at+1]
	dy = min(max(dy, dockMinPane-top), bottom-dockMinPane)
	if dy == 0 {
		return
	}
	for i, k := range keys {
		switch i {
		case at:
			st.setDockWeight(k, (top+dy)/room)
		case at + 1:
			st.setDockWeight(k, (bottom-dy)/room)
		default:
			st.setDockWeight(k, heights[i]/room)
		}
	}
}

// resetDockStack puts the views at at and at+1 back to equal parts of the room
// they had between them.
func (st *State) resetDockStack(keys []string, at int, room float32, heights []float32) {
	if at+1 >= len(keys) || room <= 0 {
		return
	}
	even := (heights[at] + heights[at+1]) / 2
	for i, k := range keys {
		switch i {
		case at, at + 1:
			st.setDockWeight(k, even/room)
		default:
			st.setDockWeight(k, heights[i]/room)
		}
	}
}

// dockWeightFits says whether a weight can be used: a settings file that says
// nothing useful (zero, negative, infinite, not a number) falls back to the
// average of the others.
func dockWeightFits(w float32) bool {
	return w > 0 && !math.IsInf(float64(w), 0) && !math.IsNaN(float64(w))
}

func (st *State) setDockWeight(key string, w float32) {
	if st.DockWeights == nil {
		st.DockWeights = map[string]float32{}
	}
	st.DockWeights[key] = w
}

// dockSplitter is the height of the handle between two views, and dockMinPane
// the least room a view keeps: NyaTerm's PANEL_STACK_MIN_HEIGHT, and the least
// a panel asks for itself (internal/ui/panel.go:38).
const (
	dockSplitter = 5
	dockMinPane  = 48
)

// dockHandle is the 5px strip the pointer drags to make a dock wider or
// narrower, and double clicks to put back the size it starts at. The one under
// the page is dragged up and down, and it grows the dock as the pointer goes
// up.
func (st *State) dockHandle(c *myui.Context, side string) {
	var h myui.Element
	if side == "bottom" {
		h = myui.Box(c).Key("dock-handle-" + side).Height(dockHandle).FillWidth().Shrink(0).
			Cursor(myui.CursorResizeNS)
	} else {
		h = myui.Box(c).Key("dock-handle-" + side).Width(dockHandle).FillHeight().Shrink(0).
			Cursor(myui.CursorResizeEW)
	}
	dx, dy, held := h.Dragged()
	moved := dx
	switch side {
	case "right":
		moved = -dx
	case "bottom":
		moved = -dy
	}
	if held && moved != 0 {
		st.Act.ResizeDock(side, moved)
	}
	// The size is the settings' once the pointer lets go, not once per
	// frame of the drag.
	if _, _, done := h.DragEnded(); done {
		st.Act.RememberUI()
	}
	if h.DoubleClicked() {
		st.Act.ResetDock(side)
	}
}
