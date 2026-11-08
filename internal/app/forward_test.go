package app

import (
	"bytes"
	"io"
	"net"
	"testing"

	"sshterm/internal/store"
)

// socksTalk plays the client of a SOCKS5 proxy: it says hello, sends the
// request, and reads the answer the proxy gives it.
func socksTalk(t *testing.T, req []byte) string {
	t.Helper()
	ours, theirs := net.Pipe()
	answers := make(chan []byte, 1)
	go func() {
		defer theirs.Close()
		theirs.Write([]byte{5, 1, 0}) // hello, one method: none
		hello := make([]byte, 2)
		if _, err := io.ReadFull(theirs, hello); err != nil {
			answers <- nil
			return
		}
		theirs.Write(req)
		answer := make([]byte, 10)
		if _, err := io.ReadFull(theirs, answer); err != nil {
			answers <- nil
			return
		}
		answers <- answer
	}()
	target, err := socksTarget(ours)
	ours.Close()
	if err != nil {
		t.Fatalf("socks: %v", err)
	}
	if answer := <-answers; len(answer) != 10 || answer[1] != 0 {
		t.Fatalf("the request was not answered ready: %v", answer)
	}
	return target
}

func TestSocksTakesTheTargetItWasAskedFor(t *testing.T) {
	cases := []struct {
		name string
		req  []byte
		want string
	}{
		{"an address", []byte{5, 1, 0, 1, 10, 0, 0, 7, 0x1F, 0x90}, "10.0.0.7:8080"},
		{"a name", append([]byte{5, 1, 0, 3, 9}, append([]byte("localhost"), 0, 80)...), "localhost:80"},
		{"an ipv6 address", append([]byte{5, 1, 0, 4}, append(net.ParseIP("::1").To16(), 0x01, 0xBB)...), "[::1]:443"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := socksTalk(t, c.req); got != c.want {
				t.Errorf("the proxy asked for %q, wanted %q", got, c.want)
			}
		})
	}
}

func TestSocksTurnsDownWhatItCannotDo(t *testing.T) {
	ours, theirs := net.Pipe()
	answers := make(chan []byte, 1)
	go func() {
		defer theirs.Close()
		theirs.Write([]byte{5, 1, 0})
		hello := make([]byte, 2)
		io.ReadFull(theirs, hello)
		theirs.Write([]byte{5, 2, 0, 1}) // BIND: refused before any address is read
		answer := make([]byte, 10)
		if _, err := io.ReadFull(theirs, answer); err != nil {
			answers <- nil
			return
		}
		answers <- answer
	}()
	_, err := socksTarget(ours)
	ours.Close()
	if err == nil {
		t.Fatal("a BIND request was taken for a connect")
	}
	answer := <-answers
	if len(answer) != 10 || !bytes.Equal(answer[:2], []byte{5, 7}) {
		t.Fatalf("the refusal was %v, wanted status 7", answer)
	}
}

func TestSocksRefusesAnotherVersion(t *testing.T) {
	ours, theirs := net.Pipe()
	go func() {
		defer theirs.Close()
		theirs.Write([]byte{4, 1, 0})
		io.Copy(io.Discard, theirs)
	}()
	if _, err := socksTarget(ours); err == nil {
		t.Fatal("a SOCKS4 hello was taken for a SOCKS5 one")
	}
	ours.Close()
}

// pipeDial stands for the server: it notes where it was told to go, and hands
// back one end of a pipe that the test holds the other end of.
type pipeDial struct {
	asked  chan string
	remote chan net.Conn
}

func (d *pipeDial) Dial(network, addr string) (net.Conn, error) {
	d.asked <- addr
	ours, theirs := net.Pipe()
	d.remote <- theirs
	return ours, nil
}

func TestSocksForwardGoesWhereTheClientAsks(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	f := &forwarder{spec: store.Forward{Listen: ln.Addr().String(), SOCKS: true}, ln: ln}
	defer f.close()
	d := &pipeDial{asked: make(chan string, 1), remote: make(chan net.Conn, 1)}
	go f.serve(d)

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
		t.Fatalf("hello: %v", err)
	}
	hello := make([]byte, 2)
	if _, err := io.ReadFull(conn, hello); err != nil {
		t.Fatalf("the proxy did not answer the hello: %v", err)
	}
	req := append([]byte{5, 1, 0, 3, 11}, append([]byte("example.com"), 0x01, 0xBB)...)
	if _, err := conn.Write(req); err != nil {
		t.Fatalf("request: %v", err)
	}
	answer := make([]byte, 10)
	if _, err := io.ReadFull(conn, answer); err != nil {
		t.Fatalf("the proxy did not answer the request: %v", err)
	}
	if answer[1] != 0 {
		t.Fatalf("the request was refused: %v", answer)
	}
	if got := <-d.asked; got != "example.com:443" {
		t.Fatalf("the server was told to reach %q, wanted example.com:443", got)
	}
	remote := <-d.remote
	defer remote.Close()
	// Both ways: what the client writes reaches the server, and back.
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatalf("write: %v", err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(remote, buf); err != nil || string(buf) != "ping" {
		t.Fatalf("the server got %q (%v)", buf, err)
	}
	if _, err := remote.Write([]byte("pong")); err != nil {
		t.Fatalf("write back: %v", err)
	}
	if _, err := io.ReadFull(conn, buf); err != nil || string(buf) != "pong" {
		t.Fatalf("the client got %q (%v)", buf, err)
	}
}
