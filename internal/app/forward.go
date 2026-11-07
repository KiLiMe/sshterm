// forward.go is the tunnels a host asks for: a port on this machine that
// carries a connection made through the server, which is what reaching a
// service on the far side of a jump needs.
package app

import (
	"io"
	"log"
	"net"

	"sshterm/internal/session"
	"sshterm/internal/store"
)

// forwarder is one tunnel that runs while its session lives.
type forwarder struct {
	spec store.Forward
	ln   net.Listener
}

// startForwards opens the tunnels the host asked for, after the session is
// up: a port that cannot be taken is logged and the rest still run, since
// one busy port is not a reason to lose the others.
func (a *App) startForwards(s *session.Session) []*forwarder {
	c, ok := s.Conn.(*sshConn)
	if !ok || c == nil || c.client == nil {
		return nil
	}
	var out []*forwarder
	for _, spec := range s.Host.Forwards {
		if spec.Listen == "" || spec.To == "" {
			continue
		}
		ln, err := net.Listen("tcp", spec.Listen)
		if err != nil {
			log.Printf("forward %s: %v", spec.Listen, err)
			continue
		}
		f := &forwarder{spec: spec, ln: ln}
		go f.serve(c.client)
		out = append(out, f)
	}
	return out
}

// serve takes the connections the listen port gets and carries each through
// the server to the address on the other side.
func (f *forwarder) serve(client interface {
	Dial(network, addr string) (net.Conn, error)
}) {
	for {
		local, err := f.ln.Accept()
		if err != nil {
			return
		}
		go func() {
			remote, err := client.Dial("tcp", f.spec.To)
			if err != nil {
				log.Printf("forward %s: %v", f.spec.Listen, err)
				local.Close()
				return
			}
			go func() {
				_, _ = io.Copy(remote, local)
				remote.Close()
			}()
			_, _ = io.Copy(local, remote)
			local.Close()
		}()
	}
}

// close shuts the tunnel down, and the connections it carries with it.
func (f *forwarder) close() {
	if f.ln != nil {
		f.ln.Close()
	}
}

// stopForwards closes the tunnels of a session, before it dials again.
func (a *App) stopForwards(s *session.Session) {
	for _, f := range a.forwards[s] {
		f.close()
	}
	delete(a.forwards, s)
}

// pruneForwards closes the tunnels of the sessions that are gone, which is
// what a closed tab leaves behind.
func (a *App) pruneForwards() {
	if len(a.forwards) == 0 {
		return
	}
	live := make(map[*session.Session]bool, len(a.Tabs.All()))
	for _, s := range a.Tabs.All() {
		live[s] = true
	}
	for s := range a.forwards {
		if !live[s] || s.IsClosed() {
			a.stopForwards(s)
		}
	}
}
