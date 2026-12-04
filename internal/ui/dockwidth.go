package ui

// dockwidth.go: how wide a dock is, and how far the pointer may drag it.
// The numbers NyaTerm uses for each side (dockHandle, dockLeftMin and the rest),
// the width a side starts at (dockDefault) and the limits a drag is kept inside
// (dockLimits, ClampDockWidth, ClampDockHeight).
// dockview.go reads dockWidth and dockHandle to draw the column, and the app asks
// ClampDockWidth when it loads the saved widths and when it drags one
// (internal/app/actions_config.go). A width is changed here alone.

// dockSides are the three docks of the window a column can take: the two
// sides and the one under the page.
// The width of a dock, and what the pointer may drag it to: the numbers
// NyaTerm uses, so that a window of the same size holds about as much. The
// bottom dock is a height instead, and starts at about four rows of a
// terminal.
const (
	dockHandle        = 5
	workspaceMinWidth = 240

	dockLeftWidth  = 240
	dockRightWidth = 320
	dockLeftMin    = 160
	dockLeftMax    = 720
	dockRightMin   = 200
	dockRightMax   = 720

	dockBottomHeight = 220
	dockBottomMin    = 120
	dockBottomMax    = 720
)

// dockDefault is the width a side starts at, and goes back to when the
// handle is double clicked.
func dockDefault(side string) float32 {
	switch side {
	case "right":
		return dockRightWidth
	case "bottom":
		return dockBottomHeight
	}
	return dockLeftWidth
}

// dockLimits are the narrowest and the widest a dock may be.
func dockLimits(side string) (float32, float32) {
	switch side {
	case "right":
		return dockRightMin, dockRightMax
	case "bottom":
		return dockBottomMin, dockBottomMax
	}
	return dockLeftMin, dockLeftMax
}

// dockWidth is how wide a side is now, and dockHeight how tall the bottom
// dock is.
func (st *State) dockWidth(side string) float32 {
	w := st.DockLWidth
	if side == "right" {
		w = st.DockRWidth
	}
	return ClampDockWidth(side, w)
}

// sideDockWidths reserves room for the workspace without changing saved widths.
func (st *State) sideDockWidths() (left, right float32) {
	var leftMin, rightMin float32
	room := st.WindowW - workspaceMinWidth
	if st.dockShown("left") {
		left, leftMin = st.dockWidth("left"), dockLeftMin
		room -= dockHandle
	}
	if st.dockShown("right") {
		right, rightMin = st.dockWidth("right"), dockRightMin
		room -= dockHandle
	}
	requested := left + right
	if st.WindowW <= 0 || requested <= room || requested == 0 {
		return left, right
	}
	minimum := leftMin + rightMin
	if room <= minimum {
		// Keep both panels reachable even when their usual drag limits do not fit.
		scale := max(room, 0) / minimum
		return leftMin * scale, rightMin * scale
	}
	scale := (room - minimum) / (requested - minimum)
	return leftMin + (left-leftMin)*scale, rightMin + (right-rightMin)*scale
}

func (st *State) dockHeight() float32 { return ClampDockHeight(st.DockBHeight) }

// ClampDockWidth keeps a width within what a dock may take.
func ClampDockWidth(side string, w float32) float32 {
	lo, hi := dockLimits(side)
	if w <= 0 {
		return dockDefault(side)
	}
	return min(max(w, lo), hi)
}

// ClampDockHeight keeps the bottom dock within what it may take.
func ClampDockHeight(h float32) float32 { return ClampDockWidth("bottom", h) }

// DefaultDockWidth is the width a dock starts at, for the tools that put one
// back.
func DefaultDockWidth(side string) float32 { return dockDefault(side) }

// DefaultDockHeight is the height the bottom dock starts at.
func DefaultDockHeight() float32 { return dockDefault("bottom") }
