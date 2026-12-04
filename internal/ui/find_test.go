package ui

import (
	"testing"

	"sshterm/internal/session"

	"github.com/egoist/mygo/ui"
)

// TestTheFindFieldOutlivesThePass draws the find field over three passes and
// asks it about the focus each time: the handle is what makes that legal, as
// an Element kept in the State panics with "element from pass N used in
// pass N+1".
func TestTheFindFieldOutlivesThePass(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		box := ui.SearchField(c, &st.FindQuery)
		box.Bind(&st.SearchField)
		st.HasSearchField = true
		st.SearchFocused = st.SearchField.FocusWithin(c)
	}, 300, 60)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	if st.FindQuery != "" {
		t.Fatalf("the field took text by itself: %q", st.FindQuery)
	}
}
