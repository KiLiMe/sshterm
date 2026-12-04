package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"

	myui "github.com/egoist/mygo/ui"
)

// TestTheGearSplitsThePane: the gear's first item leaves an empty pane under
// this one, and the empty pane's own button is where a view goes into it
// (ADR-28). Splitting an empty pane makes no sense, so its gear has no item
// for it.
func TestTheGearSplitsThePane(t *testing.T) {
	english(t)

	st := &State{
		Act: &idle{}, Tabs: session.New(), WindowW: 900, WindowH: 600,
		MenuOpen: -1, MenuSub: -1,
		DockLeft: panes(ViewHosts),
		Hosts:    []store.Host{{Name: "web01", Host: "10.0.0.1"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	if err := tt.Click(i18n.T("Panel options")); err != nil {
		t.Fatalf("the gear is not in the heading: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(i18n.T("Split the pane")); err != nil {
		t.Fatalf("the split is not in the gear's menu: %v", err)
	}
	tt.Frame()
	left := st.Docks()["left"]
	if len(left) != 2 || len(left[0]) != 1 || left[0][0] != "hosts" || len(left[1]) != 0 {
		t.Fatalf("the left dock is %v, want the hosts over an empty pane", left)
	}
	if !tt.HasText(i18n.T("An empty pane")) {
		t.Errorf("the empty pane says nothing, texts were %q", tt.Texts())
	}

	if err := tt.Click(i18n.T("Add a panel")); err != nil {
		t.Fatalf("the empty pane offers no panel to add: %v", err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem(i18n.T("Files")); err != nil {
		t.Fatalf("the files are not in the empty pane's list: %v", err)
	}
	tt.Frame()
	if left := st.Docks()["left"]; len(left) != 2 || left[1][0] != "files" {
		t.Fatalf("the left dock is %v, want the files in the empty pane", left)
	}
	if !st.Shown(ViewFiles) || st.DockOf(ViewFiles) != "left" {
		t.Errorf("the files show %v on the %q", st.Shown(ViewFiles), st.DockOf(ViewFiles))
	}
}

// TestAnEmptyPaneCanBeClosed: the button of a pane with no tab in it takes
// the pane away and leaves the docks as they were.
func TestAnEmptyPaneCanBeClosed(t *testing.T) {
	english(t)

	st := &State{
		Act: &idle{}, Tabs: session.New(), WindowW: 900, WindowH: 600,
		MenuOpen: -1, MenuSub: -1,
		DockLeft: []pane{{Views: []int{ViewHosts}}, {}},
		Hosts:    []store.Host{{Name: "web01", Host: "10.0.0.1"}},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.view(c) }, 900, 600)
	tt.Frame()
	if err := tt.Click(i18n.T("Close the pane")); err != nil {
		t.Fatalf("the empty pane has no button to close it: %v", err)
	}
	tt.Frame()
	if left := st.Docks()["left"]; len(left) != 1 || left[0][0] != "hosts" {
		t.Fatalf("the left dock is %v, want the hosts alone", left)
	}
}

// TestATabMovesAlongItsStrip: a tab dragged over another takes its place in
// the same pane, and the tab that was in front stays in front (ADR-28 keeps
// the room with the pane, so nothing moves but the order).
func TestATabMovesAlongItsStrip(t *testing.T) {
	st := &State{
		Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1,
		DockLeft: []pane{{Views: []int{ViewHosts, ViewFiles, ViewSessions}, Active: 1}},
	}
	st.moveTab("left", 0, 1, 2)
	if got, want := st.DockLeft[0].Views, []int{ViewHosts, ViewSessions, ViewFiles}; !sameInts(got, want) {
		t.Errorf("the strip is %v, want %v", got, want)
	}
	if st.DockLeft[0].Active != 2 {
		t.Errorf("the tab in front is %d, want the one that was dragged along", st.DockLeft[0].Active)
	}
	st.moveTab("left", 0, 2, 0)
	if got, want := st.DockLeft[0].Views, []int{ViewFiles, ViewHosts, ViewSessions}; !sameInts(got, want) {
		t.Errorf("the strip is %v, want %v", got, want)
	}
	if st.DockLeft[0].Active != 0 {
		t.Errorf("the tab in front is %d, want 0", st.DockLeft[0].Active)
	}
	// A tab does not leave its pane: the docks are as they were.
	if len(st.DockLeft) != 1 || len(st.DockRight) != 0 {
		t.Errorf("the docks are %v and %v, want one pane on the left", st.DockLeft, st.DockRight)
	}
}

// TestTheWeightsOfOlderSettingsFindTheirPanes: settings written before panes
// kept their rooms by place hold a weight under the view's name; reading them
// lays the docks out the way they were dragged (ADR-28).
func TestTheWeightsOfOlderSettingsFindTheirPanes(t *testing.T) {
	st := &State{
		Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1,
		DockWeights: map[string]float32{"hosts": 3, "sessions": 1},
	}
	st.RestoreDocks([][]string{{"hosts"}, {"files"}}, [][]string{{"sessions"}}, nil)
	st.SyncPanels()
	if st.DockWeights[dockKey("left", 0)] != 3 || st.DockWeights[dockKey("right", 0)] != 1 {
		t.Errorf("the weights are %v, want the hosts' share on the first left pane", st.DockWeights)
	}
	if _, ok := st.DockWeights["hosts"]; ok {
		t.Errorf("the old name is still in the weights: %v", st.DockWeights)
	}
	// A pane the settings said nothing about takes an equal part.
	if _, ok := st.DockWeights[dockKey("left", 1)]; ok {
		t.Errorf("the second pane got a weight of its own: %v", st.DockWeights)
	}
}

// TestAPaneMovesToTheOtherSide: the gear's move takes the whole pane, tabs
// and room with it.
func TestAPaneMovesToTheOtherSide(t *testing.T) {
	st := &State{
		Act: &idle{}, Tabs: session.New(), MenuOpen: -1, MenuSub: -1,
		DockLeft: []pane{{Views: []int{ViewHosts, ViewFiles}}},
		DockRight: []pane{
			{Views: []int{ViewSessions}},
		},
	}
	st.movePane("left", 0, "right")
	if len(st.DockLeft) != 0 {
		t.Fatalf("the left dock still holds %v", st.DockLeft)
	}
	right := st.Docks()["right"]
	if len(right) != 2 || right[1][0] != "hosts" || right[1][1] != "files" {
		t.Fatalf("the right dock is %v, want the sessions over the moved pane", right)
	}
	if !st.Shown(ViewFiles) || st.DockOf(ViewFiles) != "right" {
		t.Errorf("the files show %v on the %q", st.Shown(ViewFiles), st.DockOf(ViewFiles))
	}
}

// sameInts says whether two lists of views hold the same numbers in order.
func sameInts(x, y []int) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}
