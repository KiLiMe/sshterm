// link.go is a connection a host's tunnels borrow: one of its own, dialed with
// the host's own settings, and kept while anything waits on it.
//
// A tunnel used to ride the session it was started from, which made it go with
// the tab, unreachable from a window with no tab of that host open, and
// impossible to keep while the terminal was closed. A link is what lets a
// tunnel be switched on by itself and outlive the terminal: the terminal has
// its own connection, the files view has one, and the tunnels borrow this one.
//
// A link knows nothing of what runs on it: it hands itself to whoever asks for
// it and is let go when they are done. The tunnels are on the other side of
// that (tunnelrun.go).
package app

import (
	"fmt"
	"log"

	"golang.org/x/crypto/ssh"
)

// link is one such connection. Its state is on the UI thread: what talks to the
// server is only the client.
type link struct {
	// host is the id of the host it connects to.
	host   string
	client *ssh.Client
	jump   *ssh.Client

	// dialing says a dial is in flight, so that a second borrower asking at
	// the same moment waits for it instead of dialing again.
	dialing bool
	// why says why the last dial failed: what was borrowing the link says it
	// on its rows, which is the only place it is worth saying.
	why error
	// code is why the last dial failed, as the code the rows speak: the same
	// failure means different things to a user, and one of them can be asked
	// about (codeNoCreds, ADR-66).
	code string
	// secret is the password a borrower supplied for this dial, when it gave
	// one: a tunnel asked to start from a prompt dials with what was typed,
	// not with what the vault has (which may be nothing).
	secret string
	// waiting are the borrowers that asked while the dial was under way, told
	// how it went as soon as it is over.
	waiting []func(l *link, err error)
}

// linkTo is the link of a host, made empty if it had none. UI thread only.
func (a *App) linkTo(id string) *link {
	if a.links == nil {
		a.links = map[string]*link{}
	}
	if l := a.links[id]; l != nil {
		return l
	}
	l := &link{host: id}
	a.links[id] = l
	return l
}

// linkOf is the link of a host, whatever state it is in, or nil when the host
// has none.
func (a *App) linkOf(id string) *link { return a.links[id] }

// borrowLink is the link of a host, dialing it when it is not up, and answers
// it to up once the attempt is over: with the link when it came up, with the
// error when it did not. A link that is already up is answered at once.
// UI thread only.
func (a *App) borrowLink(id string, up func(l *link, err error)) *link {
	return a.borrowLinkWith(id, "", up)
}

// borrowLinkWith is borrowLink with the password to dial with, when the
// borrower was just given one: it is used for this dial only, so that a link
// dialed later goes back to what the vault keeps.
func (a *App) borrowLinkWith(id, secret string, up func(l *link, err error)) *link {
	l := a.linkTo(id)
	if secret != "" {
		l.secret = secret
	}
	if l.client != nil {
		up(l, nil)
		return l
	}
	l.waiting = append(l.waiting, up)
	a.dialLink(l)
	return l
}

// dialLink dials a link in the background and answers the borrowers waiting for
// it. The host is read here, on the UI thread, since the password comes from
// the vault and the settings: what runs off the thread is the handshake only.
func (a *App) dialLink(l *link) {
	if l.client != nil || l.dialing {
		return
	}
	i, err := a.hostAt(l.host)
	if err != nil {
		l.why, l.code = err, codeLinkFailed
		a.answer(l, err)
		return
	}
	cfg := sshConfigOf(a.Hosts[i], a.secretOf(a.Hosts[i]), a.Insecure)
	if l.secret != "" {
		// Spent on this dial: the next one asks the vault again, which keeps
		// a password only when the user said to.
		cfg.Password, l.secret = l.secret, ""
	}
	l.dialing, l.why, l.code = true, nil, ""
	go func() {
		// The same name a tab dials: the host in the file may be an alias in
		// ~/.ssh/config, with the real name, the port and the key in it.
		client, jump, err := dialClient(dialConfig(cfg))
		a.Do(func() {
			l.dialing = false
			if a.links[l.host] != l {
				// Let go while the dial was in flight: what came back is
				// nobody's now.
				if client != nil {
					client.Close()
				}
				if jump != nil {
					jump.Close()
				}
				return
			}
			if err != nil {
				l.why = fmt.Errorf("%w", err)
				l.code = linkCode(err)
				log.Printf("tunnel link %s: %s: %v", l.host, l.code, err)
				a.answer(l, err)
				a.Invalidate()
				return
			}
			l.client, l.jump = client, jump
			a.answer(l, nil)
			a.Invalidate()
		})
	}()
}

// linkCode is why a dial failed, as the code the rows speak: a host with
// nothing to log in with is a question waiting to be asked, everything else is
// the network's answer (ADR-66).
func linkCode(err error) string {
	if wantsPassword(err) {
		return codeNoCreds
	}
	return codeLinkFailed
}

// answer tells the borrowers that waited for a dial how it went, and forgets
// them: a borrower that needs the link again asks for it again.
func (a *App) answer(l *link, err error) {
	waiting := l.waiting
	l.waiting = nil
	for _, up := range waiting {
		up(l, err)
	}
}

// closeLink lets a link go: its connection, and the entry the state keeps. It
// is closed when nothing borrows it any more; a dial still in flight finds it
// gone and drops what it got.
func (a *App) closeLink(l *link) {
	if a.links[l.host] == l {
		delete(a.links, l.host)
	}
	if l.client != nil {
		l.client.Close()
		l.client = nil
	}
	if l.jump != nil {
		l.jump.Close()
		l.jump = nil
	}
}

// closeLinks lets every link go, which is what the window does before it saves
// its state: the tunnels stop first, since a forwarder outlives its client.
func (a *App) closeLinks() {
	a.closeRuns()
	for _, l := range a.links {
		a.closeLink(l)
	}
	a.links = nil
}
