// importwindow.go is the window that reports an import of ~/.ssh/config
// (ADR-74): the file it read, the hosts it added, and why it added none. The
// import itself is the app's (Actions.ImportSSH) — an import that says nothing
// leaves the user counting the rows of the panel to see what happened.
package ui

import (
	"fmt"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// ImportReport is what the window says: the file an import read, the hosts it
// added to the panel, and one sentence about the ones that did not come in.
// An empty File is a machine with no home folder to look in.
type ImportReport struct {
	File  string       // ~/.ssh/config as this machine spells it
	Hosts []store.Host // the hosts added, in the order the file has them
	// Note is why nothing was read, or why what was read was not saved. The
	// app composes it, since a file that is not there and one that will not
	// parse are two different sentences.
	Note string
}

// ImportView draws the window: what came in, the hosts one by one, and Done.
// It is the app's own window, not a card over the session (ADR-67), so the
// list of what was added can be left on screen beside the panel it filled.
func ImportView(c *myui.Context, st *State) {
	st.formWindow(c, func() { st.Act.CloseSurface(SurfaceImport) }, func() {
		myui.Scroll(c).Grow(1).Shrink(1).FillWidth().Children(func() {
			myui.Column(c).FillWidth().Padding(20, 16).Children(func() { importCard(c, st) })
		})
	})
}

// importCard is the card: how many came in, why some did not, where they came
// from, the hosts themselves, and the button that puts the window away.
func importCard(c *myui.Context, st *State) {
	r := st.Import
	if r == nil {
		return
	}
	t := c.Theme()
	myui.Column(c).Gap(14).FillWidth().Children(func() {
		myui.Text(c, importSummary(r)).FontSize(13).Bold()
		if r.Note != "" {
			myui.Text(c, r.Note).FontSize(12).TextColor(t.Danger).Wrap()
		}
		aboutPath(c, T("Read from"), r.File)
		if len(r.Hosts) > 0 {
			myui.Column(c).Gap(6).Children(func() {
				for _, h := range r.Hosts {
					importRow(c, h)
				}
			})
		}
		myui.Row(c).Gap(8).Justify(myui.End).Shrink(0).Children(func() {
			myui.PrimaryButton(c, T("Done")).OnClick(func() {
				st.Act.Do(func() { st.Act.CloseSurface(SurfaceImport) })
			})
		})
	})
}

// importSummary is the one line above the list: how many hosts came in, or
// that none did — which is not a failure, and does not read like one.
func importSummary(r *ImportReport) string {
	switch {
	case len(r.Hosts) == 0 && r.Note != "":
		return T("Nothing was imported.")
	case len(r.Hosts) == 0:
		return T("Nothing in ~/.ssh/config is new.")
	case len(r.Hosts) == 1:
		return T("1 host was added.")
	}
	return fmt.Sprintf(T("%d hosts were added."), len(r.Hosts))
}

// importRow is one host: the name sshterm saved it under, and the address it
// will dial — the same two things the panel shows, so the list can be checked
// against it.
func importRow(c *myui.Context, h store.Host) {
	t := c.Theme()
	myui.Row(c).FillWidth().Justify(myui.SpaceBetween).Gap(16).
		Padding(6, 10).Radius(RadiusCard).Background(t.Surface).
		BorderWidth(1).BorderColor(t.Border).Children(func() {
		myui.Text(c, h.Label()).FontSize(12).SingleLine()
		myui.Text(c, h.ID()).FontSize(11).TextColor(t.TextMuted).SingleLine()
	})
}
