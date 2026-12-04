// lists_test.go holds the row menus of the panel's other views: each one
// brings a menu of its own, with the action a double click would take first
// and the row's own actions after it, and none of them is the panel's.
package ui

import (
	"fmt"
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// baseList is a state of the panel with nothing in it, which each test
// fills with the view it asks about.
func baseList(act Actions) *State {
	return &State{Act: act, Tabs: session.New(), PanelOpen: true, PanelDock: "left",
		SortBy: "name", MenuOpen: -1, MenuSub: -1}
}

// menuOf right clicks the row that says name and returns what the menu says,
// with mygo's line for a submenu's name and its own "-".
func menuOf(t *testing.T, st *State, name string) []string {
	t.Helper()
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c, st.PanelView, st.PanelDock, false) }, 400, 600)
	if err := tt.RightClick(name); err != nil {
		t.Fatalf("right clicking %q: %v", name, err)
	}
	return tt.Menu()
}

func isMenu(t *testing.T, what string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s's menu is %q, want %q", what, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s's menu is %q, want %q (item %d)", what, got, want, i)
		}
	}
}

func TestASnippetRowRunsOrDeletes(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := baseList(&idle{})
	st.PanelView = ViewSnippets
	st.Snippets = []store.Snippet{{Name: "deploy", Text: "make deploy"}}
	isMenu(t, "a snippet", menuOf(t, st, "deploy"),
		[]string{i18n.T("Run"), "-", i18n.T("Delete")})
}

func TestATriggerRowCanOnlyGo(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := baseList(&idle{})
	st.PanelView = ViewTriggers
	st.Triggers = []store.Trigger{{Name: "login", Pattern: "password:", Send: "hunter2"}}
	isMenu(t, "a trigger", menuOf(t, st, "login"), []string{i18n.T("Delete")})
}

func TestAHistoryRowRunsAgain(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := baseList(&idle{})
	st.PanelView = ViewHistory
	st.Tabs.Add(&session.Session{Host: store.Host{Name: "web01", Host: "10.0.0.1"}})
	st.History = []HistoryLine{{Key: "web01", Line: "git status"}}
	isMenu(t, "a history line", menuOf(t, st, "git status"), []string{i18n.T("Run")})
}

func TestAFileRowOpenDownloadsOrUploads(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := baseList(&idle{})
	st.PanelView = ViewFiles
	st.Tabs.Add(&session.Session{Host: store.Host{Host: "example.test"}})
	st.Files = Files{Path: "C:\\", Remote: true, Entries: []FileEntry{
		{Name: "notes.txt", Size: 10},
		{Name: "src", Dir: true},
	}}
	isMenu(t, "a file", menuOf(t, st, "notes.txt"),
		[]string{i18n.T("Open"), i18n.T("Download…"), i18n.T("Upload…"), i18n.T("Edit…")})
}

func TestOpenRemoteTextUsesEditor(t *testing.T) {
	act := &idle{}
	st := baseList(act)
	st.PanelView = ViewFiles
	st.Tabs.Add(&session.Session{Host: store.Host{Host: "example.test"}})
	st.Files = Files{Path: "/home", Remote: true, Entries: []FileEntry{{Name: "notes.txt"}}}
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c, ViewFiles, "left", false) }, 400, 600)
	if err := tt.RightClick("notes.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(T("Open")); err != nil {
		t.Fatal(err)
	}
	if act.edited != "/home/notes.txt" || act.down != "" {
		t.Fatalf("edited=%q downloaded=%q", act.edited, act.down)
	}
}

