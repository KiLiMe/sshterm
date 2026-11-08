package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"sshterm/internal/session"
	"sshterm/internal/store"
)

// TestSSHPageShowsAProxyAsAProxy: a forward with SOCKS set has no address of
// its own to reach, so the page says what it is instead of leaving an empty
// second box.
func TestSSHPageShowsAProxyAsAProxy(t *testing.T) {
	st := &State{Act: &idle{}, Tabs: session.New(), NewTab: TabSSH}
	st.Form.Forwards = []store.Forward{
		{Listen: "127.0.0.1:8080", To: "localhost:80"},
		{Listen: "127.0.0.1:1080", SOCKS: true},
	}
	tt := ui.NewTester(func(c *ui.Context) { st.sshPage(c) }, 700, 900)
	if !tt.HasText("SOCKS5") {
		t.Fatal("the proxy row does not say it is a proxy")
	}
	// One tunnel keeps its arrow between the two boxes; the proxy row has
	// none, so the page has exactly one.
	arrows := 0
	for _, s := range tt.Texts() {
		if s == "→" {
			arrows++
		}
	}
	if arrows != 1 {
		t.Fatalf("%d arrows on the page, wanted one", arrows)
	}
}
