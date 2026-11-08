// transfer.go moves files between this machine and the server of the session
// in front: a download asks where to keep the file, an upload asks which
// files, and both report how far they got in the panel.
package app

import (
	"context"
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

// maxTransfers is how many transfers the app keeps: the copies in flight and
// the last ones that ended, so a queue of a hundred files does not grow the
// panel's state without end.
const maxTransfers = 20

// addTransfer puts a transfer at the end of the list, forgetting the oldest
// that has ended when the list is full. The copies in flight are never
// dropped: a cancel has to find them.
func addTransfer(list []*ui.Transfer, tr *ui.Transfer) []*ui.Transfer {
	list = append(list, tr)
	for len(list) > maxTransfers {
		dropped := false
		for i, t := range list {
			if t != tr && t.Ended {
				list = append(list[:i], list[i+1:]...)
				dropped = true
				break
			}
		}
		if !dropped {
			break
		}
	}
	return list
}

// Download takes a file of the session in front to this machine, asking
// where to keep it.
func (a *App) Download(remote string) {
	s := a.Tabs.Active()
	if s == nil {
		return
	}
	a.ShowPanel(a.SideOf(ui.ViewFiles), ui.ViewFiles)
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
	in, err := openSource(cl, remote, toLocal)
	if err != nil {
		a.report(name, toLocal, err)
		return err
	}
	defer in.Close()
	out, err := openTarget(cl, local, toLocal)
	if err != nil {
		a.report(name, toLocal, err)
		return err
	}
	defer out.Close()
	tr, ctx := a.startTransfer(name, toLocal, sizeOf(in))
	_, err = io.Copy(out, io.TeeReader(&stopOn{ctx: ctx, r: in}, &progress{a: a, tr: tr}))
	a.endTransfer(s, tr, ctx.Err(), err)
	return err
}

// openSource is the file being copied: the one on the server for a download,
// the one on this machine for an upload.
func openSource(cl *sftp.Client, path string, toLocal bool) (io.ReadCloser, error) {
	if toLocal {
		return cl.Open(path)
	}
	return os.Open(path)
}

// openTarget is where the copy goes: this machine for a download, the server
// for an upload.
func openTarget(cl *sftp.Client, path string, toLocal bool) (io.WriteCloser, error) {
	if toLocal {
		return os.Create(path)
	}
	return cl.Create(path)
}

// sizeOf is the length of a file it can still see, zero when it cannot.
func sizeOf(r io.Reader) int64 {
	if st, ok := r.(interface{ Stat() (os.FileInfo, error) }); ok {
		if info, err := st.Stat(); err == nil {
			return info.Size()
		}
	}
	return 0
}

// stopOn is a reader that gives up when its context does, so a cancel ends
// the copy at the next read instead of at the end of the file.
type stopOn struct {
	ctx context.Context
	r   io.Reader
}

func (s *stopOn) Read(b []byte) (int, error) {
	if err := s.ctx.Err(); err != nil {
		return 0, err
	}
	return s.r.Read(b)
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

// startTransfer puts a transfer in the panel before its first byte, so that
// a cancel can find it, and hands back the context that ends it.
func (a *App) startTransfer(name string, local bool, total int64) (*ui.Transfer, context.Context) {
	ctx, stop := context.WithCancel(context.Background())
	a.trMu.Lock()
	a.nextTransfer++
	tr := &ui.Transfer{ID: a.nextTransfer, Name: name, Local: local, Total: total}
	if a.trStops == nil {
		a.trStops = make(map[int]context.CancelFunc)
	}
	a.trStops[tr.ID] = stop
	a.trMu.Unlock()
	a.Do(func() { a.Transfers = addTransfer(a.Transfers, tr) })
	return tr, ctx
}

// endTransfer marks a transfer ended, cancelled or failed, and forgets the
// way to stop it now that there is nothing left to stop.
func (a *App) endTransfer(s *session.Session, tr *ui.Transfer, cancelled, err error) {
	a.trMu.Lock()
	delete(a.trStops, tr.ID)
	a.trMu.Unlock()
	a.Do(func() {
		switch {
		case cancelled != nil:
			tr.Cancelled = true
		case err != nil:
			tr.Err = err.Error()
		default:
			tr.Done = tr.Total
			tr.Ended = true
			if a.Files.Key == s.Key() {
				a.OpenPath(a.Files.Path)
			}
		}
		tr.Ended = true
	})
}

// CancelTransfer stops the copy with that id, if it is still going: the copy
// ends at its next read, and the panel says it was cancelled.
func (a *App) CancelTransfer(id int) {
	a.trMu.Lock()
	stop := a.trStops[id]
	a.trMu.Unlock()
	if stop != nil {
		stop()
	}
}

// report puts a copy that failed before it started in the panel, where a
// dialog would stop the next one for no better reason.
func (a *App) report(name string, local bool, err error) {
	r := &ui.Transfer{Name: name, Local: local, Err: err.Error(), Ended: true}
	a.Do(func() {
		a.trMu.Lock()
		a.nextTransfer++
		r.ID = a.nextTransfer
		a.trMu.Unlock()
		a.Transfers = addTransfer(a.Transfers, r)
	})
}

// lastTransfer is the newest transfer, nil while there is none: the one
// transfer the control interface reports under "transfer".
func (a *App) lastTransfer() *ui.Transfer {
	if len(a.Transfers) == 0 {
		return nil
	}
	return a.Transfers[len(a.Transfers)-1]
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
