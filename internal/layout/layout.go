// Package layout is how the workspace's panes are arranged: a tree of
// splits, each with the share of the room its first side takes. It keeps
// nothing of the window and nothing of a session, so an arrangement can be
// saved, read back and tried without either.
package layout

import "strconv"

// Dir is how a split lays its two sides out.
type Dir string

const (
	// Row puts the first side left of the second.
	Row Dir = "row"
	// Col puts the first side above the second.
	Col Dir = "col"
)

// The share of the room a split gives its first side: what a new one
// starts with, and how far a drag may take it, so that neither side can be
// squeezed to nothing.
const (
	DefaultRatio float32 = 50
	MinRatio     float32 = 10
	MaxRatio     float32 = 90
)

// Node is a place in the workspace: a leaf holds one pane, a split holds
// two places and the percentage of the room the first one takes.
type Node struct {
	// Pane is the id of the pane a leaf holds, empty on a split.
	Pane string `json:"pane,omitempty"`
	// Dir and Ratio are a split's: which way its sides lie, and the
	// percentage of the room the first takes, from MinRatio to MaxRatio.
	Dir    Dir     `json:"dir,omitempty"`
	Ratio  float32 `json:"ratio,omitempty"`
	First  *Node   `json:"first,omitempty"`
	Second *Node   `json:"second,omitempty"`
}

// Of is a leaf holding the pane with this id.
func Of(pane string) *Node { return &Node{Pane: pane} }

// IsLeaf reports whether the node holds one pane rather than a split.
func (n *Node) IsLeaf() bool {
	return n != nil && n.First == nil && n.Second == nil
}

// Leaves is the ids of the panes the node shows, left to right and top to
// bottom.
func (n *Node) Leaves() []string {
	var out []string
	var walk func(*Node)
	walk = func(v *Node) {
		if v == nil {
			return
		}
		if v.IsLeaf() {
			if v.Pane != "" {
				out = append(out, v.Pane)
			}
			return
		}
		walk(v.First)
		walk(v.Second)
	}
	walk(n)
	return out
}

// Find is the leaf holding this pane, or nil.
func (n *Node) Find(pane string) *Node {
	if n == nil {
		return nil
	}
	if n.IsLeaf() {
		if n.Pane == pane {
			return n
		}
		return nil
	}
	if v := n.First.Find(pane); v != nil {
		return v
	}
	return n.Second.Find(pane)
}

// SplitLeaf replaces the leaf holding pane with a split of pane and with,
// dir deciding which way they lie and before whether pane takes the first
// side. It reports whether the pane was there to split.
func (n *Node) SplitLeaf(pane, with string, dir Dir, before bool) bool {
	leaf := n.Find(pane)
	if leaf == nil || with == "" {
		return false
	}
	mine, other := Of(pane), Of(with)
	first, second := mine, other
	if before {
		first, second = other, mine
	}
	leaf.Pane = ""
	leaf.Dir = dir
	leaf.Ratio = DefaultRatio
	leaf.First, leaf.Second = first, second
	return true
}

// Remove takes the leaf holding pane out, and gives its place to the side
// of the split that stays. The last leaf is never removed: a workspace
// always shows one pane. It reports whether the pane was there.
func (n *Node) Remove(pane string) bool {
	if n == nil || n.IsLeaf() {
		return false
	}
	left, ok := remove(n, pane)
	if !ok {
		return false
	}
	if left != nil {
		*n = *left
	}
	return true
}

// remove is Remove below the root: it reports the subtree that replaces
// n, and whether the pane was under it at all.
func remove(n *Node, pane string) (*Node, bool) {
	if n == nil {
		return nil, false
	}
	if n.IsLeaf() {
		if n.Pane == pane {
			return nil, true
		}
		return n, false
	}
	first, okFirst := remove(n.First, pane)
	second, okSecond := remove(n.Second, pane)
	n.First, n.Second = first, second
	if !okFirst && !okSecond {
		return n, false
	}
	if n.First == nil {
		return n.Second, true
	}
	if n.Second == nil {
		return n.First, true
	}
	n.Ratio = ClampRatio(n.Ratio)
	return n, true
}

// HasDir reports whether any split of the tree lies this way, which is how
// a rail button shows that the window is already split that way.
func (n *Node) HasDir(d Dir) bool {
	if n == nil || n.IsLeaf() {
		return false
	}
	return n.Dir == d || n.First.HasDir(d) || n.Second.HasDir(d)
}

// ClampRatio keeps a split's share within the drag limits, and gives an
// unset one the default. A saved layout is read through it, so a hand
// edited file cannot hide a pane past the edge of the window.
func ClampRatio(r float32) float32 {
	switch {
	case r <= 0:
		return DefaultRatio
	case r < MinRatio:
		return MinRatio
	case r > MaxRatio:
		return MaxRatio
	}
	return r
}

// Normalize makes a tree read from a file safe to draw: every split gets a
// share within the limits, and a split missing a side becomes the side it
// has.
func (n *Node) Normalize() *Node {
	if n == nil {
		return nil
	}
	if n.IsLeaf() {
		if n.Pane == "" {
			// A leaf with no pane is what a split being rewritten leaves
			// behind; a saved one is worthless.
			return nil
		}
		return n
	}
	n.First, n.Second = n.First.Normalize(), n.Second.Normalize()
	switch {
	case n.First == nil && n.Second == nil:
		return nil
	case n.First == nil:
		return n.Second
	case n.Second == nil:
		return n.First
	}
	if n.Dir != Row && n.Dir != Col {
		n.Dir = Row
	}
	n.Ratio = ClampRatio(n.Ratio)
	return n
}

// Clone is a copy of the tree, so a snapshot does not change under a
// running window.
func (n *Node) Clone() *Node {
	if n == nil {
		return nil
	}
	c := *n
	c.First, c.Second = n.First.Clone(), n.Second.Clone()
	return &c
}

// NextID is the first pane id nothing in the tree uses, for a pane added
// later: ids are "p1", "p2", … so a saved tree and a running one agree.
func (n *Node) NextID(prefix string) string {
	taken := map[string]bool{}
	for _, id := range n.Leaves() {
		taken[id] = true
	}
	for i := 1; ; i++ {
		id := prefix + strconv.Itoa(i)
		if !taken[id] {
			return id
		}
	}
}
