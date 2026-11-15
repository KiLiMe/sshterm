package app

// transfer_test.go tests the queue's bookkeeping without a server: which
// transfers it keeps, and how a cancel ends a copy.

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"sshterm/internal/ui"
)

func TestAddTransferForgetsTheOldestThatEnded(t *testing.T) {
	var list []*ui.Transfer
	for i := 0; i < maxTransfers; i++ {
		list = addTransfer(list, &ui.Transfer{ID: i + 1, Ended: true})
	}
	newest := &ui.Transfer{ID: 100}
	list = addTransfer(list, newest)
	if len(list) != maxTransfers {
		t.Fatalf("the queue holds %d transfers, want %d", len(list), maxTransfers)
	}
	if list[0].ID != 2 {
		t.Fatalf("the queue starts at %d, want the second one: the first that ended is gone", list[0].ID)
	}
	if list[len(list)-1] != newest {
		t.Fatalf("the newest transfer is not the last of the queue")
	}
}

func TestAddTransferKeepsTheCopiesInFlight(t *testing.T) {
	var list []*ui.Transfer
	for i := 0; i < maxTransfers; i++ {
		list = addTransfer(list, &ui.Transfer{ID: i + 1})
	}
	list = addTransfer(list, &ui.Transfer{ID: 100})
	if len(list) != maxTransfers+1 {
		t.Fatalf("the queue dropped a copy in flight: %d transfers, want %d", len(list), maxTransfers+1)
	}
}

func TestStreamEndsTheCopyAtTheNextRead(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	big := strings.NewReader(strings.Repeat("x", 1<<16))
	r := &stream{ctx: ctx, gate: newGate(), r: big}
	if n, err := r.Read(make([]byte, 16)); n != 16 || err != nil {
		t.Fatalf("the first read gave %d and %v", n, err)
	}
	stop()
	if _, err := r.Read(make([]byte, 16)); !errors.Is(err, context.Canceled) {
		t.Fatalf("a read after the cancel gave %v, want context.Canceled", err)
	}
	// And io.Copy, which is what a transfer runs, stops with that error.
	ctx2, stop2 := context.WithCancel(context.Background())
	stop2()
	if _, err := io.Copy(io.Discard, &stream{ctx: ctx2, gate: newGate(), r: big}); !errors.Is(err, context.Canceled) {
		t.Fatalf("the copy after the cancel gave %v, want context.Canceled", err)
	}
}

// TestAPausedStreamWaitsAtTheDoor: a held copy blocks in front of the gate
// instead of reading, and a resume lets it through where it stopped.
func TestAPausedStreamWaitsAtTheDoor(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	g := newGate()
	g.set(true)
	r := &stream{ctx: ctx, gate: g, r: strings.NewReader("abcdef")}
	done := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.Discard, r)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("a held copy read through its door: %v", err)
	case <-time.After(30 * time.Millisecond):
	}
	g.set(false)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the copy after the resume gave %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a resumed copy never finished")
	}
}

// TestAHeldCopyStillGivesUpOnACancel: a pause must not trap a copy: the
// cancel is what the window offers beside it.
func TestAHeldCopyStillGivesUpOnACancel(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	g := newGate()
	g.set(true)
	done := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.Discard, &stream{ctx: ctx, gate: g, r: strings.NewReader("abcdef")})
		done <- err
	}()
	stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("a held copy ended with %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a held copy ignored its cancel")
	}
}
