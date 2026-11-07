package app

import (
	"log"
	"strings"

	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// loadSnippets reads the saved snippets, which the panel's snippet view
// lists.
func (a *App) loadSnippets() {
	f, err := store.LoadSnippets()
	if err != nil {
		log.Printf("snippets: %v", err)
	}
	a.Snippets = f.Snippets
}

// saveSnippets writes the snippets back.
func (a *App) saveSnippets() {
	if err := store.SaveSnippets(store.SnippetsFile{Snippets: a.Snippets}); err != nil {
		log.Printf("save snippets: %v", err)
	}
}

// AddSnippet keeps a snippet and answers where it landed, -1 when the name
// or the text was empty.
func (a *App) AddSnippet(name, text string) int {
	name, text = strings.TrimSpace(name), strings.TrimSpace(text)
	if name == "" || text == "" {
		return -1
	}
	for i := range a.Snippets {
		if a.Snippets[i].Name == name {
			a.Snippets[i].Text = text
			a.saveSnippets()
			return i
		}
	}
	a.Snippets = append(a.Snippets, store.Snippet{Name: name, Text: text})
	a.saveSnippets()
	a.Invalidate()
	return len(a.Snippets) - 1
}

// DeleteSnippet forgets the snippet at i, and the panel shows the rest.
func (a *App) DeleteSnippet(i int) {
	if i < 0 || i >= len(a.Snippets) {
		return
	}
	a.Snippets = append(a.Snippets[:i:i], a.Snippets[i+1:]...)
	a.saveSnippets()
	a.Invalidate()
}

// RunSnippet types the snippet at i into the session in front, as a command:
// a snippet that does not end with a line break gets one, since it is meant
// to run. With broadcasting on, it runs on every server the panes show.
func (a *App) RunSnippet(i int) {
	if i < 0 || i >= len(a.Snippets) {
		return
	}
	s := a.Tabs.Active()
	if s == nil || s.Term == nil {
		return
	}
	text := a.Snippets[i].Text
	if !strings.HasSuffix(text, "\n") {
		text += "\r"
	}
	s.Term.Send([]byte(strings.ReplaceAll(text, "\n", "\r")))
	a.Invalidate()
}

// snippetState is the panel's snippets, as a tool sees it.
func (a *App) snippetState() []map[string]any {
	out := make([]map[string]any, 0, len(a.Snippets))
	for i, sn := range a.Snippets {
		out = append(out, map[string]any{"index": i, "name": sn.Name, "text": sn.Text})
	}
	return out
}

var _ ui.Actions = (*App)(nil)

// hostForwards is the form's tunnels, both addresses filled in: an empty
// row is one the user added and left alone, and it says nothing.
func (a *App) hostForwards() []store.Forward {
	var out []store.Forward
	for _, f := range a.Form.Forwards {
		listen, to := strings.TrimSpace(f.Listen), strings.TrimSpace(f.To)
		if listen == "" || to == "" {
			continue
		}
		out = append(out, store.Forward{Listen: listen, To: to})
	}
	return out
}
