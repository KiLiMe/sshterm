// transfer.go moves files between this machine and the server of the session
// in front: a download asks where to keep the file, an upload asks which
// files, and both report how far they got in the panel.
package app

import (
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"time"

	mygo "github.com/egoist/mygo"
	"github.com/pkg/sftp"

	"sshterm/internal/session"
	"sshterm/internal/ui"
)

// Download takes a file of the session in front to this machine, asking
// where to keep it.
func (a *App) Download(remote string) {
	s := a.Tabs.Active()
	if s == nil {
		return
	}
	a.PanelOpen, a.PanelView = true, ui.ViewFiles
	go func() {
		target, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.Win,
			Title:       ui.T("Download…"),
			DefaultPath: path.Base(remote),
		})
		if err != nil || target == "" {
			return
		}
		a.copyFile(s, remote, target, true)
	}()
}

// Upload sends the files it asks for to the directory the panel lists, which
// has to be the server's.
func (a *App) Upload() {
	s := a.Tabs.Active()
	if s == nil {
		return
	}
	dir := a.Files.Path
	go func() {
		local, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   a.Win,
			Title:    ui.T("Upload…"),
			Multiple: true,
		})
		if err != nil || len(local) == 0 {
			return
		}
		for _, from := range local {
			a.copyFile(s, from, path.Join(dir, filepath.Base(from)), false)
		}
	}()
}

// UploadFiles sends the files a drag dropped on the panel to the directory it
// lists, with no dialog: the pointer said where they go.
func (a *App) UploadFiles(local []string) {
	s := a.Tabs.Active()
	if s == nil || len(local) == 0 {
		return
	}
	dir := a.Files.Path
	go func() {
		for _, from := range local {
			a.copyFile(s, from, path.Join(dir, filepath.Base(from)), false)
		}
	}()
}

// copyFile copies one file either way: down to this machine, or up to the
// server. It reports the copy in the panel and answers with why it failed.
func (a *App) copyFile(s *session.Session, remote, local string, toLocal bool) error {
	// The name shown is the source's, either way: a download is named after
	// the file on the server, an upload after the file on this machine.
	name := path.Base(filepath.ToSlash(remote))
	cl, err := sftpOf(s)
	if err != nil {
		a.report(name, toLocal, err)
		return err
	}
	var in io.Reader
	var out io.Writer
	if toLocal {
		f, err := cl.Open(remote)
		if err != nil {
			a.report(name, toLocal, err)
			return err
		}
		defer f.Close()
		in = f
	} else {
		f, err := os.Open(remote)
		if err != nil {
			a.report(name, toLocal, err)
			return err
		}
		defer f.Close()
		in = f
	}
	if toLocal {
		f, err := os.Create(local)
		if err != nil {
			a.report(name, toLocal, err)
			return err
		}
		defer f.Close()
		out = f
	} else {
		f, err := cl.Create(local)
		if err != nil {
			a.report(name, toLocal, err)
			return err
		}
		defer f.Close()
		out = f
	}
	total := int64(0)
	if st, ok := in.(interface{ Stat() (os.FileInfo, error) }); ok {
		if info, err := st.Stat(); err == nil {
			total = info.Size()
		}
	}
	tr := a.startTransfer(name, toLocal, total)
	if _, err := io.Copy(out, io.TeeReader(in, &progress{a: a, tr: tr})); err != nil {
		a.report(name, toLocal, err)
		return err
	}
	a.finishTransfer(s, tr)
	return nil
}

// sftpOf is the SFTP client of a session, an error when it is not a
// connection at all.
func sftpOf(s *session.Session) (*sftp.Client, error) {
	c, ok := s.Conn.(*sshConn)
	if !ok || c == nil {
		return nil, errors.New("this session has no server to copy from")
	}
	return c.sftpClient()
}

// startTransfer puts a transfer in the panel and hands it back for the copy
// to fill in.
func (a *App) startTransfer(name string, local bool, total int64) *ui.Transfer {
	tr := &ui.Transfer{Name: name, Local: local, Total: total}
	a.Do(func() { a.Transfer = tr })
	return tr
}

// finishTransfer marks a transfer done, and the panel's listing stale, since
// an upload adds a file to it.
func (a *App) finishTransfer(s *session.Session, tr *ui.Transfer) {
	a.Do(func() {
		tr.Done, tr.Ended = tr.Total, true
		if a.Files.Key == s.Key() {
			a.OpenPath(a.Files.Path)
		}
	})
}

// report puts a copy that failed in the panel, where a dialog would stop the
// next one for no better reason.
func (a *App) report(name string, local bool, err error) {
	tr := &ui.Transfer{Name: name, Local: local, Err: err.Error(), Ended: true}
	a.Do(func() { a.Transfer = tr })
}

// progress is the write end of a copy: it counts what it sees and tells the
// window, often enough to look alive and rarely enough to keep the frames.
type progress struct {
	a    *App
	tr   *ui.Transfer
	n    int64
	last time.Time
}

func (p *progress) Write(b []byte) (int, error) {
	p.n += int64(len(b))
	if time.Since(p.last) > 100*time.Millisecond {
		p.last = time.Now()
		n, tr := p.n, p.tr
		p.a.Do(func() { tr.Done = n })
	}
	return len(b), nil
}
