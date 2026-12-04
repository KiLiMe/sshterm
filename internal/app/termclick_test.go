package app

import (
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
)

// TestTheRightClickTheNameSays: the four names, and the menu for the rest.
func TestTheRightClickTheNameSays(t *testing.T) {
	cases := []struct {
		name string
		act  terminal.RightClickAction
		ok   bool
	}{
		{"", terminal.RightClickContextMenu, true},
		{"menu", terminal.RightClickContextMenu, true},
		{"paste", terminal.RightClickPaste, true},
		{"copy", terminal.RightClickCopy, true},
		{"copyOrPaste", terminal.RightClickCopyOrPaste, true},
		{"nonsense", terminal.RightClickContextMenu, false},
	}
	for _, c := range cases {
		act, ok := rightClickOf(c.name)
		if act != c.act || ok != c.ok {
			t.Errorf("rightClickOf(%q) = %v, %v", c.name, act, ok)
		}
	}
}
