package ui

import (
	"testing"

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

func TestGroups(t *testing.T) {
	list := []host{
		{Host: "a", Group: "test"},
		{Host: "b", Group: "dev"},
		{Host: "c"},
		{Host: "d", Group: "test"},
	}
	got := groups(list)
	if len(got) != 2 || got[0] != "dev" || got[1] != "test" {
		t.Fatalf("groups are %v, want dev then test", got)
	}
	if got := groups(nil); len(got) != 0 {
		t.Fatalf("no hosts gave %v", got)
	}
}

func TestGroupsSkipEmpty(t *testing.T) {
	got := groups([]host{{Host: "a"}, {Host: "b"}})
	if len(got) != 0 {
		t.Fatalf("ungrouped hosts gave %v", got)
	}
}