// TestNoListRowFallsBackToThePanelsMenu: right clicking a row of every view
// that lists things never shows the panel's own New session, which belongs
// to the space below the rows.
func TestNoListRowFallsBackToThePanelsMenu(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	cases := []struct {
		name string
		fill func(st *State)
		row  string
	}{
		{"snippets", func(st *State) {
			st.PanelView = ViewSnippets
			st.Snippets = []store.Snippet{{Name: "deploy", Text: "make deploy"}}
		}, "deploy"},
		{"triggers", func(st *State) {
			st.PanelView = ViewTriggers
			st.Triggers = []store.Trigger{{Name: "login", Pattern: "password:", Send: "x"}}
		}, "login"},
		{"history", func(st *State) {
			st.PanelView = ViewHistory
			st.Tabs.Add(&session.Session{Host: store.Host{Name: "web01", Host: "10.0.0.1"}})
			st.History = []HistoryLine{{Key: "web01", Line: "git status"}}
		}, "git status"},
		{"files", func(st *State) {
			st.PanelView = ViewFiles
			st.Tabs.Add(&session.Session{Host: store.Host{Host: "example.test"}})
			st.Files = Files{Path: "C:\\", Remote: true, Entries: []FileEntry{{Name: "notes.txt", Size: 10}}}
		}, "notes.txt"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			st := baseList(&idle{})
			c.fill(st)
			for _, item := range menuOf(t, st, c.row) {
				if item == T("New session (N)") {
					t.Fatalf("%s's row shows the panel's menu", c.name)
				}
			}
		})
	}
}

func TestFilesWithoutAnActiveSessionHideThePreviousListing(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.Files = Files{Path: "/home/me", Entries: []FileEntry{{Name: "previous.txt"}}}
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c, ViewFiles, "left", false) }, 400, 600)
	if !tt.HasText("Open a session first.") || tt.HasText("previous.txt") || tt.HasText("1 entry") {
		t.Fatalf("unexpected file panel without an active session: %v", tt.Texts())
	}
}

func TestSFTPFailureOffersRetryAndDetails(t *testing.T) {
	english(t)
	act := &idle{}
	st := baseList(act)
	st.Tabs.Add(&session.Session{Host: store.Host{Host: "example.test"}})
	const detail = "error receiving version packet from server: unexpected EOF"
	st.Files = Files{Path: "/home/me", Remote: true, SFTPFailed: true, Err: detail}
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c, ViewFiles, "left", false) }, 240, 450)
	if !tt.HasText("SFTP unavailable") || tt.HasText(detail) || tt.HasText("0 items") || tt.HasText("Upload here…") {
		t.Fatalf("unexpected SFTP failure panel: %v", tt.Texts())
	}
	if err := tt.Click("Error details"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(detail) {
		t.Fatalf("the original SFTP error is missing: %v", tt.Texts())
	}
	if err := tt.Click("Retry SFTP"); err != nil {
		t.Fatal(err)
	}
	if act.path != "/home/me" {
		t.Fatalf("retry opened %q", act.path)
	}
}

// TestTheFileListSaysHowManyAndWhich: the foot of the file view counts the
// entries, their size and where the chosen one sits among them, and a row
// carries the time it was written beside its size.
func TestTheFileListSaysHowManyAndWhich(t *testing.T) {
	english(t)
	st := baseList(&idle{})
	st.PanelView = ViewFiles
	st.Tabs.Add(&session.Session{Host: store.Host{Host: "example.test"}})
	st.Files = Files{Path: "/home/me", Selected: 2, Entries: []FileEntry{
		{Name: "Documents", Dir: true, When: "2026-11-23 15:16"},
		{Name: "notes.txt", Size: 10, When: "2026-11-20 09:41"},
		{Name: "shot.png", Size: 2048, When: "2026-11-24 16:05"},
	}}
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c, ViewFiles, "left", false) }, 400, 600)
	if !tt.HasText(fmt.Sprintf(i18n.T("%d items"), 3)) {
		t.Fatalf("the list does not count three: %v", tt.Texts())
	}
	if !tt.HasText("3/3") {
		t.Fatalf("the foot does not say the chosen one is the third: %v", tt.Texts())
	}
	if !tt.HasText("2026-11-20 09:41") {
		t.Fatalf("a row does not carry its time: %v", tt.Texts())
	}
}
