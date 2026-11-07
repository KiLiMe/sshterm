// triggers.go is the output side of automation: a session's output is read
// line by line, and a trigger's pattern turns into what gets typed back.
package app

import (
	"log"
	"regexp"
	"strings"
	"time"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

// ansiRe is what a terminal understands and a person does not: the escape
// sequences a program colors its output with.
var ansiRe = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")

// lineBuf is how much of a session's output is kept to match a line: a
// program that prints a megabyte without a line break must not grow it.
const lineBuf = 4096

// feedTriggers looks at the output of a session, one line at a time, and
// types what a trigger asks for when a line holds its pattern. It runs off
// the UI thread, on the terminal's own reader.
func (a *App) feedTriggers(s *session.Session, p []byte) {
	a.trigMu.RLock()
	empty := len(a.Triggers) == 0
	a.trigMu.RUnlock()
	if empty {
		return
	}
	key := s.Key()
	a.lineMu.Lock()
	if a.lineBuf == nil {
		a.lineBuf = map[string][]byte{}
	}
	buf, ok := a.lineBuf[key]
	if !ok {
		buf = make([]byte, 0, 256)
	}
	buf = append(buf, p...)
	var lines []string
	for {
		i := indexByte(buf, '\n')
		if i < 0 {
			break
		}
		lines = append(lines, string(buf[:i]))
		buf = buf[i+1:]
	}
	if len(buf) > lineBuf {
		buf = buf[len(buf)-lineBuf:]
	}
	a.lineBuf[key] = buf
	a.lineMu.Unlock()
	for _, line := range lines {
		a.matchTriggers(s, ansiRe.ReplaceAllString(strings.TrimRight(line, "\r"), ""))
	}
}

// matchTriggers types what the first trigger whose pattern a line holds
// asks for, once per line.
func (a *App) matchTriggers(s *session.Session, line string) {
	if line == "" {
		return
	}
	a.trigMu.RLock()
	triggers := append([]store.Trigger(nil), a.Triggers...)
	a.trigMu.RUnlock()
	for _, t := range triggers {
		if t.Pattern == "" || !strings.Contains(line, t.Pattern) {
			continue
		}
		// A command typed at a prompt shows twice, once as the echo and
		// once as its output: a short cool-down keeps that from firing a
		// trigger twice.
		id := s.Key() + "\x00" + t.Pattern
		a.lineMu.Lock()
		if a.lastFire == nil {
			a.lastFire = map[string]time.Time{}
		}
		if a.fired == nil {
			a.fired = map[string]bool{}
		}
		fresh := time.Since(a.lastFire[id]) > 800*time.Millisecond
		done := t.Once && a.fired[id]
		if fresh && !done {
			a.lastFire[id] = time.Now()
			if t.Once {
				a.fired[id] = true
			}
		}
		a.lineMu.Unlock()
		if !fresh || done {
			continue
		}
		text := t.Send
		if !strings.HasSuffix(text, "\n") {
			text += "\r"
		}
		a.rawMu.RLock()
		w, ok := a.raw[s]
		a.rawMu.RUnlock()
		if ok && w != nil {
			if _, err := w.Write([]byte(strings.ReplaceAll(text, "\n", "\r"))); err != nil {
				log.Printf("trigger %q: %v", t.Name, err)
			}
		}
		return
	}
}

// indexByte is bytes.IndexByte without the import, since a []byte reader
// here runs thousands of times a second.
func indexByte(b []byte, c byte) int {
	for i := range b {
		if b[i] == c {
			return i
		}
	}
	return -1
}

// loadTriggers reads the saved triggers.
func (a *App) loadTriggers() {
	f, err := store.LoadTriggers()
	if err != nil {
		log.Printf("triggers: %v", err)
	}
	a.trigMu.Lock()
	a.Triggers = f.Triggers
	a.trigMu.Unlock()
	a.syncTriggerView()
}

// saveTriggers writes the triggers back.
func (a *App) saveTriggers() {
	a.trigMu.RLock()
	saved := append([]store.Trigger(nil), a.Triggers...)
	a.trigMu.RUnlock()
	if err := store.SaveTriggers(store.TriggersFile{Triggers: saved}); err != nil {
		log.Printf("save triggers: %v", err)
	}
}

// AddTrigger keeps a trigger, replacing one of the same name.
func (a *App) AddTrigger(t store.Trigger) int {
	t.Name, t.Pattern, t.Send = strings.TrimSpace(t.Name), strings.TrimSpace(t.Pattern), t.Send
	if t.Name == "" || t.Pattern == "" || t.Send == "" {
		return -1
	}
	a.trigMu.Lock()
	idx := -1
	for i := range a.Triggers {
		if a.Triggers[i].Name == t.Name {
			a.Triggers[i] = t
			idx = i
			break
		}
	}
	if idx < 0 {
		a.Triggers = append(a.Triggers, t)
		idx = len(a.Triggers) - 1
	}
	a.trigMu.Unlock()
	a.saveTriggers()
	a.syncTriggerView()
	return idx
}

// DeleteTrigger forgets the trigger at i.
func (a *App) DeleteTrigger(i int) {
	a.trigMu.Lock()
	if i < 0 || i >= len(a.Triggers) {
		a.trigMu.Unlock()
		return
	}
	a.Triggers = append(a.Triggers[:i:i], a.Triggers[i+1:]...)
	a.trigMu.Unlock()
	a.saveTriggers()
	a.syncTriggerView()
}

// triggerState is the triggers, as a tool sees them.
func (a *App) triggerState() []map[string]any {
	a.trigMu.RLock()
	triggers := append([]store.Trigger(nil), a.Triggers...)
	a.trigMu.RUnlock()
	out := make([]map[string]any, 0, len(triggers))
	for i, t := range triggers {
		out = append(out, map[string]any{
			"index": i, "name": t.Name, "pattern": t.Pattern, "send": t.Send, "once": t.Once,
		})
	}
	return out
}

var _ ui.Actions = (*App)(nil)

// syncTriggerView shows the triggers the panel draws: a copy, since the walk
// reads the list off the UI thread.
func (a *App) syncTriggerView() {
	a.trigMu.RLock()
	list := append([]store.Trigger(nil), a.Triggers...)
	a.trigMu.RUnlock()
	a.State.Triggers = list
	a.Invalidate()
}
