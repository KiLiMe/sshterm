package ui

import (
	"sort"
	"sshterm/internal/store"
	"strconv"
	"strings"
)

// HostsIn returns the saved hosts filtered by the panel's query, in the
// panel's order. The panel asks for this every frame, so the answer is kept
// until the query, the order or the hosts change: the list is not the caller's
// to change.
func (st *State) HostsIn() []host {
	key := st.Query + "\x00" + st.SortBy + "\x00" + strconv.Itoa(len(st.Hosts)) +
		"\x00" + strconv.Itoa(st.hostsSeq)
	if st.hostsKey == key {
		return st.hostsCache
	}
	st.hostsKey, st.hostsCache = key, st.hostsOnQuery()
	return st.hostsCache
}

// InvalidateHosts drops the list the panel drew when the hosts changed
// without changing in number: a renamed host, a moved group, a new colour.
// Adding and removing hosts is noticed by HostsIn itself.
func (st *State) InvalidateHosts() { st.hostsSeq++ }

func (st *State) hostsOnQuery() []host {
	q := strings.ToLower(strings.TrimSpace(st.Query))
	out := make([]host, 0, len(st.Hosts))
	for _, h := range st.Hosts {
		if q == "" || strings.Contains(strings.ToLower(h.Label()), q) ||
			strings.Contains(strings.ToLower(h.ID()), q) ||
			strings.Contains(strings.ToLower(h.Group), q) ||
			hasTag(h.Tags, q) {
			out = append(out, h)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if st.SortBy == "name" {
			return strings.ToLower(out[i].Label()) < strings.ToLower(out[j].Label())
		}
		// By address: the host first, so the order does not change with
		// the user, then the port.
		hi, hj := strings.ToLower(out[i].Host), strings.ToLower(out[j].Host)
		if hi != hj {
			return hi < hj
		}
		return out[i].DialPort() < out[j].DialPort()
	})
	return out
}

// hasTag is whether one of the host's tags holds q, which is already
// lower case.
func hasTag(tags []string, q string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), q) {
			return true
		}
	}
	return false
}

// GroupPath cuts a group name into its levels, so that "dev>web" is a
// group "web" inside "dev". Spaces around a level are not part of it, and
// empty levels are dropped: "dev>>web" is the same group.
func GroupPath(g string) []string {
	var out []string
	for _, part := range strings.Split(g, ">") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// DockName is the place a saved name means: the whole height on the left,
// beside the rail, for an empty or unknown one, since the rail is on the
// left and the panel it opens belongs beside it.

// GroupChoices is every group these hosts are in, by full path and in tree
// order, which is what a "move to" submenu lists.
func GroupChoices(list []host) []string {
	var out []string
	var walk func(n *groupNode)
	walk = func(n *groupNode) {
		for _, k := range n.Kids {
			out = append(out, k.Key)
			walk(k)
		}
	}
	walk(groupTree(list))
	return out
}

// UngroupHosts lifts the hosts of a group, and of everything below it,
// one level up: "prod>web" and "prod>web>old" both become "prod", and a top
// level group's hosts become ungrouped. It says whether anything moved.
func UngroupHosts(list []store.Host, key string) ([]store.Host, bool) {
	path := GroupPath(key)
	if len(path) == 0 {
		return list, false
	}
	// The hosts of a group go to its parent, and the levels below it come
	// along: "prod>web>old" becomes "prod>old" when web is dissolved.
	parent := path[: len(path)-1 : len(path)-1]
	out := append([]store.Host(nil), list...)
	moved := false
	for i, h := range out {
		p := GroupPath(h.Group)
		if len(p) < len(path) {
			continue
		}
		same := true
		for j := range path {
			if !strings.EqualFold(p[j], path[j]) {
				same = false
				break
			}
		}
		if !same {
			continue
		}
		out[i].Group = strings.Join(append(append([]string(nil), parent...), p[len(path):]...), ">")
		moved = true
	}
	return out, moved
}

// groupNode is one level of the session tree: the hosts saved in it and the
// groups below it.
type groupNode struct {
	Key   string // "dev>web", the path it is found by
	Label string // "web", what the row says
	Hosts []host
	Kids  []*groupNode
}

// Count is how many hosts the group holds, its own and its levels' below.
func (n *groupNode) Count() int {
	total := len(n.Hosts)
	for _, k := range n.Kids {
		total += k.Count()
	}
	return total
}

// groupTree arranges hosts into the tree their group names describe. The
// hosts keep the order they came in, and every level is sorted by label.
func groupTree(list []host) *groupNode {
	root := &groupNode{}
	for _, h := range list {
		node := root
		for _, level := range GroupPath(h.Group) {
			key := level
			if node.Key != "" {
				key = node.Key + ">" + level
			}
			next := node.kid(key)
			if next == nil {
				next = &groupNode{Key: key, Label: level}
				node.Kids = append(node.Kids, next)
			}
			node = next
		}
		if node == root {
			root.Hosts = append(root.Hosts, h)
		} else {
			node.Hosts = append(node.Hosts, h)
		}
	}
	root.sortKids()
	return root
}

// kid is the child group with this key, or nil.
func (n *groupNode) kid(key string) *groupNode {
	for _, k := range n.Kids {
		if k.Key == key {
			return k
		}
	}
	return nil
}

// sortKids sorts the levels below this one, by label, case aside.
func (n *groupNode) sortKids() {
	sort.SliceStable(n.Kids, func(i, j int) bool {
		return strings.ToLower(n.Kids[i].Label) < strings.ToLower(n.Kids[j].Label)
	})
	for _, k := range n.Kids {
		k.sortKids()
	}
}

// DialogName is the dialog the window shows, if any.
