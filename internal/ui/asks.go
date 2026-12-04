package ui

// asks.go: the questions the window puts to the user.
// Ask is the card that asks for a password, a passphrase or a host key; HostKey
// and ChangedKey are the two host key fingerprints it shows — the one seen now and
// the one known_hosts remembers.
// The app builds a question when a dial stops on one (app/conn.go, dialAsk), the
// window draws it in dialogs.go, and the answer goes back through State.Act. Read
// this file to know what a question can say; read dialogs.go to know how it looks.

import (
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// HostKey is a host key a connection stopped at, before known_hosts has
// it: what the dialog shows, and what it records when trusted.
type HostKey interface {
	// Type is the algorithm, as ssh names it.
	Type() string
	// Fingerprint is the key, as ssh shows it.
	Fingerprint() string
	// Trust records the key, so the next connection knows it.
	Trust() error
}

// ChangedKey is a host key that differs from the one known_hosts has: the
// question is whether to replace the record, so the dialog shows both.
type ChangedKey interface {
	// Type is the algorithm, as ssh names it.
	Type() string
	// Fingerprint is the key the server gave this time, as ssh shows it.
	Fingerprint() string
	// Old is what known_hosts has for the host, as ssh shows a key.
	Old() []string
	// Replace forgets the record and saves this key.
	Replace() error
}

// Ask is a question a connection stopped at: the host key is unknown, or
// the server wants a password the app does not have.
type Ask struct {
	Host     store.Host
	Addr     string  // where the host resolved to, for the dialog to name
	Password string  // what was tried, retried after the answer
	Key      HostKey // the host key in question, when the key is unknown
	// Changed is the host key that differs from the recorded one, when there
	// is a record to replace.
	Changed ChangedKey
	Value   string // the password prompt's field
	Err     string
	// Busy is a question that has been answered and whose dial is still out:
	// the card stays up and says so, instead of leaving a blank window for as
	// long as the server takes to say no.
	Busy bool
	// Session is the tab the question came from, when it came from a
	// reconnect: the answer dials that tab again instead of opening a new
	// one. Nil is a dial that was opening a tab of its own.
	Session *session.Session
	// TunnelListen is the tunnel the question came from, when it came from
	// starting one: a tunnel borrows a link of its own (ADR-60), so the
	// answer starts that tunnel rather than opening a tab (ADR-66).
	TunnelListen string
}
