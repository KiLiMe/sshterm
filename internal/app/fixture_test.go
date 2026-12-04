package app

import (
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sshterm/internal/sshfixture"
	"sshterm/internal/store"
)

// startFixture runs the server the tests of this file talk to, with the
// config lookup answering for nothing: the ~/.ssh/config of the machine
// running the tests takes no part in them.
func startFixture(t *testing.T, o sshfixture.Options) *sshfixture.Server {
	t.Helper()
	was := sshConfigPath
	sshConfigPath = func() string { return filepath.Join(t.TempDir(), "config") }
	t.Cleanup(func() { sshConfigPath = was })
	srv, err := sshfixture.Start(o)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

// fixtureConn dials the fixture the way the window does, and closes what it
// opened when the test ends.
func fixtureConn(t *testing.T, srv *sshfixture.Server) *sshConn {
	t.Helper()
	c, err := dial(config{
		Host:            "127.0.0.1",
		Port:            srv.Port(),
		User:            "test",
		Password:        "test",
		InsecureHostKey: true,
	})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// output is what a connection sends, read off the thread that writes it: one
// reader for the test, since two would take each other's bytes.
type output struct {
	chunks chan []byte
	got    bytes.Buffer
}

func watch(r io.Reader) *output {
	o := &output{chunks: make(chan []byte, 16)}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				o.chunks <- bytes.Clone(buf[:n])
			}
			if err != nil {
				close(o.chunks)
				return
			}
		}
	}()
	return o
}

// until collects what came in until it holds want, giving up rather than
// hanging when it never comes.
func (o *output) until(t *testing.T, want string) string {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		if strings.Contains(o.got.String(), want) {
			return o.got.String()
		}
		select {
		case chunk, ok := <-o.chunks:
			if !ok {
				t.Fatalf("wanted %q, the connection gave %q and ended", want, o.got.String())
			}
			o.got.Write(chunk)
		case <-deadline:
			t.Fatalf("wanted %q, the connection gave %q in five seconds", want, o.got.String())
		}
	}
}

func TestDialReachesTheShellTheFixtureRuns(t *testing.T) {
	srv := startFixture(t, sshfixture.Options{Banner: "ready\r\n"})
	c := fixtureConn(t, srv)
	out := watch(c)

	out.until(t, "ready")
	if _, err := c.Write([]byte("ls\r")); err != nil {
		t.Fatalf("write: %v", err)
	}
	out.until(t, "ls")
	if err := c.Resize(120, 40); err != nil {
		t.Fatalf("resize: %v", err)
	}
}

func TestRemoteDirListsWhatTheFixtureServes(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := startFixture(t, sshfixture.Options{Root: root})
	c := fixtureConn(t, srv)

	entries, dir, err := remoteDir(c, "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	// SFTP names the directory the way the server does, so the test asks
	// what it holds rather than what it is called.
	if !strings.HasSuffix(dir, filepath.Base(root)) {
		t.Errorf("the listing started at %q, wanted the fixture's directory", dir)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name)
	}
	if len(names) != 2 || names[0] != "docs" || names[1] != "a.txt" {
		t.Fatalf("the listing is %v, wanted the directory first", names)
	}
	if !entries[0].Dir {
		t.Error("docs is not a directory in the listing")
	}
}

func TestForwardCarriesAConnectionToTheFarSide(t *testing.T) {
	echo := echoServer(t)
	srv := startFixture(t, sshfixture.Options{})
	c := fixtureConn(t, srv)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &forwarder{spec: store.Forward{Listen: ln.Addr().String(), To: echo.Addr().String()}, ln: ln}
	t.Cleanup(f.close)
	go f.serve(c.client)

	local, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial the forward: %v", err)
	}
	defer local.Close()
	out := watch(local)
	if _, err := local.Write([]byte("through\r\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	out.until(t, "through")
}

// A remote tunnel is listened on by the server: the port is there, and each
// connection to it comes back to this machine.
func TestARemoteTunnelIsListenedOnByTheServer(t *testing.T) {
	echo := echoServer(t)
	srv := startFixture(t, sshfixture.Options{})
	c := fixtureConn(t, srv)

	spec := store.Forward{Listen: "127.0.0.1:0", To: echo.Addr().String(), Remote: true}
	f := &forwarder{spec: spec, since: time.Now()}
	ln, err := openForward(c.client, spec)
	if err != nil {
		t.Fatalf("open a remote forward: %v", err)
	}
	f.ln = ln
	t.Cleanup(f.close)
	go f.serve(c.client)

	server, ok := srv.Listener()
	if !ok {
		t.Fatal("the server listens on nothing")
	}
	defer server.Close()
	local, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial the server's port: %v", err)
	}
	defer local.Close()
	out := watch(local)
	if _, err := local.Write([]byte("the other way\r\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	out.until(t, "the other way")
}

// A port someone else has is the one thing a tunnel cannot talk its way out
// of, so it is said plainly.
func TestATakenPortSaysWhy(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()

	srv := startFixture(t, sshfixture.Options{})
	c := fixtureConn(t, srv)
	spec := store.Forward{Listen: taken.Addr().String(), To: "localhost:80"}
	if _, err := openForward(c.client, spec); err == nil {
		t.Fatal("a taken port was listened on twice")
	} else if code := listenCode(err); code != codePortInUse {
		t.Fatalf("a taken port reads as %q: %v", code, err)
	}
}

// echoServer answers with what it is told, standing in for the thing behind a
// tunnel.
func echoServer(t *testing.T) net.Listener {
	t.Helper()
	echo, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = echo.Close() })
	go func() {
		for {
			c, err := echo.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}()
		}
	}()
	return echo
}

func TestTheFileViewHasAConnectionOfItsOwn(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := startFixture(t, sshfixture.Options{Root: root})
	c := fixtureConn(t, srv)
	if _, _, err := remoteDir(c, ""); err != nil {
		t.Fatalf("list: %v", err)
	}
	// One connection carries the shell, the other the files: a listing that
	// stalls is then not the terminal that stops.
	if got := srv.Conns(); got != 2 {
		t.Fatalf("the fixture took %d connections, wanted one for the shell and one for the files", got)
	}
}

func TestCloseEndsTheFilesToo(t *testing.T) {
	root := t.TempDir()
	srv := startFixture(t, sshfixture.Options{Root: root})
	c := fixtureConn(t, srv)
	if _, _, err := remoteDir(c, ""); err != nil {
		t.Fatalf("list: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sf != nil || c.fileConn != nil {
		t.Fatal("the file connection outlived the session")
	}
}
