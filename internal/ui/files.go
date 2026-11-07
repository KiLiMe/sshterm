// files.go is the panel's file view: the directory of the session in front,
// listed from the local disk or over SFTP. It holds nothing of how a
// listing is made, so the app can fill it from either side.
package ui

import (
	"strconv"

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

// parent is the directory above path, as far as the view can tell: one
// separator up, and not past the root.
func parent(path string) string {
	for i := len(path) - 1; i > 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			if i == 0 {
				return path
			}
			if i == 2 && len(path) > 1 && path[1] == ':' {
				return path[:3] // C:\
			}
			return path[:i]
		}
	}
	return path
}

// filesView is the file view of the panel: where it is, then what is there,
// directories first. Files dragged onto it go to the server the listing is
// of, since that is the only way they could travel.
func (st *State) filesView(c *myui.Context) {
	box := myui.Column(c).Key("files").Grow(1).Children(func() {
		st.filesBody(c)
	})
	if st.Files.Remote {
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
	myui.Row(c).Padding(0, 10, 6, 12).Gap(2).Shrink(0).AlignItems(myui.Center).Children(func() {
		if b := iconButton(c, iconUp, T("Up"), false); b.Clicked() {
			p := parent(f.Path)
			st.Act.Do(func() { st.Act.OpenPath(p) })
		}
		myui.Text(c, f.Path).FontSize(11).TextColor(t.TextMuted).Grow(1).SingleLine().
			Tooltip(f.Path)
		if b := iconButton(c, iconRefresh, T("Refresh"), false); b.Clicked() {
			st.Act.Do(func() { st.Act.OpenPath(f.Path) })
		}
		if f.Remote {
			if b := iconButton(c, iconDownload, T("Upload here…"), false); b.Clicked() {
				st.Act.Do(st.Act.Upload)
			}
		}
	})
	myui.Row(c).Padding(0, 10, 4, 12).Gap(2).Shrink(0).Children(func() {
		if box := myui.SearchField(c, &f.Query).Placeholder(T("Search in this directory…")).Grow(1).MinWidth(0); box.Changed() {
			st.Act.Do(func() { st.Act.SearchFiles(f.Query) })
		}
	})
	st.transferBar(c)
	rows := f.Entries
	if f.Results != nil {
		rows = f.Results
	}
	switch {
	case f.Err != "":
		myui.Text(c, f.Err).FontSize(12).TextColor(t.Danger).Padding(12, 8)
		return
	case (f.Loading || f.Searching) && len(rows) == 0:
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

// fileRows is one row per entry, directories and files alike, the selected
// one lit and a directory opened by a double click.
func (st *State) fileRows(c *myui.Context, entries []FileEntry) {
	t := c.Theme()
	f := &st.Files
	for i, e := range entries {
		i, e := i, e
		row := myui.Row(c).Key("file:"+strconv.Itoa(i)).Height(26).Shrink(0).Padding(0, 8).Gap(6).
			Radius(6).AlignItems(myui.Center).Cursor(myui.CursorPointer)
		switch {
		case i == f.Selected:
			row.Background(t.Selection)
		case row.Hovered():
			row.Background(t.SurfaceHover)
		}
		row.Children(func() {
			myui.Icon(c, pick(e.Dir, iconFolder, iconFile).svg).Size(14, 14).TextColor(t.TextMuted)
			myui.Text(c, e.Name).FontSize(12).TextColor(t.Text).Grow(1).SingleLine()
			if !e.Dir && e.Size > 0 {
				myui.Text(c, humanSize(e.Size)).FontSize(10).TextColor(t.TextMuted)
			}
		})
		if row.DoubleClicked() && e.Dir {
			path := join(f.Path, e.Name)
			st.Act.Do(func() { st.Act.OpenPath(path) })
		}
		if f.Remote && !e.Dir {
			path := join(f.Path, e.Name)
			row.ContextMenu(func(m *myui.Menu) {
				if m.Item(T("Download…")).Chosen() {
					st.Act.Do(func() { st.Act.Download(path) })
				}
			})
		}
		if row.Clicked() {
			st.Act.Do(func() { f.Selected = i })
		}
	}
}

// join puts a name under a directory, whichever separator the two sides of
// the window use.
func join(dir, name string) string {
	if dir == "" {
		return name
	}
	last := dir[len(dir)-1]
	if last == '/' || last == '\\' {
		return dir + name
	}
	if contains(dir, '\\') && !contains(dir, '/') {
		return dir + "\\" + name
	}
	return dir + "/" + name
}

func contains(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return true
		}
	}
	return false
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
