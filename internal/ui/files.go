// files.go is the panel's file view: the directory of the session in front,
// listed from the local disk or over SFTP. It holds nothing of how a
// listing is made, so the app can fill it from either side.
package ui

import (
	"path"
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// FileEntry is one row of the file view. Dir tells a directory from a
// file; Size and When are what the row shows beside the name.
type FileEntry struct {
	Name string
	Dir  bool
	Size int64
	When string
}

// Files is the panel's file view: which session it belongs to, where it is,
// what it listed and what went wrong listing it.
type Files struct {
	// Key is the session the listing belongs to, so a listing of another
	// pane's session is not drawn as this one's.
	Key      string
	Path     string
	Entries  []FileEntry
	Err      string
	Loading  bool
	Selected int
	Reveal   bool // Scroll to the selected row once after navigation.
	// SFTPFailed identifies a subsystem or handshake failure in Err.
	SFTPFailed       bool
	ShowErrorDetails bool
	// Remote says the listing is a server's, which is what makes a
	// download or an upload possible.
	Remote bool
	// Query is what the box above the list asks for. Results, when it has
	// any, are what the rows show instead of the directory: names under
	// the path, found by a walk.
	Query     string
	Results   []FileEntry
	Searching bool
}

// SFTP always uses slash paths, including on a Windows client.
func (f *Files) parent() string {
	if f.Path == "" {
		return ""
	}
	if !f.windowsPath() {
		return path.Dir(path.Clean(f.Path))
	}
	p := strings.TrimRight(f.Path, `\`)
	if strings.HasPrefix(p, `\\`) && strings.Count(p, `\`) <= 3 {
		return f.Path
	}
	i := strings.LastIndexByte(p, '\\')
	if i <= 2 {
		return f.Path[:3]
	}
	return p[:i]
}

func (f *Files) windowsPath() bool {
	return !f.Remote && (strings.HasPrefix(f.Path, `\\`) || len(f.Path) >= 3 && f.Path[1:3] == `:\`)
}

func (f *Files) child(name string) string {
	if !f.windowsPath() {
		return path.Join(f.Path, name)
	}
	name = strings.TrimSuffix(name, "/")
	if name == "" {
		return f.Path
	}
	return strings.TrimRight(f.Path, `\`) + `\` + strings.ReplaceAll(name, "/", `\`)
}

func (f *Files) canUpload() bool { return f.Remote && !f.Loading && f.Err == "" && f.Path != "" }

// filesView is the file view of the panel: where it is, then what is there,
// directories first. Files dragged onto it go to the server the listing is
// of, since that is the only way they could travel.
func (st *State) filesView(c *myui.Context) {
	if st.Active() == nil {
		st.panelNote(c, T("Open a session first."))
		return
	}
	box := myui.Column(c).Key("files").Grow(1).Shrink(1).Children(func() {
		st.filesBody(c)
	})
	if st.Files.canUpload() {
		if paths := box.DroppedFiles(); len(paths) > 0 {
			st.Act.Do(func() { st.Act.UploadFiles(paths) })
		}
	}
}

// filesBody is what filesView shows: the same rows, which the drop needs a
// box of its own around.
func (st *State) filesBody(c *myui.Context) {
	t := c.Theme()
	f := &st.Files
	if f.SFTPFailed {
		st.sftpFailure(c)
		return
	}
	myui.Row(c).Padding(0, 10, 6, 12).Gap(2).Shrink(0).AlignItems(myui.Center).Children(func() {
		if b := iconButton(c, iconUp, T("Up"), false); b.Clicked() {
			p := f.parent()
			st.Act.Do(func() { st.Act.OpenPath(p) })
		}
		// Let the ancestors give up space before the current folder.
		location := myui.Row(c).Grow(1).MinWidth(0).Clip().Tooltip(f.Path)
		location.Children(func() {
			sep := "/"
			if f.windowsPath() {
				sep = "\\"
			}
			i := strings.LastIndex(f.Path, sep)
			if i <= 0 || i == len(f.Path)-1 {
				i = 0
			}
			if i > 0 {
				myui.Text(c, f.Path[:i]).FontSize(11).TextColor(t.TextMuted).SingleLine().MinWidth(0)
			}
			myui.Text(c, f.Path[i:]).FontSize(11).TextColor(t.Text).SingleLine().Shrink(0).MaxWidth(max(64, location.Bounds().W))
		})
		if b := iconButton(c, iconRefresh, T("Refresh"), false); b.Clicked() {
			st.Act.Do(func() { st.Act.OpenPath(f.Path) })
		}
		if f.canUpload() {
			if b := iconButton(c, iconUpload, T("Upload here…"), false); b.Clicked() {
				st.Act.Do(st.Act.Upload)
			}
		}
	})
	if f.Loading {
		st.panelNote(c, T("Loading…"))
		return
	}
	if f.Path == "" && f.Err != "" {
		st.panelNote(c, f.Err)
		return
	}
	myui.Row(c).Padding(0, 10, 4, 12).Gap(2).Shrink(0).Children(func() {
		if box := myui.SearchField(c, &f.Query).Placeholder(T("Search in this directory…")).Grow(1).MinWidth(0); box.Changed() {
			query := f.Query
			st.Act.Do(func() { st.Act.SearchFiles(query) })
		}
	})
	rows := f.Entries
	if f.Results != nil {
		rows = f.Results
	}
	switch {
	case f.Err != "":
		myui.Text(c, f.Err).FontSize(12).TextColor(t.Danger).Padding(12, 8)
		return
	case f.Searching:
		myui.Text(c, T("Loading…")).FontSize(12).TextColor(t.TextMuted).Padding(12, 8)
		return
	case len(rows) == 0 && f.Results != nil:
		st.panelNote(c, T("Nothing matches."))
		return
	case len(rows) == 0:
		st.panelNote(c, T("This directory is empty."))
		return
	}
	myui.Scroll(c).Grow(1).Children(func() {
		myui.Column(c).Gap(1).Padding(0, 8, 8, 10).Children(func() {
			st.fileRows(c, rows)
		})
	})
}

func (st *State) sftpFailure(c *myui.Context) {
	t := c.Theme()
	f := &st.Files
	myui.Scroll(c).Grow(1).Shrink(1).Children(func() {
		myui.Column(c).FillWidth().Padding(12).Gap(8).Children(func() {
			if f.Loading {
				myui.Text(c, T("Connecting to SFTP…")).TextColor(t.TextMuted).Wrap()
				return
			}
			myui.Text(c, T("SFTP unavailable")).Bold().Wrap()
			myui.Text(c, T("The SSH terminal is separate from file access. Check that SFTP is enabled on the server, then retry.")).
				FontSize(12).TextColor(t.TextMuted).Wrap()
			myui.Row(c).Wrap().Gap(6).Children(func() {
				myui.Button(c, T("Retry SFTP")).OnClick(func() {
					st.Act.Do(func() { st.Act.OpenPath(f.Path) })
				})
				details := "Error details"
				if f.ShowErrorDetails {
					details = "Hide error details"
				}
				myui.Button(c, T(details)).OnClick(func() {
					st.Act.Do(func() { f.ShowErrorDetails = !f.ShowErrorDetails })
				})
			})
			if f.ShowErrorDetails {
				myui.Text(c, f.Err).FontSize(12).TextColor(t.TextMuted).Wrap()
			}
		})
	})
}

func opensAsText(name string) bool {
	switch strings.ToLower(path.Base(name)) {
	case "makefile", "dockerfile", "readme", ".gitignore", ".env":
		return true
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".txt", ".md", ".log", ".conf", ".cfg", ".ini", ".json", ".yaml", ".yml", ".toml", ".xml", ".csv", ".sh", ".ps1", ".py", ".go", ".js", ".ts", ".html", ".css":
		return true
	}
	return false
}

// fileRows is one row per entry, directories and files alike, the selected
// one lit and a directory opened by a double click.
func (st *State) fileRows(c *myui.Context, entries []FileEntry) {
	t := c.Theme()
	f := &st.Files
	for i, e := range entries {
		i, e := i, e
		row := listRow(c, "file:"+strconv.Itoa(i), 26, i == f.Selected, func() {
			myui.Icon(c, pick(e.Dir, iconFolder, iconFile).svg).Size(14, 14).TextColor(t.TextMuted)
			myui.Text(c, e.Name).FontSize(12).TextColor(t.Text).Grow(1).MinWidth(0).SingleLine().Clip().Tooltip(e.Name)
			// The time is what a file manager puts beside the size, and it is
			// what a person sorting out "which of these did I just write"
			// reads first (the app fills it from the listing).
			if e.When != "" {
				myui.Text(c, e.When).FontSize(10).TextColor(t.TextMuted)
			}
			if !e.Dir && e.Size > 0 {
				myui.Text(c, humanSize(e.Size)).FontSize(10).TextColor(t.TextMuted)
			}
		})
		if f.Reveal && i == f.Selected {
			row.ScrollIntoView()
			f.Reveal = false
		}
		subdir, base := path.Split(e.Name)
		location := f.child(subdir)
		path := f.child(e.Name)
		canOpen := e.Dir || opensAsText(e.Name)
		open := func() {
			if e.Dir {
				st.Act.OpenPath(path)
			} else {
				st.Act.OpenEditor(path)
			}
		}
		double := row.DoubleClicked()
		if double && canOpen {
			st.Act.Do(open)
		}
		// Every row carries a menu of its own, whether or not the listing is
		// a server's; what a row cannot do is grayed out, not left off, so
		// the menu keeps one shape down the list.
		row.ContextMenu(func(m *myui.Menu) {
			if m.Item(T("Open")).Disabled(!canOpen).Chosen() {
				st.Act.Do(open)
			}
			if f.Results != nil && m.Item(T("Show in folder")).Chosen() {
				st.Act.Do(func() { st.Act.RevealFile(location, base) })
			}
			if m.Item(T("Download…")).Disabled(!f.Remote || e.Dir).Chosen() {
				st.Act.Do(func() { st.Act.Download(path) })
			}
			if m.Item(T("Upload…")).Disabled(!f.Remote).Chosen() {
				st.Act.Do(st.Act.Upload)
			}
			if m.Item(T("Edit…")).Disabled(e.Dir).Chosen() {
				st.Act.Do(func() { st.Act.OpenEditor(path) })
			}
		})
		if row.Clicked() && !double {
			st.Act.Do(func() { f.Selected = i })
		}
	}
}

// humanSize is a file size in the units a person reads: 999 B, 1.2 kB,
// 12 MB, 1.4 GB.
func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	units := []string{"kB", "MB", "GB", "TB", "PB"}
	value := float64(n) / float64(div)
	return strconv.FormatFloat(value, 'f', 1, 64) + " " + units[exp]
}

// listedSize is what the files of a listing weigh together, for the line
// under the file view.
func listedSize(entries []FileEntry) int64 {
	var n int64
	for _, e := range entries {
		n += e.Size
	}
	return n
}
