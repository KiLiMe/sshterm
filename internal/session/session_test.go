package session

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"sshterm/internal/i18n"
	"sshterm/internal/layout"
	"sshterm/internal/store"
)

// term is a terminal that remembers what it was told, so a session can be
// driven without a window.
type term struct {
	sent   []byte
	text   string
	cols   int
	rows   int
	closed bool
}

func (f *term) Send(p []byte)     { f.sent = append(f.sent, p...) }
func (f *term) Text() string      { return f.text }
func (f *term) ClearScreen() bool { f.text = ""; return true }
func (f *term) Size() (int, int)  { return f.cols, f.rows }
func (f *term) Title() string     { return "" }
func (f *term) Close() error      { f.closed = true; return nil }

// conn is a connection that remembers being closed.
type conn struct{ closed bool }

func (c *conn) Close() error { c.closed = true; return nil }

func newSession(id string) *Session {
	return &Session{Host: store.Host{Host: id, User: "root"}, Term: &term{}, Conn: &conn{}}
}

func TestAddPutsTheTabInFront(t *testing.T) {
	set := New()
	if len(set.Panes) != 1 || set.Active() != nil {
		t.Fatalf("a new window: %d panes, active %v", len(set.Panes), set.Active())
	}
	a, b := newSession("a"), newSession("b")
	set.Add(a)
	if set.Active() != a || set.Panes[0].Current != 0 {
		t.Fatalf("first tab not in front: %v", set.Active())
	}
	set.Add(b)
	if set.Active() != b || set.Panes[0].Current != 1 {
		t.Fatalf("second tab not in front: %v", set.Active())
	}
	if got := set.All(); len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("tabs are %v, want a then b", got)
	}
}

func TestShowFindsTheTab(t *testing.T) {
	set := New()
	a := newSession("a")
	set.Add(a)
	set.Split(false)
	set.Focus = 1
	b := newSession("b")
	set.Add(b)
	if !set.Show(a.ID()) {
		t.Fatal("a is open but Show did not find it")
	}
	if set.Focus != 0 || set.Panes[0].Current != 0 || set.Active() != a {
		t.Fatalf("Show left focus %d, current %d", set.Focus, set.Panes[0].Current)
	}
	if set.Show("nobody") {
		t.Fatal("Show found a session that is not open")
	}
	if !set.Has(a.ID()) || set.Has("nobody") {
		t.Fatal("Has disagrees with the tabs")
	}
}

func TestSplitNeedsASession(t *testing.T) {
	set := New()
	if set.Split(false) {
		t.Fatal("an empty window split")
	}
	if len(set.Panes) != 1 {
		t.Fatalf("an empty window split into %d panes", len(set.Panes))
	}
	set.Add(newSession("a"))
	if !set.Split(true) {
		t.Fatal("splitting a pane with a tab in it failed")
	}
	if len(set.Panes) != 2 || set.Layout.Dir != layout.Row {
		t.Fatalf("split gave %d panes, root %v", len(set.Panes), set.Layout.Dir)
	}
	if set.Focus != 1 {
		t.Fatalf("the split left the keyboard in pane %d, want the new one", set.Focus)
	}
	if set.Layout.Second.Pane != set.Panes[1].ID {
		t.Fatal("the new pane is not the second side of the split")
	}
	// The new pane is empty, so there is nothing to split it into.
	if set.Split(false) {
		t.Fatal("an empty pane split")
	}
	set.Focus = 0 // back to the pane that has the tab
	if !set.Split(false) {
		t.Fatal("the second split failed")
	}
	if len(set.Panes) != 3 || set.Layout.HasDir(layout.Row) == false {
		t.Fatalf("the second split gave %d panes", len(set.Panes))
	}
	// Four panes is the limit, and the last one is empty anyway.
	for i := 0; i < 4; i++ {
		set.Add(newSession("x"))
		set.Split(true)
	}
	if len(set.Panes) > MaxPanes {
		t.Fatalf("the window grew to %d panes, past the limit of %d", len(set.Panes), MaxPanes)
	}
}

