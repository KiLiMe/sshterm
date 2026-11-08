package app

// A content search looks inside the files the file view lists: the names
// search answers which files exist, this one answers what is in them.

import (
	"io"
	"os"
	"path"
	"strings"

	"github.com/pkg/sftp"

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
	list, root, err := walkerOf(s, root)
	if err != nil {
		return nil, err
	}
	var cl *sftp.Client
	if _, ok := s.Conn.(*sshConn); ok {
		if cl, err = sftpOf(s); err != nil {
			return nil, err
		}
	}
	read := func(p string) (string, error) {
		if cl != nil {
			f, err := cl.Open(p)
			if err != nil {
				return "", err
			}
			defer f.Close()
			data, err := io.ReadAll(io.LimitReader(f, searchFileMax))
			return string(data), err
		}
		data, err := os.ReadFile(p)
		return string(data), err
	}
	var hits []store.SearchHit
	visits := 0
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		infos, err := list(dir)
		if err != nil {
			return
		}
		for _, info := range infos {
			if len(hits) >= searchHitsMax || visits >= searchVisit {
				return
			}
			if strings.HasPrefix(info.Name(), ".") && !hidden {
				continue
			}
			p := path.Join(dir, info.Name())
			if info.IsDir() {
				if depth < searchDepth {
					walk(p, depth+1)
				}
				continue
			}
			if !filterTypes(info.Name(), types) || info.Size() > searchFileMax {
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
						return
					}
				}
			}
		}
	}
	walk(root, 0)
	return hits, nil
}

// OpenSearch shows the card that looks inside the files under the folder the
// file view lists, which is where a search usually starts.
func (a *App) OpenSearch() {
	if a.SearchPath == "" {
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
	a.SearchRunning, a.SearchNote, a.SearchAt = true, "", -1
	root, caseSensitive, hidden, types := a.SearchPath, a.SearchCase, a.SearchHidden, a.SearchTypes
	go func() {
		hits, err := a.searchContents(s, root, query, caseSensitive, hidden, types)
		a.Do(func() {
			a.SearchRunning = false
			if err != nil {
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
