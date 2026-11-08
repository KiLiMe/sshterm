// palette.go is the command palette: Ctrl+Shift+P lists what the window can
// do, and the letters typed narrow it down to the one enter runs.
package ui

import (
	"fmt"
	"strings"

	myui "github.com/egoist/mygo/ui"
)

// paletteRows is how many commands the palette shows at once; the rest are
// reached by the arrows, which walk the whole list and scroll this window.
const paletteRows = 8

// command is one thing the palette can do.
type command struct {
	group string
	label string
	fn    func(st *State)
}

// commands is what the palette lists, in the order it lists it: the things
// the menus and the rail offer, in one place to search.
func (st *State) commands() []command {
	views := []struct {
		label string
		view  int
	}{
		{T("Saved connections"), ViewHosts},
		{T("Sessions"), ViewSessions},
		{T("Files"), ViewFiles},
		{T("Snippets"), ViewSnippets},
		{T("Triggers"), ViewTriggers},
		{T("History"), ViewHistory},
	}
	session := T("Session")
	out := []command{
		{session, T("New connection…"), func(st *State) { st.Act.Do(st.Act.OpenForm) }},
		{session, T("Local shell"), func(st *State) { st.Act.Do(st.Act.OpenLocal) }},
		{T("Application"), T("Settings…"), func(st *State) { st.Act.Do(st.Act.OpenSettings) }},
	}
	for _, v := range views {
		v := v
		out = append(out, command{T("View"), v.label, func(st *State) {
			st.Act.Do(func() {
				st.RailOff[v.view] = false
				st.railOpens(v.view)
				if v.view == ViewFiles {
					st.Act.OpenPath(st.Files.Path)
				}
				if v.view == ViewHistory {
					st.Act.RefreshHistory()
				}
			})
		}})
	}
	win := T("Window")
	out = append(out,
		command{win, T("Split right"), func(st *State) { st.Act.Split(true) }},
		command{win, T("Split down"), func(st *State) { st.Act.Split(false) }},
		command{win, T("Unsplit"), func(st *State) { st.Act.Unsplit() }},
		command{win, T("Broadcast input"), func(st *State) { st.Broadcast = !st.Broadcast }},
		command{win, T("Reconnect"), func(st *State) { st.Act.Reconnect() }},
		command{win, T("Clear screen"), func(st *State) { st.Act.ClearScreen() }},
		command{win, T("Close tab"), func(st *State) { st.Act.CloseCurrent() }},
		command{win, T("Close all tabs"), func(st *State) { st.Act.CloseAll() }},
	)
	return out
}

// paletteHits is the commands whose name holds what is typed, in order.
func (st *State) paletteHits() []command {
	query := strings.ToLower(strings.TrimSpace(st.PaletteQuery))
	var out []command
	for _, cmd := range st.commands() {
		if query == "" || strings.Contains(strings.ToLower(cmd.label), query) {
			out = append(out, cmd)
		}
	}
	return out
}

// openPalette starts the palette over, from the top.
func (st *State) openPalette() {
	st.PaletteOpen, st.PaletteQuery, st.PaletteAt = true, "", 0
}

// runPalette runs the command picked, and closes the palette.
func (st *State) runPalette() {
	hits := st.paletteHits()
	if st.PaletteAt < 0 || st.PaletteAt >= len(hits) {
		return
	}
	cmd := hits[st.PaletteAt]
	st.PaletteOpen = false
	cmd.fn(st)
}

// palette draws the palette over the window: a search field and the commands
// it lets through, the picked one lit.
func (st *State) palette(c *myui.Context) {
	open := st.PaletteOpen
	myui.Modal(c, &open, func() {
		t := c.Theme()
		hits := st.paletteHits()
		if st.PaletteAt >= len(hits) {
			st.PaletteAt = len(hits) - 1
		}
		if st.PaletteAt < 0 {
			st.PaletteAt = 0
		}
		// The arrows walk the list; the field keeps the letters.
		c.OnShortcut(0, myui.KeyDown, func() {
			if st.PaletteAt+1 < len(hits) {
				st.PaletteAt++
			}
		})
		c.OnShortcut(0, myui.KeyUp, func() {
			if st.PaletteAt > 0 {
				st.PaletteAt--
			}
		})
		myui.Column(c).Gap(12).Padding(16).Width(560).Children(func() {
			field := myui.TextInput(c.Key("palette-query"), &st.PaletteQuery).
				Placeholder(T("Type to find a command…")).
				OnChange(func() { st.PaletteAt = 0 }).
				OnSubmit(func() { st.Act.Do(st.runPalette) })
			// The shortcut opens it and the terminal still has the window's
			// keys, so the caret is put here every frame: the letters typed
			// are what narrows the list.
			field.Focus()
			if len(hits) == 0 {
				myui.Text(c, T("No command by that name.")).FontSize(12).TextColor(t.TextMuted)
				return
			}
			// The window follows the pick, so the arrows reach the tail of a
			// long list without the field losing a row to it.
			start := 0
			if st.PaletteAt >= paletteRows {
				start = st.PaletteAt - paletteRows + 1
			}
			shown := hits[start:]
			if len(shown) > paletteRows {
				shown = shown[:paletteRows]
			}
			myui.Column(c).Gap(2).Children(func() {
				was := ""
				for i, cmd := range shown {
					at := start + i
					if cmd.group != was {
						was = cmd.group
						myui.Text(c, cmd.group).FontSize(11).TextColor(t.TextMuted).PaddingY(4).PaddingX(8)
					}
					at, cmd := at, cmd
					row := listRow(c, fmt.Sprintf("palette-%d", at), 30, at == st.PaletteAt, func() {
						myui.Text(c, cmd.label).FontSize(13)
					})
					row.OnClick(func() {
						st.Act.Do(func() {
							st.PaletteAt = at
							st.runPalette()
						})
					})
				}
			})
		})
	})
	// Modal writes to its own copy: a click outside or Escape closes the
	// palette only if the window state hears of it.
	if !open {
		st.PaletteOpen = false
	}
}