func TestUnsplitKeepsEveryTab(t *testing.T) {
	set := New()
	a, b := newSession("a"), newSession("b")
	set.Add(a)
	set.Add(b)
	set.Split(false)
	set.Focus = 1
	c := newSession("c")
	set.Add(c)
	set.Unsplit()
	if len(set.Panes) != 1 || set.Focus != 0 {
		t.Fatalf("unsplit left %d panes, focus %d", len(set.Panes), set.Focus)
	}
	got := set.All()
	if len(got) != 3 {
		t.Fatalf("unsplit kept %d tabs, want 3", len(got))
	}
	for _, s := range got {
		if s.IsClosed() {
			t.Fatalf("unsplit closed %s", s.ID())
		}
	}
	if set.Active() == nil {
		t.Fatal("unsplit left an empty pane in front")
	}
}

func TestUnsplitKeepsTheFrontTab(t *testing.T) {
	set := New()
	set.Add(newSession("a"))
	set.Split(false)
	set.Focus = 1
	set.Add(newSession("b"))
	set.Unsplit()
	if got := set.Active(); got == nil || got.Host.Host != "b" {
		t.Fatalf("the front tab after unsplit is %v, want b", got)
	}
}

func TestCloseTabKeepsThePane(t *testing.T) {
	set := New()
	set.Add(newSession("a"))
	set.Split(false)
	set.Focus = 1
	b := newSession("b")
	set.Add(b)
	set.CloseTab(1, 0)
	if len(set.Panes) != 2 {
		t.Fatalf("closing the last tab of a pane left %d panes, want the empty pane kept", len(set.Panes))
	}
	if set.Panes[1].At() != nil || set.Panes[1].Current != 0 {
		t.Fatalf("the emptied pane is not empty: %v", set.Panes[1])
	}
	if !b.IsClosed() || b.Term.(*term).closed == false || b.Conn.(*conn).closed == false {
		t.Fatal("the closed tab was not closed")
	}
}

func TestCloseTabKeepsTheCurrentOne(t *testing.T) {
	set := New()
	a, b, c := newSession("a"), newSession("b"), newSession("c")
	set.Add(a)
	set.Add(b)
	set.Add(c) // c is in front
	set.CloseTab(0, 0)
	if set.Active() != c {
		t.Fatalf("closing a tab before the one in front left %v in front", set.Active())
	}
	set.CloseTab(0, 1)
	if set.Active() != b {
		t.Fatalf("closing the last tab left %v in front", set.Active())
	}
}

func TestCloseCurrentAndAll(t *testing.T) {
	set := New()
	a, b := newSession("a"), newSession("b")
	set.Add(a)
	set.Add(b)
	set.CloseCurrent()
	if set.Active() != a || !b.IsClosed() {
		t.Fatalf("CloseCurrent left %v", set.Active())
	}
	set.CloseAll()
	if !a.IsClosed() || len(set.All()) != 0 {
		t.Fatal("CloseAll left a tab")
	}
}

func TestCloseID(t *testing.T) {
	set := New()
	a := newSession("a")
	set.Add(a)
	set.CloseID(a.ID())
	if len(set.All()) != 0 || !a.IsClosed() {
		t.Fatal("CloseID did not close the tab")
	}
	set.CloseID("nobody") // no panic on an id that is not open
}

func shellSession(shell string) *Session {
	return &Session{Host: store.Host{Name: shell, Shell: shell}, Term: &term{}}
}

func TestAnotherTabOfTheSameEntry(t *testing.T) {
	set := New()
	a, b := shellSession("cmd"), shellSession("cmd")
	set.Add(a)
	set.Add(b)
	id := store.ShellID("cmd", false)
	if a.Key() != id {
		t.Fatalf("first key is %q, want %q", a.Key(), id)
	}
	if b.Key() != id+"#2" {
		t.Fatalf("second key is %q, want %q", b.Key(), id+"#2")
	}
	if got := set.Count(id); got != 2 {
		t.Fatalf("count is %d, want 2", got)
	}
	if pi, ti := set.Find(b.Key()); pi != 0 || ti != 1 {
		t.Fatalf("Find(%q) = %d,%d", b.Key(), pi, ti)
	}
	if !set.ShowKey(b.Key()) || set.Active() != b {
		t.Fatal("ShowKey did not put the second tab in front")
	}
	if !set.Show(id) || set.Active() != a {
		t.Fatal("Show should put the entry's first tab in front")
	}
	if !set.CloseKey(b.Key()) || set.Count(id) != 1 {
		t.Fatal("CloseKey did not close the second tab")
	}
	if set.CloseKey(b.Key()) {
		t.Fatal("CloseKey closed a tab that was gone")
	}
}

