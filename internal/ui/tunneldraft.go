// tunneldraft.go is what the tunnel form's text means: the tunnel it would
// be saved as (ForwardOf), the preview of that tunnel, and what the boxes say
// while they are typed in. The app checks the same things again on close
// (internal/app/tunnelform.go); these are the answers that come first.
package ui

import (
	"fmt"
	"strconv"
	"strings"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/store"
)

// tunnelListenIssue is what the form's own text says about where it listens:
// a port that is not one, and an address another tunnel of the same host
// already holds. The app checks both again when the window closes — this is the
// one that answers while the text is being typed.
func (st *State) tunnelListenIssue(f *TunnelForm) string {
	port := strings.TrimSpace(f.Port)
	if port != "" && !portIn(port, 0) {
		return T("The listen port must be a number from 0 to 65535, 0 for one the system picks.")
	}
	if f.Host == "" || port == "" {
		return ""
	}
	want := f.Bind + ":" + port
	for _, tn := range st.Tunnels {
		if tn.Host != f.Host || tn.Spec.Listen != want {
			continue
		}
		// The tunnel being edited holds its own address, and is not in its
		// own way.
		if from := st.TunnelFrom; from != nil && from.Host == f.Host && from.Listen == want {
			continue
		}
		return T("This host already has a tunnel on that address.")
	}
	return ""
}

// tunnelTargetIssue is the same for the place the tunnel carries to: a port
// that is not a port, and an address left out while a port was typed.

// tunnelTargetIssue is the same for the place the tunnel carries to: a port
// that is not a port, and an address left out while a port was typed.
func (st *State) tunnelTargetIssue(f *TunnelForm) string {
	if f.Kind == "socks" {
		return ""
	}
	port := strings.TrimSpace(f.ToPort)
	if port == "" {
		return ""
	}
	if !portIn(port, 1) {
		return T("The target port must be a number from 1 to 65535.")
	}
	if strings.TrimSpace(f.ToHost) == "" {
		return T("The target address is missing.")
	}
	return ""
}

// portIn says whether text is a port in range, the way the app reads one.

// fieldNote is what a field says under itself when what is typed cannot be
// kept: red, on one line, whole in the tooltip.
func fieldNote(c *myui.Context, msg string) {
	if msg == "" {
		return
	}
	myui.Text(c, msg).FontSize(10).TextColor(c.Theme().Danger).SingleLine().Tooltip(msg)
}

// tunnelListenIssue is what the form's own text says about where it listens:
// a port that is not one, and an address another tunnel of the same host
// already holds. The app checks both again when the window closes — this is the
// one that answers while the text is being typed.

// portIn says whether text is a port in range, the way the app reads one.
func portIn(s string, low int) bool {
	n, err := strconv.Atoi(s)
	return err == nil && n >= low && n <= 65535
}

// tunnelPreview is what the form says the tunnel will be, in the words the
// list will show it in: a port not typed yet is a "?", and 0 a port the system
// picks.
func tunnelPreview(f TunnelForm) string {
	port := orQ(f.Port)
	if port == "0" {
		port = T("any")
	}
	to := orQ(f.ToHost) + ":" + orQ(f.ToPort)
	if strings.TrimSpace(f.ToHost) == "" && strings.TrimSpace(f.ToPort) == "" {
		// Nowhere yet: one ?, which is what the preview says about a field
		// nobody has typed in.
		to = orQ("")
	}
	listen := f.Bind + ":" + port
	if f.Bind == "" {
		listen = "?:" + port
	}
	switch f.Kind {
	case "socks":
		return fmt.Sprintf("%s %s", T("SOCKS5"), listen)
	case "remote":
		// The server listens and this side is reached: the same order the
		// list shows it in.
		return fmt.Sprintf("%s %s ← %s", T("Remote"), to, listen)
	}
	return fmt.Sprintf("%s %s → %s", T("Local"), listen, to)
}

// orQ is what the preview writes for a field nobody has typed in yet.
func orQ(s string) string {
	if strings.TrimSpace(s) == "" {
		return "?"
	}
	return strings.TrimSpace(s)
}

// ForwardOf is the spec the form describes, for the app to keep: the addresses
// joined, and the kind as the two flags the store has.
func ForwardOf(f TunnelForm) store.Forward {
	to := strings.TrimSpace(f.ToHost) + ":" + strings.TrimSpace(f.ToPort)
	if strings.TrimSpace(f.ToHost) == "" && strings.TrimSpace(f.ToPort) == "" {
		// A tunnel nobody has said the place for keeps no place: "":" would
		// be an address that is none, and the host it sits on would carry it.
		to = ""
	}
	spec := store.Forward{
		Name:   strings.TrimSpace(f.Name),
		Listen: f.Bind + ":" + strings.TrimSpace(f.Port),
		To:     to,
	}
	switch f.Kind {
	case "socks":
		spec.SOCKS, spec.To = true, ""
	case "remote":
		spec.Remote = true
	}
	// A checked box is the stored default: nil reads as on, so a tunnel that
	// opens when the program starts writes nothing and an untouched form
	// compares equal.
	if !f.Auto {
		auto := false
		spec.Auto = &auto
	}
	return spec
}
