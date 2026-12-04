package ui

// transfer_test.go tests the bar above the file list: which copies it names,
// which one it offers to stop, and what it says once there are many.

import (
	"fmt"
	"strings"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
)

// cancelling is an idle Actions that remembers which transfer a click asked
// to stop, to hold or to let go on.
type cancelling struct {
	idle
	stopped []int
	held    []int
	let     []int
}

func (c *cancelling) CancelTransfer(id int) { c.stopped = append(c.stopped, id) }
func (c *cancelling) PauseTransfer(id int)  { c.held = append(c.held, id) }
func (c *cancelling) ResumeTransfer(id int) { c.let = append(c.let, id) }

func TestTheTransferBarStopsTheCopyItNames(t *testing.T) {
	act := &cancelling{}
	st := &State{Act: act, Transfers: []*Transfer{
		{ID: 7, Name: "big.iso", Done: 40, Total: 100},
		{ID: 8, Name: "small.txt", Done: 10, Total: 10, Ended: true},
	}}
	tt := myui.NewTester(func(c *myui.Context) { st.transferBar(c) }, 420, 120)
	if !tt.HasText("big.iso") || !tt.HasText("small.txt") {
		t.Fatalf("the bar does not name both copies: %v", tt.Texts())
	}
	// The ended one has nothing left to stop, so there is one cross for one
	// copy in flight.
	r, ok := tt.Find("✕")
	if !ok {
		t.Fatalf("the copy in flight has no cross: %v", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if len(act.stopped) != 1 || act.stopped[0] != 7 {
		t.Fatalf("the cross stopped %v, want the copy in flight, 7", act.stopped)
	}
}

func TestTheTransferBarSaysHowManyItHides(t *testing.T) {
	var list []*Transfer
	for i := 0; i < transferRows+2; i++ {
		list = append(list, &Transfer{ID: i + 1, Name: fmt.Sprintf("f%d", i+1), Ended: true})
	}
	st := &State{Act: &idle{}, Transfers: list}
	tt := myui.NewTester(func(c *myui.Context) { st.transferBar(c) }, 420, 160)
	if !tt.HasText(fmt.Sprintf(i18n.T("%d more"), 2)) {
		t.Fatalf("the bar does not say two copies are out of sight: %v", tt.Texts())
	}
	if tt.HasText("f1") || tt.HasText("f2") {
		t.Fatalf("the bar draws the oldest copies instead of the newest: %v", tt.Texts())
	}
	if !tt.HasText(fmt.Sprintf("f%d", transferRows+2)) {
		t.Fatalf("the bar does not draw the newest copy: %v", tt.Texts())
	}
}

// TestTheTransfersViewHoldsAndStops: a copy in flight has both buttons, and
// a paused one offers to go on rather than to be paused again.
func TestTheTransfersViewHoldsAndStops(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	act := &cancelling{}
	st := &State{Act: act, Transfers: []*Transfer{
		{ID: 1, Name: "big.iso", Done: 40, Total: 100, Speed: 1 << 20},
		{ID: 2, Name: "held.bin", Done: 10, Total: 100, Paused: true},
	}}
	tt := myui.NewTester(func(c *myui.Context) { st.transferView(c) }, 420, 200)
	for _, want := range []string{"big.iso", "held.bin", i18n.T("Pause"), i18n.T("Resume")} {
		if !tt.HasText(want) {
			t.Fatalf("the view does not say %q: %v", want, tt.Texts())
		}
	}
	if r, ok := tt.Find(i18n.T("Pause")); ok {
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	}
	if len(act.held) != 1 || act.held[0] != 1 {
		t.Fatalf("Pause held %v, want the copy in flight, 1", act.held)
	}
	if r, ok := tt.Find(i18n.T("Resume")); ok {
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	}
	if len(act.let) != 1 || act.let[0] != 2 {
		t.Fatalf("Resume let go %v, want the held copy, 2", act.let)
	}
}

// TestTheTransfersViewCountsWhatItHas: the heading counts the copies, the
// footer adds up the rate of the ones that are moving, and an empty queue
// says so instead of drawing nothing.
func TestTheTransfersViewCountsWhatItHas(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	st := &State{Act: &idle{}, Transfers: []*Transfer{
		{ID: 1, Name: "a.bin", Done: 1 << 20, Total: 1 << 21, Speed: 2 << 20},
		{ID: 2, Name: "b.bin", Done: 10, Total: 100, Paused: true},
		{ID: 3, Name: "c.bin", Done: 10, Total: 10, Ended: true},
	}}
	if got := st.panelStat(ViewTransfers); !strings.Contains(got, "2.0 MB/s") {
		t.Fatalf("the footer reads %q, want the moving copy in it", got)
	}
	st.Transfers = nil
	tt := myui.NewTester(func(c *myui.Context) { st.transferView(c) }, 420, 200)
	if !tt.HasText(i18n.T("No transfers yet")) {
		t.Fatalf("an empty queue says %v", tt.Texts())
	}
}

// TestAMovingCopySaysItsRateAndTheTimeLeft: the line beside the name is what
// makes a transfer worth watching: how fast, and how much longer.
func TestAMovingCopySaysItsRateAndTheTimeLeft(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)

	moving := &Transfer{Name: "a.bin", Done: 1 << 20, Total: 3 << 20, Speed: 1 << 20}
	if got := transferMeta(moving); !strings.Contains(got, "1.0 MB/s") || !strings.Contains(got, "0:02") {
		t.Fatalf("the meta of a moving copy reads %q", got)
	}
	held := &Transfer{Name: "b.bin", Done: 1 << 20, Total: 3 << 20, Paused: true}
	if got := transferMeta(held); !strings.Contains(got, i18n.T("Paused")) {
		t.Fatalf("the meta of a held copy reads %q", got)
	}
	if got := transferMeta(&Transfer{Name: "c.bin", Done: 4, Ended: true}); !strings.Contains(got, i18n.T("done")) {
		t.Fatalf("the meta of a copy that ended reads %q", got)
	}
}