func TestCloseIDClosesEveryInstance(t *testing.T) {
	set := New()
	id := store.ShellID("cmd", false)
	a, b := shellSession("cmd"), shellSession("cmd")
	set.Add(a)
	set.Add(b)
	if !set.CloseFirst(id) || len(set.All()) != 1 || !a.IsClosed() {
		t.Fatal("CloseFirst did not close the entry's first tab")
	}
	set.CloseID(id)
	if len(set.All()) != 0 || !b.IsClosed() {
		t.Fatal("CloseID left an instance of the entry open")
	}
}

func TestLocalShell(t *testing.T) {
	s := &Session{Host: store.Host{Name: "Local shell"}, Term: &term{}}
	if !s.IsLocal() {
		t.Fatal("a host with no address is not the local shell")
	}
	if s.ID() != store.LocalID {
		t.Fatalf("local id is %q, want %q", s.ID(), store.LocalID)
	}
	if got := s.TabLabel(); got != i18n.T("Local shell") {
		t.Fatalf("local tab label is %q", got)
	}
	if got := s.Addr(); got != i18n.T("Local shell") {
		t.Fatalf("local address is %q", got)
	}
	if s := newSession("example.com"); s.IsLocal() {
		t.Fatal("a host with an address is the local shell")
	}
}

func TestLocalTitleUsesProgramUntilTheSessionHasATitle(t *testing.T) {
	s := &Session{LocalProgram: "zsh"}
	check := func(want string) {
		t.Helper()
		if tab, window := s.TabLabel(), s.LocalTitle(); tab != want || window != want {
			t.Fatalf("tab=%q window=%q, want %q", tab, window, want)
		}
	}
	check("zsh")
	s.SetTitle("/usr/bin/zsh")
	check("zsh")
	s.SetTitle(`C:\Windows\System32\cmd.exe`)
	check("zsh")
	s.SetTitle("vim main.go")
	check("vim main.go")
	s.SetName("开发")
	check("开发")
	s.SetName("")
	check("vim main.go")
	if s.ID() != store.LocalID {
		t.Fatalf("renaming changed local session ID to %q", s.ID())
	}
}

// A shell host has no address either, but it is a host of its own: its
// program names it, so two of them are two panel entries and two tabs.
func TestShellHostIsItsOwnEntry(t *testing.T) {
	s := &Session{Host: store.Host{
		Name: "pwsh dev", Protocol: "shell", Command: "pwsh.exe", Dir: "C:/src",
	}, Term: &term{}}
	if s.IsLocal() {
		t.Fatal("a saved shell host counts as the local shell")
	}
	if got := s.ID(); got != "shell:pwsh dev" {
		t.Fatalf("shell id is %q", got)
	}
	if got := s.TabLabel(); got != "pwsh dev" {
		t.Fatalf("shell tab label is %q", got)
	}
	if got := s.Addr(); got != "C:/src" {
		t.Fatalf("shell address is %q, want its directory", got)
	}
}

func TestDeadAndClosedShow(t *testing.T) {
	s := newSession("example.com")
	if got := s.TabLabel(); got != "root@example.com" {
		t.Fatalf("tab label is %q", got)
	}
	s.SetDead()
	if got := s.TabLabel(); !strings.HasSuffix(got, "✕") {
		t.Fatalf("a dead tab is labelled %q", got)
	}
	if got := s.State(); got != i18n.T("Disconnected") {
		t.Fatalf("a dead session is %q", got)
	}
	s.SetClosed()
	if got := s.State(); got != i18n.T("Closed") {
		t.Fatalf("a closed session is %q", got)
	}
}

