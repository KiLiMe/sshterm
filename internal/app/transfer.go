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
	"sync"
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
	a.ShowPanel(a.DockOf(ui.ViewFiles), ui.ViewFiles)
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
	tr, ctx, g := a.startTransfer(name, toLocal, sizeOf(in))
	_, err = io.Copy(out, io.TeeReader(&stream{ctx: ctx, gate: g, r: in}, &progress{a: a, tr: tr}))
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

// gate is a copy's door: a paused copy waits in front of it, and a resume
// lets it through. It is the only way to hold a copy still — the alternative,
// cancelling and starting again, would lose what was already copied.
type gate struct {
	mu   sync.Mutex
	held bool
	wake chan struct{}
}

func newGate() *gate { return &gate{wake: make(chan struct{}, 1)} }

// hold waits while the copy is paused, and answers with the reason to stop
// when its context ends instead.
func (g *gate) hold(ctx context.Context) error {
	for {
		g.mu.Lock()
		held := g.held
		g.mu.Unlock()
		if !held {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-g.wake:
		}
	}
}

// set holds the copy or lets it go, and wakes whoever is waiting either way.
func (g *gate) set(held bool) {
	g.mu.Lock()
	g.held = held
	g.mu.Unlock()
	select {
	case g.wake <- struct{}{}:
	default:
	}
}

// stream is a reader that gives up when its context does and waits while the
// copy is paused: a cancel ends the copy at the next read instead of at the
// end of the file, and a pause stops it there instead of tearing it down.
type stream struct {
	ctx  context.Context
	gate *gate
	r    io.Reader
}

func (s *stream) Read(b []byte) (int, error) {
	if err := s.gate.hold(s.ctx); err != nil {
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
// a cancel can find it, and hands back the context that ends it and the door
// that holds it still.
func (a *App) startTransfer(name string, local bool, total int64) (*ui.Transfer, context.Context, *gate) {
	ctx, stop := context.WithCancel(context.Background())
	g := newGate()
	a.trMu.Lock()
	a.nextTransfer++
	tr := &ui.Transfer{ID: a.nextTransfer, Name: name, Local: local, Total: total}
	if a.trStops == nil {
		a.trStops = make(map[int]context.CancelFunc)
	}
	if a.trGates == nil {
		a.trGates = make(map[int]*gate)
	}
	a.trStops[tr.ID] = stop
	a.trGates[tr.ID] = g
	a.trMu.Unlock()
	a.Do(func() {
		a.Transfers = addTransfer(a.Transfers, tr)
		// The view comes up with the first copy, the way a terminal that owns
		// a transfers panel does: a copy nobody can see is a copy nobody can
		// stop. Stacking twice is harmless, the view shows once.
		a.ShowPanel(a.DockOf(ui.ViewTransfers), ui.ViewTransfers)
	})
	return tr, ctx, g
}

// endTransfer marks a transfer ended, cancelled or failed, and forgets the
// way to stop it now that there is nothing left to stop.
func (a *App) endTransfer(s *session.Session, tr *ui.Transfer, cancelled, err error) {
	a.trMu.Lock()
	delete(a.trStops, tr.ID)
	delete(a.trGates, tr.ID)
	a.trMu.Unlock()
	a.Do(func() {
		tr.Paused, tr.Speed = false, 0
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

// PauseTransfer holds a copy where it is, keeping what it has already
// written: a slow link can make room for something that matters more without
// throwing away the bytes that went through.
func (a *App) PauseTransfer(id int) { a.holdTransfer(id, true) }

// ResumeTransfer lets a held copy go on from where it stopped.
func (a *App) ResumeTransfer(id int) { a.holdTransfer(id, false) }

// holdTransfer is both buttons: it sets the door of the copy and says so in
// the panel, where the row reads it.
func (a *App) holdTransfer(id int, held bool) {
	a.trMu.Lock()
	g := a.trGates[id]
	a.trMu.Unlock()
	if g == nil {
		return
	}
	g.set(held)
	a.Do(func() {
		for _, tr := range a.Transfers {
			if tr.ID != id {
				continue
			}
			tr.Paused = held
			if held {
				tr.Speed = 0
			}
			return
		}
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

// progress is the write end of a copy: it counts what it sees, works out
// how fast it is going, and tells the window often enough to look alive and
// rarely enough to keep the frames.
type progress struct {
	a     *App
	tr    *ui.Transfer
	n     int64
	seen  int64
	speed float64
	last  time.Time
}

// speedWindow is how often the rate is worked out: often enough that a pause
// shows at once, rarely enough that a fast copy does not rewrite the row on
// every frame.
const speedWindow = 200 * time.Millisecond

func (p *progress) Write(b []byte) (int, error) {
	p.n += int64(len(b))
	if now := time.Now(); now.Sub(p.last) > speedWindow {
		if !p.last.IsZero() {
			dt := now.Sub(p.last).Seconds()
			moved := float64(p.n - p.seen)
			if dt > 0 {
				// A little smoothing: a single slow chunk should not make the
				// row jump about.
				if p.speed == 0 {
					p.speed = moved / dt
				} else {
					p.speed = 0.6*p.speed + 0.4*moved/dt
				}
			}
		}
		p.last, p.seen = now, p.n
		n, speed, tr := p.n, int64(p.speed), p.tr
		p.a.Do(func() {
			tr.Done, tr.Speed = n, speed
		})
	}
	return len(b), nil
}
