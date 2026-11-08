package ui

import (
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// TestHostRowsAreNotDoubled: a host saved without a group is one row. The
// tree drew it, and the loose list drew it again under "Ungrouped".
func TestHostRowsAreNotDoubled(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{
		Act:       &idle{},
		Tabs:      session.New(),
		PanelOpen: true,
		Hosts: []store.Host{
			{Name: "console", Protocol: "serial", Serial: "COM3"},
			{Name: "web01", Host: "10.0.0.1", Group: "prod>web"},
		},
	}
	tt := myui.NewTester(func(c *myui.Context) { st.panel(c) }, 400, 600)
	tt.Frame()
	rows := map[string]int{}
	for _, s := range tt.Texts() {
		rows[s]++
	}
	if rows["console"] != 1 || rows["web01"] != 1 {
		t.Fatalf("rows came out as %v", rows)
	}
}