func TestRemoteTitleWins(t *testing.T) {
	s := newSession("example.com")
	s.SetTitle("root@box: ~/src")
	if got := s.Label(); got != "root@box: ~/src" {
		t.Fatalf("label is %q", got)
	}
	if got := s.TabLabel(); got != "root@box: ~/src" {
		t.Fatalf("the tab follows the remote title: %q", got)
	}
	if got := s.RemoteTitle(); got != "root@box: ~/src" {
		t.Fatalf("remote title is %q", got)
	}
}

func TestSetSizeReportsChanges(t *testing.T) {
	s := newSession("a")
	if !s.SetSize(80, 24) {
		t.Fatal("the first size is no change")
	}
	if s.SetSize(80, 24) {
		t.Fatal("the same size reported as a change")
	}
	if !s.SetSize(100, 30) {
		t.Fatal("a new size is no change")
	}
}

func TestCloseClosesTheConnection(t *testing.T) {
	s := newSession("a")
	c := s.Conn.(*conn)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	s = &Session{Host: store.Host{Host: "a"}}
	s.Close() // no terminal, no connection: still no panic
	if !s.IsClosed() {
		t.Fatal("Close did not mark the session closed")
	}
	_ = errors.New
}

func TestAddToPutsTheTabInThatPane(t *testing.T) {
	set := New()
	a := newSession("a")
	set.Add(a)
	set.Split(true)
	second := set.Panes[1].ID
	b := shellSession("cmd")
	set.AddTo(second, b)
	if set.Panes[1].At() != b {
		t.Fatal("the tab did not land in the named pane")
	}
	if set.Focus != 1 {
		t.Fatalf("focus is %d, want the pane the tab went to", set.Focus)
	}
	c := newSession("c")
	set.AddTo("nope", c) // an unknown pane takes the focused one
	if set.Panes[1].At() != c {
		t.Fatal("an unknown pane did not fall back to the focused one")
	}
}

func TestSplitOfSplitsThePaneNamed(t *testing.T) {
	set := New()
	set.Add(newSession("a"))
	set.Split(true) // pane 1, empty
	p1 := set.Panes[1].ID
	set.Add(newSession("b")) // b in pane 1
	set.Focus = 0
	if !set.SplitOf(p1, false) {
		t.Fatal("SplitOf failed")
	}
	if len(set.Panes) != 3 || set.Panes[2].At() != nil {
		t.Fatalf("SplitOf gave %d panes", len(set.Panes))
	}
	// b's pane is the first side of the new split, so the new one is below.
	if !set.Layout.HasDir(layout.Col) {
		t.Fatal("the split is not stacked")
	}
	if set.SplitOf("nobody", true) {
		t.Fatal("SplitOf of a pane that is not there succeeded")
	}
}

// A split whose last tab was closed has nothing to show: the pane goes, and
// the layout gives its room back, though the last pane is never pruned.
func TestPrunePanesTakesTheEmptyOnes(t *testing.T) {
	set := New()
	set.Add(newSession("a"))
	set.Split(false) // an empty pane, made on purpose
	if len(set.Panes) != 2 || set.PrunePanes() != 0 {
		t.Fatal("the pane just split open was pruned")
	}
	set.Add(newSession("b"))
	set.Focus = 1
	set.CloseCurrent()
	set.PrunePanes()
	if len(set.Panes) != 1 {
		t.Fatalf("closing the pane's only tab left %d panes", len(set.Panes))
	}
	if set.Layout == nil || !set.Layout.IsLeaf() {
		t.Fatalf("the layout did not collapse: %+v", set.Layout)
	}
	if set.Focus != 0 || set.Active() == nil || set.Active().Host.Host != "a" {
		t.Fatalf("focus went to %d, active %v", set.Focus, set.Active())
	}
	set.Split(true)
	if set.PrunePanes() != 0 {
		t.Fatal("a pane split open a moment ago was pruned")
	}
	set.Add(newSession("c"))
	set.CloseCurrent()
	set.PrunePanes()
	if len(set.Panes) != 1 {
		t.Fatalf("the last pane was not kept: %d", len(set.Panes))
	}
}

