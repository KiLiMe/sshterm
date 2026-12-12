package ui

// The card that looks inside the files under a folder: the text, the folder
// it walks, and the lines it found. It sits over the panes like the editor
// and the settings do, and the panel stays beside it.

import (
	"fmt"
	"strconv"

	myui "github.com/egoist/mygo/ui"
)

// searchPanelView is the card: a bar of boxes and the list under it.
func (st *State) searchPanelView(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Fill().Background(t.Background).Children(func() {
		st.searchBar(c)
		st.searchResultsView(c)
	})
}

// searchBar is the boxes: what to look for and where on one line, the
// choices and the button on the next.
func (st *State) searchBar(c *myui.Context) {
	t := c.Theme()
	myui.Column(c).Padding(12, 12, 4, 6).Shrink(0).Gap(6).Children(func() {
		myui.Row(c).Shrink(0).Gap(8).AlignItems(myui.Center).Children(func() {
			myui.SearchField(c.Key("search-text"), &st.SearchText).Placeholder(T("Search file contents…")).Grow(1).MinWidth(0).
				OnSubmit(func() {
					if !st.SearchRunning {
						st.Act.Do(st.Act.RunSearch)
					}
				})
			iconButton(c, iconClose, T("Close the search"), false).
				OnClick(func() { st.Act.Do(st.Act.CloseSearch) })
		})
		myui.Row(c).Shrink(0).Gap(8).AlignItems(myui.Center).Children(func() {
			myui.TextInput(c.Key("search-path"), &st.SearchPath).Placeholder(T("Folder to search")).
				Grow(2).MinWidth(0).FontSize(12)
			myui.TextInput(c.Key("search-types"), &st.SearchTypes).Placeholder(T("* or *.go")).
				Grow(1).MinWidth(0).FontSize(12)
		})
		myui.Row(c).Shrink(0).Gap(12).AlignItems(myui.Center).Children(func() {
			myui.Checkbox(c, &st.SearchCase, T("Case")).Checked(st.SearchCase)
			myui.Checkbox(c, &st.SearchHidden, T("Hidden")).Checked(st.SearchHidden)
			myui.PrimaryButton(c, T("Search")).Disabled(st.SearchRunning).OnClick(func() { st.Act.Do(st.Act.RunSearch) })
		})
		switch {
		case st.SearchRunning:
			myui.Text(c, T("Searching…")).FontSize(12).TextColor(t.TextMuted)
		case st.SearchNote != "":
			myui.Text(c, st.SearchNote).FontSize(12).TextColor(t.Text).
				SingleLine().Tooltip(st.SearchNote)
		}
	})
}

// searchResultsView is the lines the search found: the path and the line
// number in muted type, the line itself under it.
func (st *State) searchResultsView(c *myui.Context) {
	if len(st.SearchHits) == 0 {
		return
	}
	myui.Scroll(c).Grow(1).FillHeight().Children(func() {
		myui.Column(c).Padding(0, 8).Gap(2).Children(func() {
			for i, hit := range st.SearchHits {
				i, hit := i, hit
				row := listRow(c, "search-hit-"+strconv.Itoa(i), 42, i == st.SearchAt, func() {
					myui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						location := fmt.Sprintf("%s:%d", hit.Path, hit.Line)
						myui.Text(c, location).FontSize(10).TextColor(c.Theme().TextMuted).SingleLine().Tooltip(location)
						myui.Text(c, hit.Text).FontSize(12).SingleLine().Tooltip(hit.Text)
					})
				})
				row.OnClick(func() { st.Act.Do(func() { st.Act.OpenSearchHit(i) }) })
			}
		})
	})
}
