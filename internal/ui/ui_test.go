package ui

import (
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

func state(hosts ...store.Host) *State {
	return &State{Hosts: hosts, SortBy: "name"}
}

func labels(list []host) []string {
	out := make([]string, len(list))
	for i, h := range list {
		out[i] = h.Label()
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestHostsInSortsByName(t *testing.T) {
	st := state(
		store.Host{Name: "web", Host: "10.0.0.3"},
		store.Host{Name: "build", Host: "10.0.0.1"},
		store.Host{Name: "db", Host: "10.0.0.2"},
	)
	if got, want := labels(st.HostsIn()), []string{"build", "db", "web"}; !equal(got, want) {
		t.Fatalf("order is %v, want %v", got, want)
	}
	st.SortBy = "address"
	if got, want := labels(st.HostsIn()), []string{"build", "db", "web"}; !equal(got, want) {
		t.Fatalf("by address: %v, want %v", got, want)
	}
}

func TestHostsInSortsByAddress(t *testing.T) {
	st := state(
		store.Host{Name: "web", Host: "10.0.0.3", User: "root"},
		store.Host{Name: "aaa", Host: "10.0.0.9", User: "deploy"},
		store.Host{Name: "same", Host: "10.0.0.3", User: "ci", Port: 2222},
	)
	st.SortBy = "address"
	if got, want := labels(st.HostsIn()), []string{"web", "same", "aaa"}; !equal(got, want) {
		t.Fatalf("order is %v, want %v", got, want)
	}
}

func TestHostsInFilters(t *testing.T) {
	st := state(
		store.Host{Name: "prod-web", Host: "172.16.0.100", User: "root", Group: "test"},
		store.Host{Name: "build", Host: "10.0.0.21", User: "ci", Group: "dev"},
		store.Host{Name: "db", Host: "10.0.0.30", User: "postgres"},
	)
	cases := []struct {
		query string
		want  []string
	}{
		{"", []string{"build", "db", "prod-web"}},
		{"PROD", []string{"prod-web"}},
		{"  dev ", []string{"build"}},
		{"10.0.0", []string{"build", "db"}},
		{"postgres", []string{"db"}},
		{"nothing", nil},
	}
	for _, c := range cases {
		st.Query = c.query
		if got := labels(st.HostsIn()); !equal(got, c.want) {
			t.Errorf("query %q gave %v, want %v", c.query, got, c.want)
		}
	}
}

// A tag is what the filter matches, so a host saved with the word "prod"
// is found by it even when nothing else says so.
func TestHostsInFiltersByTag(t *testing.T) {
	st := state(
		store.Host{Name: "web", Host: "10.0.0.1", Tags: []string{"prod", "nginx"}},
		store.Host{Name: "db", Host: "10.0.0.2", Tags: []string{"Dev"}},
		store.Host{Name: "lab", Host: "10.0.0.3"},
	)
	cases := []struct {
		query string
		want  []string
	}{
		{"prod", []string{"web"}},
		{"NGINX", []string{"web"}},
		{"dev", []string{"db"}},
		{"10.0.0", []string{"db", "lab", "web"}},
		{"staging", nil},
	}
	for _, c := range cases {
		st.Query = c.query
		if got := labels(st.HostsIn()); !equal(got, c.want) {
			t.Errorf("query %q gave %v, want %v", c.query, got, c.want)
		}
	}
}

func TestHostsInSkipsNothing(t *testing.T) {
	st := state()
	if got := st.HostsIn(); len(got) != 0 {
		t.Fatalf("no hosts gave %d", len(got))
	}
}

func TestPanelMenuTicksTheButtonsThatAreOn(t *testing.T) {
	off := [railButtonCount]bool{ViewSessions: true}
	st := &State{PanelOpen: true, PanelDock: "left-top", RailOff: off}
	items := st.panelMenu()
	var hosts, sessions, at, reset string
	for _, it := range items {
		switch {
		case it.label == "Saved connections":
			hosts = tick(it)
		case it.label == "Sessions":
			sessions = tick(it)
		case it.label == "Left top":
			at = it.label
		case it.label == "Reset active layout":
			reset = it.label
		}
	}
	if hosts != "on" {
		t.Errorf("Saved connections is %q while its button is on", hosts)
	}
	if sessions != "off" {
		t.Errorf("Sessions is %q while its button is off", sessions)
	}
	if at != "" {
		t.Error("the submenu still lists the places the panel can sit")
	}
	if reset == "" {
		t.Error("the submenu has no Reset active layout")
	}
	if last := items[len(items)-1]; last.label != "Reset active layout" {
		t.Errorf("the submenu ends on %q, want Reset active layout", last.label)
	}
}

// tick is how a checkbox reads: on when ticked, off when not.
func tick(it menuItem) string {
	if it.checked {
		return "on"
	}
	return "off"
}

// mark is how a radio item reads: on while it shows what is the case.
func mark(it menuItem) string {
	switch {
	case it.radio && it.checked:
		return "on"
	case it.radio:
		return "off"
	}
	return ""
}

func TestGroupPath(t *testing.T) {
	cases := []struct {
		group string
		want  []string
	}{
		{"", nil},
		{"dev", []string{"dev"}},
		{"dev>web", []string{"dev", "web"}},
		{" dev > web > prod ", []string{"dev", "web", "prod"}},
		{"dev>>web", []string{"dev", "web"}},
	}
	for _, c := range cases {
		got := GroupPath(c.group)
		if !equal(got, c.want) {
			t.Errorf("group %q became %v, want %v", c.group, got, c.want)
		}
	}
}

// "dev>web" is a level inside dev, not a group of its own, so the tree has
// one top level and one below it.
func TestGroupTree(t *testing.T) {
	list := []host{
		{Host: "a", Group: "test"},
		{Host: "b", Group: "dev"},
		{Host: "c"},
		{Host: "d", Group: "test"},
		{Host: "e", Group: "dev>web"},
		{Host: "f", Group: "dev>web>inner"},
	}
	root := groupTree(list)
	if len(root.Kids) != 2 || root.Kids[0].Label != "dev" || root.Kids[1].Label != "test" {
		t.Fatalf("top level is %v", root.Kids)
	}
	if len(root.Hosts) != 1 || root.Hosts[0].Host != "c" {
		t.Fatalf("the ungrouped hosts are %v", root.Hosts)
	}
	dev := root.Kids[0]
	if dev.Key != "dev" || dev.Count() != 3 {
		t.Fatalf("dev is %q with %d hosts", dev.Key, dev.Count())
	}
	if len(dev.Hosts) != 1 || dev.Hosts[0].Host != "b" {
		t.Fatalf("dev holds %v", dev.Hosts)
	}
	web := dev.Kids[0]
	if web.Key != "dev>web" || web.Label != "web" || web.Count() != 2 {
		t.Fatalf("web is %+v", web)
	}
	if inner := web.Kids[0]; inner.Key != "dev>web>inner" || len(inner.Hosts) != 1 {
		t.Fatalf("inner is %+v", inner)
	}
	if test := root.Kids[1]; test.Count() != 2 {
		t.Fatalf("test holds %d hosts", test.Count())
	}
}

// A move-to menu lists every group in tree order, deepest ones included.
func TestGroupChoices(t *testing.T) {
	list := []host{
		{Host: "a", Group: "prod>web"},
		{Host: "b", Group: "lab"},
		{Host: "c", Group: "prod>db"},
		{Host: "d"},
	}
	got := GroupChoices(list)
	want := []string{"lab", "prod", "prod>db", "prod>web"}
	if !equal(got, want) {
		t.Fatalf("choices are %v, want %v", got, want)
	}
	if got := GroupChoices([]host{{Host: "x"}}); len(got) != 0 {
		t.Fatalf("ungrouped hosts gave %v", got)
	}
}

// Ungrouping "prod>web" leaves its hosts in "prod" and the ones below it
// there too, case aside on the way.
func TestUngroupHosts(t *testing.T) {
	list := []store.Host{
		{Name: "a", Group: "prod>web"},
		{Name: "b", Group: "Prod>Web>old"},
		{Name: "c", Group: "prod>db"},
		{Name: "d", Group: "prodwebbing"},
		{Name: "e"},
	}
	got, moved := UngroupHosts(list, "prod>web")
	if !moved {
		t.Fatal("nothing moved")
	}
	want := []string{"prod", "prod>old", "prod>db", "prodwebbing", ""}
	for i := range want {
		if got[i].Group != want[i] {
			t.Errorf("%s is in %q, want %q", got[i].Name, got[i].Group, want[i])
		}
	}
	if list[0].Group != "prod>web" {
		t.Fatal("the list itself was changed")
	}
	// A top level group has no parent to go back to: its hosts are loose.
	got, _ = UngroupHosts(list, "prod")
	// b is in "Prod>Web>old", so under prod it is "Web>old"; the case is
	// the user's and is left alone.
	if got[0].Group != "web" || got[1].Group != "Web>old" || got[2].Group != "db" {
		t.Errorf("ungrouping prod gave %q, %q and %q", got[0].Group, got[1].Group, got[2].Group)
	}
	if got[4].Group != "" {
		t.Errorf("the loose host moved to %q", got[4].Group)
	}
	if _, moved := UngroupHosts(list, ""); moved {
		t.Error("the root moved something")
	}
}

func TestGroupTreeSkipsEmpty(t *testing.T) {
	root := groupTree([]host{{Host: "a"}, {Host: "b"}})
	if len(root.Kids) != 0 || len(root.Hosts) != 2 {
		t.Fatalf("ungrouped hosts gave %v", root.Kids)
	}
	if got := groupTree(nil); len(got.Kids) != 0 {
		t.Fatalf("no hosts gave %v", got.Kids)
	}
}

// TestTheBandFollowsTheProgram: a shell that names itself names the band
// as well as the tab, so the two titles never disagree.
func TestTheBandFollowsTheProgram(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	s := &session.Session{Host: store.Host{Name: "box", Host: "10.0.0.1", User: "root"}}
	st := &State{Tabs: session.New()}
	st.Tabs.Add(s)
	if got := st.TitleText(); got != "box — root@10.0.0.1:22" {
		t.Fatalf("the band says %q with no title set", got)
	}
	s.SetTitle("root@box: ~/src")
	if got := st.TitleText(); got != "root@box: ~/src" {
		t.Fatalf("the band says %q", got)
	}
	if got := st.TitleText(); got != "root@box: ~/src" {
		t.Fatalf("the band says %q", got)
	}
	s.SetName("deploy")
	if got := st.TitleText(); got != "deploy" {
		t.Fatalf("the band says %q after renaming", got)
	}
	s.SetName("")
	s.SetTitle("")
	if got := st.TitleText(); got != "box — root@10.0.0.1:22" {
		t.Fatalf("the band fell back to %q", got)
	}
}

func TestTheBandSaysItIsRetrying(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("zh")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, Tabs: session.New()}
	s := &session.Session{Host: store.Host{Name: "box", Host: "10.0.0.1", User: "root", Port: 22}}
	st.Tabs.Add(s)
	if got := st.TitleText(); got != "box — root@10.0.0.1:22" {
		t.Fatalf("the band says %q", got)
	}
	s.SetRetrying(2)
	if got := st.TitleText(); got != "重连中（2） — box — root@10.0.0.1:22" {
		t.Fatalf("the band says %q while retrying", got)
	}
	s.SetRetrying(0)
	if got := st.TitleText(); got != "box — root@10.0.0.1:22" {
		t.Fatalf("the band says %q after the retry", got)
	}
}