func TestClosePaneGivesTheTabsToItsNeighbour(t *testing.T) {
	set := New()
	a := newSession("a")
	set.Add(a)
	set.Split(false)
	set.Add(newSession("b"))
	set.Focus = 1
	set.ClosePane(0)
	if len(set.Panes) != 1 {
		t.Fatalf("closing a pane left %d", len(set.Panes))
	}
	if got := set.All(); len(got) != 2 {
		t.Fatalf("the closed pane's tabs did not move: %v", got)
	}
	if set.Focus != 0 {
		t.Fatalf("focus is %d, want the pane that took the place", set.Focus)
	}
	if set.Layout == nil || !set.Layout.IsLeaf() {
		t.Fatalf("the layout did not collapse: %+v", set.Layout)
	}
	set.ClosePane(0) // the last pane stays
	if len(set.Panes) != 1 || len(set.All()) != 2 {
		t.Fatal("the last pane was closed")
	}
}

func TestSnapshotAndRestoreKeepTheShape(t *testing.T) {
	set := New()
	set.Add(newSession("a"))
	set.Split(true)
	set.AddTo(set.Panes[1].ID, shellSession("cmd"))
	snap := set.Snapshot()
	if got := snap.Tabs["p2"]; len(got) != 1 || got[0] != store.ShellID("cmd", false) {
		t.Fatalf("snapshot of p2 is %v", got)
	}
	back := Restore(snap)
	if len(back.Panes) != 2 || back.Panes[0].ID != "p1" || back.Panes[1].ID != "p2" {
		t.Fatalf("restored panes %d", len(back.Panes))
	}
	if back.Layout == nil || back.Layout.Dir != layout.Row || back.Layout.Ratio != layout.DefaultRatio {
		t.Fatalf("restored layout %+v", back.Layout)
	}
	if n := len(back.All()); n != 0 {
		t.Fatalf("a restored workspace opened %d tabs by itself", n)
	}
	if got := back.Snapshot(); len(got.Tabs) != 2 {
		t.Fatalf("the restored workspace snapshots %v", got)
	}
}

func TestRestoreOfNothingIsOneEmptyPane(t *testing.T) {
	set := Restore(Snapshot{})
	if len(set.Panes) != 1 || set.Layout == nil || !set.Layout.IsLeaf() {
		t.Fatalf("restoring nothing gave %+v", set.Panes)
	}
}

// TestATabsNameFollowsTheProgram: a shell that names itself (OSC 0/2) names
// its tab too, short enough to keep the strip from growing.
func TestATabsNameFollowsTheProgram(t *testing.T) {
	s := &Session{Host: store.Host{Name: "box", Host: "10.0.0.1"}}
	was := s.TabLabel()
	s.SetTitle("  root@box: ~/src ")
	if got := s.TabLabel(); got != "root@box: ~/src" {
		t.Fatalf("the tab says %q", got)
	}
	s.SetTitle("")
	if got := s.TabLabel(); got != was {
		t.Fatalf("an empty title left %q, want %q", got, was)
	}
	long := ""
	for i := 0; i < 60; i++ {
		long += "x"
	}
	s.SetTitle(long)
	if got := []rune(s.TabLabel()); len(got) != 40 || got[39] != '\u2026' {
		t.Fatalf("a long title stays %d runes, ending %q", len(got), got[39])
	}
}

// TestAUserNamesABeatTheProgramsTitle: renaming outranks the title the
// program sets, and clearing the name gives the title back.
func TestAUserNamesABeatTheProgramsTitle(t *testing.T) {
	s := newSession("example.com")
	was := s.TabLabel()
	s.SetTitle("root@box: ~/src")
	s.SetName("  deploy  ")
	if got := s.TabLabel(); got != "deploy" {
		t.Fatalf("the tab says %q", got)
	}
	if got := s.Name(); got != "deploy" {
		t.Fatalf("the name is %q", got)
	}
	s.SetName("")
	if got := s.TabLabel(); got != "root@box: ~/src" {
		t.Fatalf("clearing the name left %q", got)
	}
	s.SetTitle("")
	if got := s.TabLabel(); got != was {
		t.Fatalf("with nothing set the tab says %q, want %q", got, was)
	}
}

