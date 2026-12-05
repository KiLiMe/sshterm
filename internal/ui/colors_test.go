package ui

import (
	"testing"

	"sshterm/internal/i18n"
)

// TestAColourIsOfferedByTheNameTheTableKnows: the palette keeps its names lower
// case, the way a file holds them, and the translation table has them with a
// capital. The menu asked for the lower case one, so a Chinese window said
// "gray" while every other row of that menu was Chinese.
func TestAColourIsOfferedByTheNameTheTableKnows(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("zh")
	t.Cleanup(func() { i18n.Set(was) })

	for _, name := range tabColors {
		if name == "" {
			if got := colorLabel(name); got != "" {
				t.Fatalf("the theme's own colour is offered as %q", got)
			}
			continue
		}
		label := colorLabel(name)
		if label == name {
			t.Errorf("the palette's %q is offered under the name a file holds", name)
		}
		if got := T(label); got == label {
			t.Errorf("a Chinese window offers %q, which the table does not know", label)
		}
	}
}
