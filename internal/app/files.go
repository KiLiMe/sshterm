// files.go is the panel's file view: it lists the directory of the session
// in front, from the local disk when the session is a local shell and over
// SFTP when it is an SSH connection.
package app

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pkg/sftp"

	"sshterm/internal/session"
	"sshterm/internal/ui"
)

// OpenPath lists path in the panel's file view, of the session in front. An
// empty path is the session's own directory: the home of a local shell, or
// the login directory the SSH server starts in.
func (a *App) OpenPath(path string) {
	a.showDirectory(path, "")
}

// RevealFile selects a search hit after its containing directory loads.
func (a *App) RevealFile(dir, name string) { a.showDirectory(dir, name) }

func (a *App) showDirectory(path, selectName string) {
	a.dirSeq++
	a.searchSeq++
	if !a.openPath(path, selectName) {
		// Nothing is being read, so no listing will hand itself back: the
		// tool that asked is answered with the view saying why.
		a.handOffFiles()
	}
}

// openPath starts a listing, and says whether one is on its way.
func (a *App) openPath(path, selectName string) bool {
	s := a.Tabs.Active()
	if s == nil {
		a.State.Files = ui.Files{}
		return false
	}
	key := s.Key()
	f := &a.State.Files
	// A listing belongs to one session: another session starts at home, not
	// in the directory of the one before it.
	if f.Key != key {
		*f = ui.Files{Selected: -1}
	}
	f.Key = key
	f.Remote = remoteOf(s)
	// A telnet server, a raw TCP peer and a serial device have no files to
	// list: saying so is better than showing the disk of this machine as if
	// it were theirs. A local shell is this machine, so it lists this
	// machine's disk, which is what the file panel of a WindTerm local
	// session shows too.
	switch s.Host.Protocol {
	case "telnet", "tcp", "serial":
		f.Err, f.Entries, f.Selected, f.Loading = T("This session has no files."), nil, -1, false
		f.Path = ""
		return false
	}
	if selectName == "" && path == f.Path && f.Results == nil && f.Selected >= 0 && f.Selected < len(f.Entries) {
		selectName = f.Entries[f.Selected].Name
	}
	// Opening a directory is how a search ends: the rows are the
	// directory's again.
	f.Results, f.Query, f.Searching = nil, "", false
	// An empty path is the session's own directory, which the listing
	// answers with once it knows: until then the view says nothing.
	f.Selected, f.Entries, f.Err, f.Reveal = -1, nil, "", false
	f.SFTPFailed, f.ShowErrorDetails = false, false
	f.Path = path
	f.Loading = true
	go a.loadDir(s, key, path, selectName, a.dirSeq)
	return true
}

// handOffFiles answers the control interface, which has no frame to wait
// for, with the view as it stands.
func (a *App) handOffFiles() {
	if a.filesChan == nil {
		return
	}
	a.filesChan <- a.State.Files
	a.filesChan = nil
}

// loadDir reads a directory off the window thread, since both a local disk
// and an SFTP server can be slow, and fills the view when it has it.
func (a *App) loadDir(s *session.Session, key, path, selectName string, seq int) {
	entries, dir, err := listDir(s, path)
	a.Do(func() {
		f := &a.State.Files
		if f.Key != key || seq != a.dirSeq {
			return
		}
		f.Loading = false
		var startupErr *sftpStartupError
		f.SFTPFailed = errors.As(err, &startupErr)
		if !f.SFTPFailed {
			f.ShowErrorDetails = false
		}
		switch {
		case err != nil:
			f.Err = err.Error()
		default:
			f.Err = ""
			f.Path = dir
			f.Entries = entries
			if selectName != "" && f.Query == "" {
				for i, e := range entries {
					if e.Name == selectName {
						f.Selected, f.Reveal = i, true
						break
					}
				}
			}
		}
		// The control interface has no frame to wait for: hand it the
		// listing it asked for, if it asked.
		a.handOffFiles()
	})
}