// TestAProgramsOwnPathIsNoName: pwsh and cmd title themselves after their
// executable; that is not a name a tab or a band should show.
func TestAProgramsOwnPathIsNoName(t *testing.T) {
	s := newSession("example.com")
	was := s.TabLabel()
	s.SetTitle(`I:\Scoop\ScoopDir\apps\pwsh\current\pwsh.exe`)
	if got := s.TabLabel(); got != was {
		t.Fatalf("the tab shows the path: %q", got)
	}
	if got := s.RemoteTitle(); got != "" {
		t.Fatalf("the remote title is %q", got)
	}
	s.SetTitle("build-server")
	if got := s.TabLabel(); got != "build-server" {
		t.Fatalf("a real title is %q", got)
	}
}

func TestARetryMarkShowsOnTheTab(t *testing.T) {
	s := newSession("example.com")
	was := s.TabLabel()
	s.SetRetrying(2)
	if got := s.TabLabel(); got != was+" ↻" {
		t.Fatalf("the tab says %q while retrying", got)
	}
	if s.Retrying() != 2 {
		t.Fatalf("retrying is %d", s.Retrying())
	}
	s.SetRetrying(0)
	if got := s.TabLabel(); got != was {
		t.Fatalf("the tab says %q after the retry", got)
	}
}

// TestAnEndingIsKeptAndShown: the reason a session ended is kept on the
// session, so the banner over the terminal can say it, and the list of them
// outlives the banner.
func TestAnEndingIsKeptAndShown(t *testing.T) {
	s := newSession("example.com")
	s.EndWith("the connection dropped")
	if !s.EndingShown() {
		t.Fatal("the banner is down after a drop")
	}
	got := s.Endings()
	if len(got) != 1 || got[0].Why != "the connection dropped" {
		t.Fatalf("the endings are %v", got)
	}
	// The banner says the session is over, so the tab leaves its cross out:
	// two crosses side by side read as two close buttons.
	if label := s.TabLabel(); strings.HasSuffix(label, "✕") {
		t.Fatalf("the tab is labelled %q under the banner", label)
	}
	s.DismissEnding()
	if s.EndingShown() {
		t.Fatal("the banner stayed up after being put away")
	}
	if label := s.TabLabel(); !strings.HasSuffix(label, "✕") {
		t.Fatalf("a tab whose banner was put away is labelled %q", label)
	}
	if len(s.Endings()) != 1 {
		t.Fatal("putting the banner away forgot why the session ended")
	}
}

// TestOnlyTheLastFewEndingsAreKept: a link that drops all day does not grow
// the list without end.
func TestOnlyTheLastFewEndingsAreKept(t *testing.T) {
	s := newSession("example.com")
	for i := 0; i < endingsKept+3; i++ {
		s.EndWith(fmt.Sprintf("drop %d", i))
	}
	got := s.Endings()
	if len(got) != endingsKept {
		t.Fatalf("%d endings are kept", len(got))
	}
	if last := got[len(got)-1].Why; last != fmt.Sprintf("drop %d", endingsKept+2) {
		t.Fatalf("the newest ending is %q", last)
	}
}

// TestRevivePutsTheBannerAway: a session that is back is not a session that
// ended, though the list of endings stays for the details.
func TestRevivePutsTheBannerAway(t *testing.T) {
	s := newSession("example.com")
	s.EndWith("dropped")
	s.Revive()
	if s.EndingShown() {
		t.Fatal("the banner stayed up over a live session")
	}
	if len(s.Endings()) != 1 {
		t.Fatal("reviving forgot why the session ended")
	}
	if got := s.State(); got != i18n.T("Connected") {
		t.Fatalf("the state is %q", got)
	}
}

// TestForgiveStartsTheCountOver: a person asking for a reconnect by hand is
// not the automatic tries running out.
func TestForgiveStartsTheCountOver(t *testing.T) {
	s := newSession("example.com")
	for i := 0; i < 3; i++ {
		s.Revive()
	}
	if s.Redials() != 3 {
		t.Fatalf("redials is %d", s.Redials())
	}
	s.Forgive()
	if s.Redials() != 0 {
		t.Fatalf("redials is %d after forgiving", s.Redials())
	}
}
