// about.go is the card about the window: what this build is, what it was
// built from, and where it keeps its files. The app fills it in, since the
// interface can read none of it, and leaves a field empty to leave its line
// off the card.
package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// About is what the card says. An empty field is a line the card leaves out:
// a build outside a checkout has no commit to name, and a machine whose
// terminals come from one place has no second console to point at.
type About struct {
	Version  string // the version this build is
	Revision string // the commit it was built from, "" when unknown
	Mygo     string // the mygo it was built against
	Go       string // the toolchain that built it
	Platform string // the system it runs on, as GOOS/GOARCH
	// Portable is a copy that keeps its files beside the program, which the
	// card says since that is where its settings go.
	Portable bool
	Terminal string // where the terminals' consoles come from
	// Console is the conpty.dll those consoles are made in, "" when it is
	// the one Windows keeps.
	Console  string
	Settings string // the file the settings are kept in
	Logs     string // the folder the session logs go to, "" when none are kept
	Project  string // the project's page, shown without its scheme
	Note     string // why the card's button could not do its work
}

// AboutView draws the window about the program (ADR-67): the bar it is dragged
// by, the card, and the buttons it ends with. It is the app's own window, not a
// card over the session, so the numbers a bug report wants can be left on
// screen beside the terminal they describe.
func AboutView(c *myui.Context, st *State) {
	st.formWindow(c, T("About sshterm"), func() { st.Act.CloseSurface(SurfaceAbout) }, func() {
		myui.Scroll(c).Grow(1).Shrink(1).FillWidth().Children(func() {
			myui.Column(c).FillWidth().Padding(20, 16).Children(func() { aboutCard(c, st) })
		})
	})
}

// aboutCard is the card: the name and version, what the build is made of,
// where the files are, and a button to the project's page. Half of it cannot
// be read here — the version, the commit, the folders — so it all arrives in
// About. It is the only place the program says this: 帮助 ▸ 关于 sshterm raises
// it, and the settings page keeps to the settings.
func aboutCard(c *myui.Context, st *State) {
	a := st.About
	if a == nil {
		return
	}
	t := c.Theme()
	myui.Column(c).Gap(16).FillWidth().Children(func() {
		myui.Row(c).Gap(10).AlignItems(myui.Center).Children(func() {
			myui.Icon(c, iconTerminal.svg).Size(28, 28).TextColor(t.Accent)
			myui.Text(c, "sshterm").FontSize(18).Bold()
			if a.Version != "" {
				myui.Text(c, "v"+a.Version).FontSize(12).TextColor(t.TextMuted).SingleLine()
			}
		})
		myui.Column(c).Gap(9).Children(func() {
			aboutLine(c, T("Commit"), a.Revision)
			aboutLine(c, "mygo", a.Mygo)
			aboutLine(c, T("Runtime"), platformOf(a))
			aboutLine(c, T("How it runs"), howItRuns(a.Portable))
			aboutLine(c, T("Terminal"), a.Terminal)
			aboutLine(c, T("License"), "MIT")
			aboutLine(c, T("Project page"), a.Project)
		})
		aboutPath(c, "conpty.dll", a.Console)
		aboutPath(c, T("Settings file"), a.Settings)
		aboutPath(c, T("Session logs"), a.Logs)
		if a.Note != "" {
			myui.Text(c, a.Note).FontSize(11).TextColor(t.Danger)
		}
		myui.Row(c).Gap(8).Justify(myui.End).Shrink(0).Children(func() {
			myui.Button(c, T("Open the project page")).OnClick(func() { st.Act.OpenProjectPage() })
			myui.PrimaryButton(c, T("Done")).OnClick(func() { st.Act.Do(func() { st.Act.CloseSurface(SurfaceAbout) }) })
		})
	})
}

// platformOf is the toolchain and the system on one line, the way a bug
// report wants them.
func platformOf(a *About) string {
	switch {
	case a.Go == "":
		return a.Platform
	case a.Platform == "":
		return a.Go
	}
	return a.Go + " " + a.Platform
}

// howItRuns says whether this copy carries its files with it or keeps them in
// the user's configuration directory.
func howItRuns(portable bool) string {
	if portable {
		return T("Portable")
	}
	return T("Installed")
}

// aboutLine is one line of the card: what it is on the left in the quiet
// color, what it says on the right. The two columns line up, so the values
// are read as a table; the value never wraps, since a version or a commit
// broken over two lines cannot be read back.
func aboutLine(c *myui.Context, name, value string) {
	if value == "" {
		return
	}
	t := c.Theme()
	myui.Row(c).Justify(myui.SpaceBetween).Gap(16).Children(func() {
		myui.Text(c, name).FontSize(12).TextColor(t.TextMuted)
		myui.Text(c, value).FontSize(12).SingleLine()
	})
}

// aboutPath is a line whose value is a path: the name, then the path under
// it, wrapped. A path is only useful whole — trimmed to fit it names nothing.
func aboutPath(c *myui.Context, name, path string) {
	if path == "" {
		return
	}
	t := c.Theme()
	myui.Column(c).Gap(3).Children(func() {
		myui.Text(c, name).FontSize(12).TextColor(t.TextMuted)
		myui.Text(c, path).FontSize(11).Wrap()
	})
}
