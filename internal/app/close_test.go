// close_test.go: what closing the window has to let go of. A link is a
// connection of a host's own and a forwarder holds the port it took, and both
// outlive the tab they were made for (link.go, tunnelrun.go) — so a window that
// closes without stopping them leaves the ports held and the connections open
// for as long as the process lives.
package app

import (
	"net"
	"testing"

	"sshterm/internal/session"
	"sshterm/internal/store"
	"sshterm/internal/ui"
)

func TestClosingTheWindowLetsEveryLinkAndTunnelGo(t *testing.T) {
	// The window saves what it had open, which writes files: keep them out of
	// the user's own directory.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	srv, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer srv.Close()
	listen := srv.Addr().String()

	h := host{Host: "example.com", User: "user", Port: 22}
	a := &App{State: &ui.State{Tabs: session.New()}}
	a.Hosts = []host{h}
	a.runOf(h.ID()).forwards = append(a.runOf(h.ID()).forwards,
		&forwarder{spec: store.Forward{Listen: listen}, ln: srv})
	a.linkTo(h.ID()) // a link of its own, with no client: made, not dialed

	a.onClosed()

	if len(a.runs) != 0 {
		t.Fatalf("%d hosts still run tunnels after the window closed", len(a.runs))
	}
	if len(a.links) != 0 {
		t.Fatalf("%d hosts still hold a link after the window closed", len(a.links))
	}
	// The port the tunnel took is free again, which is what a closed window
	// leaving it held would prevent.
	again, err := net.Listen("tcp", listen)
	if err != nil {
		t.Fatalf("the tunnel kept %s after the window closed: %v", listen, err)
	}
	again.Close()
}
