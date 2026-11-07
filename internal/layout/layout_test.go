package layout

import (
	"encoding/json"
	"reflect"
	"testing"
)

// one is a workspace of a single pane.
func one(id string) *Node { return Of(id) }

func TestLeavesAreInReadingOrder(t *testing.T) {
	n := Of("a")
	if !n.SplitLeaf("a", "b", Row, false) {
		t.Fatal("split of the only leaf failed")
	}
	if !n.SplitLeaf("a", "c", Col, true) {
		t.Fatal("split before the first leaf failed")
	}
	if got, want := n.Leaves(), []string{"c", "a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("leaves %v, want %v", got, want)
	}
	if n.Ratio != DefaultRatio || n.Dir != Row {
		t.Fatalf("top split is %v at %v%%", n.Dir, n.Ratio)
	}
	if a := n.Find("a"); a == nil || !a.IsLeaf() {
		t.Fatal("a is not a leaf")
	}
	if n.Find("nope") != nil {
		t.Fatal("found a pane that is not there")
	}
}

func TestSplitLeafOfAMissingPaneFails(t *testing.T) {
	n := one("a")
	if n.SplitLeaf("b", "c", Row, false) {
		t.Fatal("split of a pane that is not there succeeded")
	}
	if n.SplitLeaf("a", "", Row, false) {
		t.Fatal("split with no pane to add succeeded")
	}
}

func TestRemoveGivesThePlaceToTheOtherSide(t *testing.T) {
	n := one("a")
	n.SplitLeaf("a", "b", Row, false) // a | b
	n.SplitLeaf("b", "c", Col, false) // a | (b / c)
	if !n.Remove("b") {
		t.Fatal("b was not removed")
	}
	if got, want := n.Leaves(), []string{"a", "c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after removing b: %v, want %v", got, want)
	}
	if n.IsLeaf() || n.Dir != Row {
		t.Fatalf("the top split changed shape: %+v", n)
	}
	if n.Remove("nope") {
		t.Fatal("removing a pane that is not there reported success")
	}
}

func TestRemoveOfTheOnlyPaneFails(t *testing.T) {
	n := one("a")
	if n.Remove("a") {
		t.Fatal("the last pane was removed")
	}
	if got := n.Leaves(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("leaves %v", got)
	}
}

func TestRemoveCollapsesNestedSplits(t *testing.T) {
	n := one("a")
	n.SplitLeaf("a", "b", Row, false)
	n.SplitLeaf("b", "c", Col, false)
	n.SplitLeaf("c", "d", Row, false)
	// a | (b / (c | d))
	for _, id := range []string{"c", "d"} {
		if !n.Remove(id) {
			t.Fatalf("%s was not removed", id)
		}
	}
	if got, want := n.Leaves(), []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("leaves %v, want %v", got, want)
	}
	if n.Dir != Row || n.First.Pane != "a" || n.Second.Pane != "b" {
		t.Fatalf("the tree did not collapse to a | b: %+v", n)
	}
}

func TestClampRatio(t *testing.T) {
	cases := map[float32]float32{
		0:   DefaultRatio,
		-5:  DefaultRatio,
		5:   MinRatio,
		50:  50,
		95:  MaxRatio,
		100: MaxRatio,
	}
	for in, want := range cases {
		if got := ClampRatio(in); got != want {
			t.Errorf("ClampRatio(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestNormalizeRepairsAHandEditedTree(t *testing.T) {
	n := &Node{Dir: Row, Ratio: 3, First: Of("a")}
	got := n.Normalize()
	if got == nil || !got.IsLeaf() || got.Pane != "a" {
		t.Fatalf("a split with one side did not become that side: %+v", got)
	}
	m := &Node{First: Of("a"), Second: Of("b")}
	m.Normalize()
	if m.Dir != Row || m.Ratio != DefaultRatio {
		t.Fatalf("an empty split was not given defaults: %+v", m)
	}
	if (&Node{}).Normalize() != nil {
		t.Fatal("an empty tree survived")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	n := one("p1")
	n.SplitLeaf("p1", "p2", Col, false)
	n.Ratio = 33
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	var back Node
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&back, n) {
		t.Fatalf("round trip gave %+v, want %+v", back, *n)
	}
	if got := back.Leaves(); len(got) != 2 || got[0] != "p1" || got[1] != "p2" {
		t.Fatalf("leaves after the round trip: %v", got)
	}
}

func TestCloneDoesNotShareNodes(t *testing.T) {
	n := one("a")
	n.SplitLeaf("a", "b", Row, false)
	c := n.Clone()
	c.Ratio = 20
	c.Second.Pane = "z"
	if n.Ratio == 20 || n.Second.Pane != "b" {
		t.Fatal("the clone shares nodes with the original")
	}
}

func TestNextID(t *testing.T) {
	n := one("p1")
	if got := n.NextID("p"); got != "p2" {
		t.Fatalf("NextID = %q, want p2", got)
	}
	n.SplitLeaf("p1", "p3", Row, false)
	if got := n.NextID("p"); got != "p2" {
		t.Fatalf("NextID = %q, want p2", got)
	}
	n.SplitLeaf("p3", "p2", Row, false)
	if got := n.NextID("p"); got != "p4" {
		t.Fatalf("NextID = %q, want p4", got)
	}
}