// listDir is a directory of the session's filesystem: its home when path is
// empty, directories first.
func listDir(s *session.Session, path string) ([]ui.FileEntry, string, error) {
	conn, err := fileConnection(s)
	if err != nil {
		return nil, path, err
	}
	if conn != nil {
		return remoteDir(conn, path)
	}
	return localDir(path)
}

// remoteOf says the session is a connection, so its files are a server's:
// an empty tab, or one whose dial failed, has none.
func remoteOf(s *session.Session) bool {
	c, ok := s.Conn.(*sshConn)
	return ok && c != nil
}

// fileConnection returns nil for a local filesystem, an SSH connection for
// SFTP, or an error for a session with no usable filesystem.
func fileConnection(s *session.Session) (*sshConn, error) {
	switch s.Host.Protocol {
	case "telnet", "tcp", "serial":
		return nil, errors.New(T("This session has no files."))
	}
	if conn, ok := s.Conn.(*sshConn); ok && conn != nil {
		if s.IsClosed() || s.Detached() {
			return nil, errors.New(T("Connect the SSH session to access its files."))
		}
		return conn, nil
	}
	if s.IsLocal() || s.Host.Protocol == "shell" {
		return nil, nil
	}
	return nil, errors.New(T("Connect the SSH session to access its files."))
}

// fileClient returns the SFTP client, or nil for a local shell.
func fileClient(s *session.Session) (*sftp.Client, error) {
	conn, err := fileConnection(s)
	if err != nil || conn == nil {
		return nil, err
	}
	return conn.sftpClient()
}

// remoteDir lists a directory over SFTP, at the login directory when path
// is empty.
func remoteDir(c *sshConn, path string) ([]ui.FileEntry, string, error) {
	cl, err := c.sftpClient()
	if err != nil {
		return nil, path, err
	}
	if path == "" {
		if path, err = cl.Getwd(); err != nil {
			return nil, path, err
		}
	}
	infos, err := cl.ReadDir(path)
	if err != nil {
		return nil, path, err
	}
	return entriesOf(infos), path, nil
}

// localDir lists a directory of this machine, the user's home when path is
// empty.
func localDir(path string) ([]ui.FileEntry, string, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, path, err
		}
		path = home
	}
	path = filepath.Clean(path)
	infos, err := localInfos(path)
	if err != nil {
		return nil, path, err
	}
	return entriesOf(infos), path, nil
}

// entriesOf is file infos as the view lists them: directories first, then
// by name, the way a file manager sorts.
func entriesOf(infos []os.FileInfo) []ui.FileEntry {
	entries := make([]ui.FileEntry, 0, len(infos))
	for _, info := range infos {
		entries = append(entries, ui.FileEntry{
			Name: info.Name(),
			Dir:  info.IsDir(),
			Size: info.Size(),
			When: info.ModTime().Format("2006-01-02 15:04"),
		})
	}
	sortTree(entries)
	return entries
}

// sftpStartupError identifies an SFTP subsystem or handshake failure while
// keeping the original diagnostic available to callers.
type sftpStartupError struct{ error }

func (e *sftpStartupError) Unwrap() error { return e.error }

// sftpClient is the session's SFTP client, made on first use and kept, so
// that browsing a directory does not pay for a connection at every step. The
// client is the file view's own: a listing that stalls, or a server that has
// stopped reading the files, is not a terminal that stops echoing.
func (c *sshConn) sftpClient() (*sftp.Client, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sf != nil {
		return c.sf, nil
	}
	client, jump, err := dialClient(c.cfg)
	if err != nil {
		return nil, err
	}
	cl, err := sftp.NewClient(client)
	if err != nil {
		client.Close()
		if jump != nil {
			jump.Close()
		}
		return nil, &sftpStartupError{err}
	}
	c.fileConn, c.fileJump, c.sf = client, jump, cl
	return cl, nil
}

