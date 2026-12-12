package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// TestTheSearchCardSearchesWhatItsBoxesSay: the card draws its boxes, and
// the button runs the search the app holds.
func TestTheSearchCardSearchesWhatItsBoxesSay(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SearchOpen: true, SearchPath: "C:\\src", SearchAt: -1}
	tt := myui.NewTester(func(c *myui.Context) { st.searchPanelView(c) }, 900, 600)
	for _, s := range []string{"Case", "Hidden", "Search"} {
		if !tt.HasText(i18n.T(s)) {
			t.Fatalf("the card has no %q: %q", s, tt.Texts())
		}
	}
	r, ok := tt.Find(i18n.T("Search"))
	if !ok {
		t.Fatal("no search button")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if !act.searched {
		t.Fatal("the button did not run the search")
	}
}

// TestTheSearchResultsOpenTheFileTheyName: a hit is a path, a line and the
// line itself; clicking it asks for the file.
func TestTheSearchResultsOpenTheFileTheyName(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	act := &idle{}
	st := &State{Act: act, Tabs: session.New(), SearchOpen: true, SearchAt: -1,
		SearchHits: []store.SearchHit{{Path: "C:\\src\\main.go", Line: 12, Text: "func main() {"}}}
	tt := myui.NewTester(func(c *myui.Context) { st.searchResultsView(c) }, 600, 400)
	hit := "func main() {"
	if !tt.HasText(hit) {
		t.Fatalf("no hit row: %q", tt.Texts())
	}
	r, ok := tt.Find(hit)
	if !ok {
		t.Fatal("no hit")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if act.searchHit == nil || *act.searchHit != 0 {
		t.Fatal("the row did not ask to open the first search hit")
	}
}

func TestFileSearchClosesWithEscape(t *testing.T) {
	act := &idle{searchedOpen: true}
	st := &State{Act: act, Tabs: session.New(), SearchOpen: true, MenuOpen: -1, MenuSub: -1}
	tt := myui.NewTester(func(c *myui.Context) { View(c, st) }, 640, 480)
	tt.Key(0, myui.KeyEscape)
	if act.searchedOpen {
		t.Fatal("Escape did not close file search")
	}
}
