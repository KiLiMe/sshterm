package ui

// settingsmachine.go: the two settings that go out to this machine.
// probe runs what discovers the shells installed here (forgetGone and goneShells
// keep the rows found that way in step without touching the ones made by hand),
// and settingsFolder picks the folder the file browser starts in.
// Called by settingsAdvanced and settingsGeneral; both answers land in State, so
// neither of them saves anything itself.

import (
	"fmt"
	"sort"

	myui "github.com/egoist/mygo/ui"
)

// probe asks this machine for its shells and says what came of it, which is
// the shells card's first row: no question, since probing keeps the rows it
// finds and hides the ones it does not, and hiding is undone by probing again.
func (st *State) probe() {
	st.Act.Do(func() {
		found, added := st.Act.RediscoverShells()
		if added > 0 {
			st.ProbeNote = fmt.Sprintf(T("This machine has %d shells: %d added."), found, added)
			return
		}
		st.ProbeNote = fmt.Sprintf(T("This machine has %d shells, none new."), found)
	})
}

// forgetGone deletes the rows probing hid and says how many went.
func (st *State) forgetGone() {
	st.Act.Do(func() {
		st.ProbeNote = fmt.Sprintf(T("%d shells were deleted."), st.Act.ForgetGoneShells())
	})
}

// goneShells is what the rows probing hid are called, which is what the card
// says before deleting them.
func goneShells(hosts []host) []string {
	var out []string
	for _, h := range hosts {
		if h.Gone() {
			out = append(out, h.Label())
		}
	}
	sort.Strings(out)
	return out
}

// settingsFolder is one row of the advanced page: what a folder is, where it
// is, and the button that opens it in the desktop's file manager.
func (st *State) settingsFolder(c *myui.Context, title, path, note string, open func()) {
	myui.Row(c).FillWidth().Gap(12).AlignItems(myui.Center).Children(func() {
		myui.Column(c).Grow(1).Gap(2).Shrink(0).Children(func() {
			myui.Text(c, T(title)).FontSize(13).Bold()
			if path != "" {
				myui.Text(c, path).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Tooltip(path)
			}
			st.settingsNote(c, note)
		})
		myui.Button(c, T("Open")).OnClick(open)
	})
}