// SearchFiles walks the directory the file view lists, off the window
// thread, and shows what matches instead of the directory. An empty query
// asks for the directory again, which is what clearing the box means.
func (a *App) SearchFiles(q string) {
	s := a.Tabs.Active()
	if s == nil {
		return
	}
	key, dir := s.Key(), a.State.Files.Path
	f := &a.State.Files
	if f.Key != key {
		return
	}
	f.Query = q
	q = strings.TrimSpace(q)
	if q == "" {
		a.searchSeq++
		f.Query, f.Results, f.Searching, f.Selected, f.Reveal = "", nil, false, -1, false
		if f.Err != "" && dir != "" {
			a.OpenPath(dir)
		}
		return
	}
	if f.SFTPFailed || (dir == "" && f.Err != "") {
		return
	}
	f.Results, f.Selected, f.Err, f.Reveal = []ui.FileEntry{}, -1, "", false
	a.searchSeq++
	seq := a.searchSeq
	f.Searching = true
	a.Invalidate()
	go func() {
		found, err := searchTree(s, dir, q)

		a.Do(func() {
			if seq != a.searchSeq || a.State.Files.Key != key {
				return
			}
			f := &a.State.Files
			f.Searching = false
			f.Results = found
			f.Err = ""
			if err != nil {
				f.Err = err.Error()
			}
		})
	}()
}

// searchMax is how many matches a walk shows: a search of a home directory
// can find thousands, and the panel is 272 pixels wide. searchVisit and
// searchDepth are the walk's budget: a home directory holds caches with
// hundreds of thousands of entries, and a search box that takes a minute is
// not one.
const (
	searchMax   = 300
	searchVisit = 3000
	searchDepth = 4
)

// searchTree walks under root for the names that match, directories first
// like a listing. It answers in a budget's time rather than the whole
// filesystem's, since that is what a search box means.
func searchTree(s *session.Session, root, q string) ([]ui.FileEntry, error) {
	q = strings.ToLower(q)
	cl, err := fileClient(s)
	if err != nil {
		return nil, err
	}
	list, root, err := walkerOf(cl, root)
	if err != nil {
		return nil, err
	}
	out := []ui.FileEntry{}
	visits := 0
	var rootErr error
	var walk func(dir, rel string, depth int)
	walk = func(dir, rel string, depth int) {
		if len(out) >= searchMax || visits >= searchVisit {
			return
		}
		infos, err := list(dir)
		if err != nil {
			if depth == 0 {
				rootErr = err
			}
			// A directory the other side will not read is skipped, not an
			// end: a home directory always has one.
			return
		}
		for _, info := range infos {
			visits++
			child := info.Name()
			if rel != "" {
				child = rel + "/" + info.Name()
			}
			if strings.Contains(strings.ToLower(info.Name()), q) {
				out = append(out, ui.FileEntry{Name: child, Dir: info.IsDir(), Size: info.Size()})
				if len(out) >= searchMax {
					return
				}
			}
			if info.IsDir() && depth < searchDepth && visits < searchVisit {
				walk(dir+"/"+info.Name(), child, depth+1)
			}
		}
	}
	walk(root, "", 0)
	sortTree(out)
	return out, rootErr
}

// walkerOf says how to read one directory of a session, and where the walk
// starts when the view has no path of its own.
func walkerOf(cl *sftp.Client, root string) (func(string) ([]os.FileInfo, error), string, error) {
	if cl != nil {
		if root == "" {
			var err error
			if root, err = cl.Getwd(); err != nil {
				return nil, "", err
			}
		}
		return cl.ReadDir, root, nil
	}
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, "", err
		}
		root = home
	}
	return localInfos, root, nil
}

// localInfos reads one directory of this machine as FileInfos.
func localInfos(dir string) ([]os.FileInfo, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	infos := make([]os.FileInfo, 0, len(items))
	for _, it := range items {
		if info, err := it.Info(); err == nil {
			infos = append(infos, info)
		}
	}
	return infos, nil
}

// sortTree puts the directories first, then the names, forgetting case.
func sortTree(out []ui.FileEntry) {
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
}

// filesNow is the file view as the window thread has it, which a tool that
// runs elsewhere needs before it answers: a.Do queues the read and returns,
// it does not wait for it.
func (a *App) filesNow() ui.Files {
	ch := make(chan ui.Files, 1)
	a.Do(func() { ch <- a.State.Files })
	return <-ch
}
