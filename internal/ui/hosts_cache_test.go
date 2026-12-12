package ui

import (
	"slices"
	"testing"
)

func TestTheHostListIsKeptUntilTheHostsChange(t *testing.T) {
	st := &State{}
	st.Hosts = []host{{Name: "web", Host: "10.0.0.1"}, {Name: "db", Host: "10.0.0.2"}}
	first := st.HostsIn()
	if len(first) != 2 {
		t.Fatalf("both hosts, got %d", len(first))
	}
	if again := st.HostsIn(); &again[0] != &first[0] {
		t.Fatal("the list was built again for the same question")
	}
	st.Query = "web"
	if got := st.HostsIn(); len(got) != 1 || got[0].Name != "web" {
		t.Fatalf("the query, got %v", labels(got))
	}
	st.Query = ""
	if got := st.HostsIn(); len(got) != 2 {
		t.Fatalf("the query dropped, got %v", labels(got))
	}
	// A host added is noticed without a word: the count is part of the key.
	st.Hosts = append(st.Hosts, host{Name: "build", Host: "10.0.0.3"})
	if got := st.HostsIn(); len(got) != 3 {
		t.Fatalf("the third host, got %v", labels(got))
	}
	// A host renamed changes no count, so it has to be said.
	st.Hosts[0].Name = "zzz"
	if got := st.HostsIn(); got[0].Name == "zzz" {
		t.Fatal("the kept list should still have the old name")
	}
	st.InvalidateHosts()
	if got := st.HostsIn(); len(got) != 3 || got[0].Name != "zzz" {
		t.Fatalf("after InvalidateHosts, got %v", labels(got))
	}
}

// TestThePanelSkipsAShellThisMachineNoLongerHas: a row probing hid is in the
// file but not in the panel, and it comes back the moment it is not hidden.
func TestThePanelSkipsAShellThisMachineNoLongerHas(t *testing.T) {
	st := &State{}
	st.Hosts = []host{
		{Name: "bash", Host: "", Protocol: "shell", Command: "/bin/bash", Discovered: true},
		{Name: "zsh", Host: "", Protocol: "shell", Command: "/bin/zsh", Discovered: true, Hidden: true},
		{Name: "web", Host: "10.0.0.1"},
	}
	if got := labels(st.HostsIn()); !slices.Equal(got, []string{"bash", "web"}) {
		t.Fatalf("the panel lists %v, want the hidden shell left out", got)
	}
	st.Hosts[1].Hidden = false
	st.InvalidateHosts()
	if got := labels(st.HostsIn()); !slices.Equal(got, []string{"bash", "zsh", "web"}) {
		t.Fatalf("the panel lists %v, want the shell back", got)
	}
}
