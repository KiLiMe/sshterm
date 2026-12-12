package ui

import (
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

func TestTransferSummaryOpensTheQueueInFocusMode(t *testing.T) {
	was := i18n.Lang()
	i18n.Set("en")
	defer i18n.Set(was)
	st := &State{Act: &idle{}, FocusMode: true, Transfers: []*Transfer{
		{ID: 7, Name: "big.iso", Done: 40, Total: 100},
		{ID: 8, Name: "small.txt", Done: 10, Total: 10, Ended: true},
	}}
	tt := myui.NewTester(func(c *myui.Context) { st.focusStrip(c) }, 420, 120)
	r, ok := tt.Find("Transfers · 1 active · 40%")
	if !ok {
		t.Fatalf("no transfer summary: %v", tt.Texts())
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if st.FocusMode || !st.Shown(ViewTransfers) {
		t.Fatal("the summary did not reveal the transfer panel")
	}
	st.Transfers[0].Total = 0
	st.Transfers[0].Paused = true
	if got := transferSummary(st.Transfers); got != "Transfers · 1 paused · 40 B" {
		t.Fatalf("unknown total summary = %q", got)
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
