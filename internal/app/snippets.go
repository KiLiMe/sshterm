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
			a.Invalidate()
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
// to run.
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

// hostForwards is the form's tunnels as the host keeps them: the addresses
// trimmed, and the rest of each tunnel taken as the row has it — its name,
// whether it is a proxy, which side listens and whether it opens with the
// session. Only the addresses are the form's to check: a row the user added
// and left alone says nothing and is dropped, and a proxy names no target, so
// only the side that listens has to be filled in.
func (a *App) hostForwards() []store.Forward {
	var out []store.Forward
	for _, f := range a.Form.Forwards {
		f.Listen, f.To = strings.TrimSpace(f.Listen), strings.TrimSpace(f.To)
		if f.Listen == "" || (f.To == "" && !f.SOCKS) {
			continue
		}
		out = append(out, f)
	}
	return out
}
