package app

// A content search looks inside the files the file view lists: the names
// search answers which files exist, this one answers what is in them.

import (
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

const (
	// searchHitsMax is how many lines a content search shows: a source
	// tree answers thousands, and the card lists them by the hundreds.
	searchHitsMax = 200
	// searchFileMax is how big a file may be and still be read: what is
	// bigger than this is a picture or a database, not a text file.
	searchFileMax = 4 << 20
)

// filterTypes says whether name is one of the types asked for. Empty and
// "*" take everything; "*.go", "*.log" and "*/*.log" are suffixes, and
// "go" or ".go" mean the same as "*.go".
func filterTypes(name, types string) bool {
	want := strings.TrimSpace(types)
	if want == "" || want == "*" {
		return true
	}
	lower := strings.ToLower(name)
	for _, one := range strings.Split(want, ",") {
		t := strings.ToLower(strings.TrimSpace(one))
		if t == "" {
			continue
		}
		if t == "*" {
			return true
		}
		if i := strings.LastIndex(t, "."); i >= 0 {
			t = t[i+1:]
		}
		if t != "" && strings.HasSuffix(lower, "."+t) {
			return true
		}
	}
	return false
}

// searchContents walks under root and answers the lines that hold query,
// in the files of the types asked for. The walk shares the budgets of the
// name search: four levels down, three thousand files.
func (a *App) searchContents(s *session.Session, root, query string, caseSensitive, hidden bool, types string) ([]store.SearchHit, error) {
	q := query
	if !caseSensitive {
		q = strings.ToLower(q)
	}
	cl, err := fileClient(s)
	if err != nil {
		return nil, err
	}
	list, root, err := walkerOf(cl, root)
	if err != nil {
		return nil, err
	}
	join := path.Join
	open := func(p string) (io.ReadCloser, error) { return cl.Open(p) }
	if cl == nil {
		join = filepath.Join
		open = func(p string) (io.ReadCloser, error) { return os.Open(p) }
	}
	read := func(p string) (string, error) {
		f, err := open(p)
		if err != nil {
			return "", err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, searchFileMax))
		return string(data), err
	}
	var hits []store.SearchHit
	visits := 0
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		infos, err := list(dir)
		if err != nil {
			return err
		}
		for _, info := range infos {
			if len(hits) >= searchHitsMax || visits >= searchVisit {
				return nil
			}
			if strings.HasPrefix(info.Name(), ".") && !hidden {
				continue
			}
			p := join(dir, info.Name())
			if info.IsDir() {
				if depth < searchDepth {
					// An unreadable subfolder does not stop the rest of the search.
					_ = walk(p, depth+1)
				}
				continue
			}
			if !info.Mode().IsRegular() || !filterTypes(info.Name(), types) || info.Size() > searchFileMax {
				continue
			}
			visits++
			text, err := read(p)
			if err != nil {
				continue
			}
			for i, line := range strings.Split(text, "\n") {
				hay := line
				if !caseSensitive {
					hay = strings.ToLower(hay)
				}
				if strings.Contains(hay, q) {
					hits = append(hits, store.SearchHit{Path: p, Line: i + 1, Text: strings.TrimRight(line, "\r")})
					if len(hits) >= searchHitsMax {
						return nil
					}
				}
			}
		}
		return nil
	}
	if err := walk(root, 0); err != nil {
		return nil, err
	}
	return hits, nil
}

// OpenSearch shows the card that looks inside the files under the folder the
// file view lists, which is where a search usually starts.
func (a *App) OpenSearch() {
	s := a.Tabs.Active()
	if !a.SearchRunning && a.searchSession != s {
		a.SearchPath, a.SearchNote, a.SearchHits = "", "", nil
		a.searchSession = s
	}
	if a.SearchPath == "" && s != nil && a.Files.Key == s.Key() {
		a.SearchPath = a.Files.Path
	}
	a.SearchOpen, a.SearchAt = true, -1
	a.Invalidate()
}

// CloseSearch puts the card away; a walk already walking still ends, and
// leaves its lines for the next time the card shows.
func (a *App) CloseSearch() {
	a.SearchOpen = false
	a.Invalidate()
}

// RunSearch starts the walk the card's boxes describe, off the window
// thread, and puts what it finds back on it.
func (a *App) RunSearch() {
	if a.SearchRunning {
		return
	}
	a.SearchHits, a.SearchAt = nil, -1
	defer a.Invalidate()
	s := a.Tabs.Active()
	if s == nil {
		a.SearchNote = T("Open a session first.")
		return
	}
	query := strings.TrimSpace(a.SearchText)
	if query == "" {
		a.SearchNote = T("Type what to look for.")
		return
	}
	a.searchSession = s
	a.SearchRunning, a.SearchNote = true, ""
	root, caseSensitive, hidden, types := a.SearchPath, a.SearchCase, a.SearchHidden, a.SearchTypes
	go func() {
		hits, err := a.searchContents(s, root, query, caseSensitive, hidden, types)
		a.Do(func() {
			a.SearchRunning = false
			if a.Tabs.Active() != s {
				a.SearchNote = T("The session changed. Search again to open a result.")
			} else if err != nil {
				a.SearchNote, a.SearchHits = err.Error(), nil
			} else {
				a.SearchHits = hits
				if len(hits) == 0 {
					a.SearchNote = T("No hits.")
				}
			}
			a.Invalidate()
		})
	}()
}

// OpenSearchHit opens the result only in the session that supplied it.
func (a *App) OpenSearchHit(index int) {
	if index < 0 || index >= len(a.SearchHits) {
		return
	}
	s := a.Tabs.Active()
	if s == nil || s != a.searchSession {
		a.SearchHits, a.SearchAt = nil, -1
		a.SearchNote = T("The session changed. Search again to open a result.")
		a.Invalidate()
		return
	}
	hit := a.SearchHits[index]
	a.SearchAt = index
	a.openEditor(s, hit.Path, hit.Line)
}
