package app

import (
	"sshterm/internal/store"
	"testing"
)

func TestChromeDetectsAMovedPanel(t *testing.T) {
	x := store.UI{DockLeft: store.DockOrder{{"hosts"}, {"files"}}}
	y := x
	y.DockLeft = store.DockOrder{{"files"}, {"hosts"}}
	if sameChrome(&x, &y) {
		t.Fatal("ignored the order of the dock")
	}
	y = x
	y.DockRight = store.DockOrder{{"sessions"}}
	if sameChrome(&x, &y) {
		t.Fatal("ignored a view on the other side")
	}
	y = x
	y.DockWeights = map[string]float32{"hosts": 2}
	if sameChrome(&x, &y) {
		t.Fatal("ignored a weight")
	}
	y = x
	y.PanelView = "files"
	if sameChrome(&x, &y) {
		t.Fatal("ignored the view the window talks about")
	}
}
