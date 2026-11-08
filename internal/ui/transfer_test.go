package ui

// transfer_test.go tests the bar above the file list: which copies it names,
// which one it offers to stop, and what it says once there are many.

import (
	"fmt"
	"testing"

	myui "github.com/egoist/mygo/ui"

	"sshterm/internal/i18n"
)

// cancelling is an idle Actions that remembers which transfer a click asked
// to stop.
type cancelling struct {
	idle
	stopped []int
}

func (c *cancelling) CancelTransfer(id int) { c.stopped = append(c.stopped, id) }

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
