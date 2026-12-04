// address.go is what an ssh address names: where the host is, and the user
// and the port written with it. The host box of the dialog takes the forms
// ssh takes on a command line, and so does ProxyJump in ~/.ssh/config, so
// both read them here.
package app

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// address is an ssh address taken apart: where it is, and who to be there.
type address struct {
	User string
	Host string
	Port int // 0 when the address names no port
}

// parseAddress reads the forms ssh accepts on a command line: host,
// user@host, host:port and user@host:port, with an IPv6 host in brackets. A
// tail that is not a port is an error rather than part of the host's name: a
// host that kept it would fail at the resolver instead, as a name no
// database knows.
func parseAddress(s string) (address, error) {
	a := address{}
	rest := strings.TrimSpace(s)
	if strings.Count(rest, "@") > 1 {
		return address{}, errors.New("An address is user@host: one @, with a name on both sides.")
	}
	if i := strings.Index(rest, "@"); i >= 0 {
		a.User, rest = strings.TrimSpace(rest[:i]), rest[i+1:]
		if a.User == "" {
			return address{}, errors.New("An address is user@host: one @, with a name on both sides.")
		}
	}
	host, port, named, err := splitPort(rest)
	if err != nil {
		return address{}, err
	}
	if host == "" {
		return address{}, errors.New("Host is required.")
	}
	a.Host = host
	if named {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return address{}, errors.New("Port must be a number from 1 to 65535.")
		}
		a.Port = n
	}
	return a, nil
}

// splitPort takes the port off the end of an address, and says whether the
// address named one: "host:22" and "[::1]:22" have one, a bare host and a
// bare IPv6 address have none. A host:port whose port is not a number is
// left to the caller, with named true, so that it can say what is wrong.
func splitPort(s string) (host, port string, named bool, err error) {
	if h, p, e := net.SplitHostPort(s); e == nil {
		return h, p, true, nil
	}
	switch {
	case strings.HasPrefix(s, "["):
		end := strings.Index(s, "]")
		if end < 0 {
			return "", "", false, errors.New("A bracketed host closes its bracket, as [::1]:22.")
		}
		if end != len(s)-1 {
			return "", "", false, errors.New("A bracketed host takes the port after it, as [::1]:22.")
		}
		return s[1:end], "", false, nil
	case strings.Count(s, ":") == 1:
		// One colon and SplitHostPort would not take it: the port is what
		// follows, digits or not.
		i := strings.Index(s, ":")
		return s[:i], s[i+1:], true, nil
	}
	// No colon at all, or a bare IPv6 address, which is a host and nothing else.
	return s, "", false, nil
}

// conflict is the address and the box beside it naming different values for
// the same part: the two have to be settled by hand, since picking one of
// them would be picking a host nobody asked to reach.
type conflict struct {
	User         bool // the user, or else the port
	Address, Box string
}

func (c conflict) Error() string {
	if c.User {
		return fmt.Sprintf("the address names %s, the user is %s: keep one", c.Address, c.Box)
	}
	return fmt.Sprintf("the address names port %s, the port is %s: keep one", c.Address, c.Box)
}

// says is the complaint as the dialog words it: the tool has no field to
// put it under and gets Error instead.
func (c conflict) says() string {
	if c.User {
		return fmt.Sprintf(T("The address names %s, the user is %s: keep one."), c.Address, c.Box)
	}
	return fmt.Sprintf(T("The address names port %s, the port is %s: keep one."), c.Address, c.Box)
}

// mergeAddress fills what the box beside the host names into the address: a
// part both of them name has to agree.
func mergeAddress(addr address, user string, port int) (address, error) {
	out := addr
	switch {
	case addr.User == "":
		out.User = user
	case user != "" && user != addr.User:
		return address{}, conflict{User: true, Address: addr.User, Box: user}
	}
	switch {
	case addr.Port == 0:
		out.Port = port
	case port != 0 && port != addr.Port:
		return address{}, conflict{Address: strconv.Itoa(addr.Port), Box: strconv.Itoa(port)}
	}
	return out, nil
}

// healed gives back the host of a file written before the address box read
// ssh addresses: the whole of it landed in Host (`user@frp.example`), with no
// user and no port, and the dial then looked the user up as part of the name.
// What the file already says wins — nobody is here to be asked, and half an
// answer is better than a refused row — and a host that does not read as an
// address at all (a shell, a name with a typo in it) comes back untouched.
func healed(h host) host {
	addr, err := parseAddress(h.Host)
	if err != nil {
		return h
	}
	if h.User == "" {
		h.User = addr.User
	}
	if h.Port == 0 {
		h.Port = addr.Port
	}
	h.Host = addr.Host
	return h
}
