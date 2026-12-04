package store

import "encoding/json"

// DockOrder is what one dock shows: the panes top first, each as the views it
// holds as tabs. It is how the settings keep ui.State's panes, which the
// window itself spells in its own type.
type DockOrder [][]string

// UnmarshalJSON reads a dock, and the flat list the settings kept while a
// dock's views stood one above the other: every view was a pane of its own
// then, which is what a flat list means (ADR-28).
func (d *DockOrder) UnmarshalJSON(body []byte) error {
	var panes [][]string
	if err := json.Unmarshal(body, &panes); err == nil {
		*d = panes
		return nil
	}
	var flat []string
	if err := json.Unmarshal(body, &flat); err != nil {
		return err
	}
	out := make(DockOrder, len(flat))
	for i, name := range flat {
		out[i] = []string{name}
	}
	*d = out
	return nil
}
