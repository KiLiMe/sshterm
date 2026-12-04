package ui

// workarea.go: the tab's sessions drawn in their slots.
// It walks the tab's layout tree (internal/layout) and draws one frame per pane
// (work, panesView, nodeView, paneView); the panes themselves draw in pane.go and
// the dock column beside them in dockview.go.
// Reference direction: view.go calls work; work calls pane.go. Nothing in this
// file knows about docks, the sidebar or dialogs, so a change to how a pane is
// placed is read here alone.

import (
	"sshterm/internal/layout"

	"github.com/egoist/mygo/plugins/terminal"
	myui "github.com/egoist/mygo/ui"
)

// work is what the panes' room holds: the terminals, or the card that a menu
// put in front of them (an editor, a search). Nothing of the app's own is a
// tab of this room any more: the settings and the local shell's settings are
// windows of their own (ADR-67, ADR-68), so the panel stays beside the
// sessions and they are one click away.
func (st *State) work(c *myui.Context) {
	if st.EditorOpen {
		st.editorCard(c)
		return
	}
	if st.SearchOpen {
		st.searchPanelView(c)
		return
	}
	// The sessions keep the middle of the window: the settings — the page and
	// the local shell's — are windows of their own and take nothing away from
	// it (ADR-67, ADR-68).
	st.panesView(c)
}

// panesView is the middle of the window: the panes, arranged as the
// workspace has them, each with its own tabs and the one in front.
func (st *State) panesView(c *myui.Context) {
	if st.Tabs.Layout == nil || len(st.Tabs.Panes) < 2 {
		st.paneView(c, 0)
		return
	}
	st.nodeView(c, st.Tabs.Layout)
}

// nodeView draws a place in the layout: a leaf is one pane, a split is two
// places side by side or one above the other, and its ratio is the share of
// the room the first one takes, which the pointer can drag and a saved
// workspace keeps.
func (st *State) nodeView(c *myui.Context, n *layout.Node) {
	if n == nil {
		return
	}
	if n.IsLeaf() {
		if i := st.Tabs.PaneIndex(n.Pane); i >= 0 {
			st.paneView(c, i)
		}
		return
	}
	first := func() { st.nodeView(c, n.First) }
	second := func() { st.nodeView(c, n.Second) }
	if n.Dir == layout.Row {
		myui.SplitPercent(c, &n.Ratio, first, second).Fill()
		return
	}
	myui.SplitVerticalPercent(c, &n.Ratio, first, second).Fill()
}

// paneView is one pane: its tabs, and the terminal of the tab in front. The
// frame is drawn around it, so that two panes side by side read as two and
// not as one wide one, and the pane the keys go to is framed in the accent.
func (st *State) paneView(c *myui.Context, i int) {
	p := st.PaneAt(i)
	if p == nil {
		return
	}
	t := c.Theme()
	frame := t.Border
	borderW := float32(0)
	if len(st.Tabs.Panes) > 1 {
		borderW = 1
		if i == st.Tabs.Focus {
			frame = t.Accent
		}
	}
	myui.Column(c).Fill().Background(t.Background).BorderWidth(borderW).BorderColor(frame).Children(func() {
		if len(p.Tabs) > 0 {
			st.tabStrip(c, i)
		}
		s := p.At()
		if s == nil {
			st.emptyPane(c)
			return
		}
		st.Act.TrackSize(s)
		// A session that ended says how, over the terminal it left: the
		// tab stays, and the banner is the way back to the host.
		if s.EndingShown() {
			st.connBar(c, i, p.Current)
		}
		term, ok := s.Term.(*terminal.Terminal)
		if !ok {
			return
		}
		if i == st.Tabs.Focus && st.FindOpen {
			st.findBar(c, term)
		}
		v := terminal.View(c, term).Fill()
		if i == st.Tabs.Focus {
			// The terminal takes the keyboard unless a dialog, a menu, the
			// palette or the panel's filter is asking for it.
			if st.takeKeys() {
				v.AutoFocus()
			}
			st.TermFocus, st.HasTermFocus = v, true
			return
		}
		if v.Focused() {
			// The pointer picked this pane's terminal, so the tabs and the
			// title bar follow it.
			st.Tabs.Focus = i
			st.Act.Invalidate()
		}
	})
}
