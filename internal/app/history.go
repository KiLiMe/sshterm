// history.go keeps the lines typed into a session, so the panel can offer
// them back: the shell's own history lives over there, and this one lives
// here, for every session at once.
package app

import (
	"log"
	"strings"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// historyMax is how many lines a session keeps: enough to search back
// through, small enough that the file stays a file.
const historyMax = 500

// recordInput takes the bytes on their way to a server and keeps the lines
// they end. It runs on the terminal's goroutine, so the list is behind a
// lock, and the file is written once per line.
func (a *App) recordInput(s *session.Session, b []byte) {
	key := s.ID()
	a.histMu.Lock()
	if a.history == nil {
		a.history = map[string][]string{}
	}
	if a.typing == nil {
		a.typing = map[string][]byte{}
	}
	changed := false
	line := append(a.typing[key], b...)
	// A backspace takes back the byte before it, the way the server would
	// have; anything else that is not a plain character is dropped when the
	// line is kept.
	line = applyBackspaces(line)
	for i := 0; i < len(line); i++ {
		if line[i] != '\r' && line[i] != '\n' {
			continue
		}
		text := strings.TrimSpace(string(line[:i]))
		line = line[i+1:]
		i = -1
		if text == "" || isControl(text) {
			continue
		}
		list := a.history[key]
		if len(list) > 0 && list[len(list)-1] == text {
			continue
		}
		list = append(list, text)
		if len(list) > historyMax {
			list = list[len(list)-historyMax:]
		}
		a.history[key] = list
		changed = true
	}
	a.typing[key] = line
	if changed {
		a.saveHistory()
	}
	a.histMu.Unlock()
	if changed {
		a.Do(a.RefreshHistory)
	}
}

// RefreshHistory fills the panel's history view from the session in front.
// It belongs on the UI thread.
func (a *App) RefreshHistory() {
	a.State.History = a.HistoryView(a.State.HistoryQuery)
	a.Invalidate()
}

// SendHistory types a line into the session in front, which is what a
// double click in the history view does.
func (a *App) SendHistory(line string) { a.SendLine(line) }

// applyBackspaces drops the byte a backspace would have deleted.
func applyBackspaces(b []byte) []byte {
	var out []byte
	for _, ch := range b {
		switch ch {
		case 0x7f, 0x08:
			if len(out) > 0 {
				out = out[:len(out)-1]
			}
		default:
			out = append(out, ch)
		}
	}
	return out
}

// isControl is a line of escape sequences or of typed keys, which is not
// something to offer back.
func isControl(text string) bool {
	for _, r := range text {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// saveHistory writes the lines to the file. The caller holds histMu.
func (a *App) saveHistory() {
	if err := store.SaveHistory(a.history); err != nil {
		log.Printf("history: %v", err)
	}
}

// loadHistory reads what the last run kept.
func (a *App) loadHistory() {
	lines, err := store.LoadHistory()
	if err != nil {
		log.Printf("history: %v", err)
		return
	}
	a.histMu.Lock()
	a.history = lines
	a.histMu.Unlock()
}

// HistoryView is what the panel lists: the lines of the session in front,
// newest first, narrowed by query.
func (a *App) HistoryView(query string) []ui.HistoryLine {
	s := a.Tabs.Active()
	if s == nil {
		return nil
	}
	key := s.ID()
	a.histMu.Lock()
	list := append([]string(nil), a.history[key]...)
	a.histMu.Unlock()
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]ui.HistoryLine, 0, len(list))
	for i := len(list) - 1; i >= 0; i-- {
		if q != "" && !strings.Contains(strings.ToLower(list[i]), q) {
			continue
		}
		out = append(out, ui.HistoryLine{Key: key, Line: list[i]})
	}
	return out
}

// ClearHistory forgets the lines of the session in front.
func (a *App) ClearHistory() {
	s := a.Tabs.Active()
	if s == nil {
		return
	}
	a.histMu.Lock()
	delete(a.history, s.ID())
	a.histMu.Unlock()
	a.saveHistory()
	a.Invalidate()
}

// SendLine types a line into the session in front, the way the keyboard
// would.
func (a *App) SendLine(line string) {
	s := a.Tabs.Active()
	if s == nil || s.Term == nil {
		return
	}
	s.Term.Send([]byte(line + "\r"))
}

// historyState is the lines as the control interface reports them.
func historyState(lines []ui.HistoryLine) []map[string]any {
	out := make([]map[string]any, 0, len(lines))
	for _, l := range lines {
		out = append(out, map[string]any{"session": l.Key, "line": l.Line})
	}
	return out
}
