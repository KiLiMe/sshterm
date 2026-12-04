// modal.go is the chrome the cards share: the frame that closes one when the
// pointer or Escape goes outside it, and the row of buttons at its foot.
package ui

import (
	myui "github.com/egoist/mygo/ui"
)

// modalCard draws the card the state's flag says is open, and says whether it
// is still open. myui.Modal closes a card it is told to by writing to its own
// copy of the flag, so the copy is handed back here: the state hears of the
// closing the frame after, and stops drawing the card.
func modalCard(c *myui.Context, open bool, body func()) bool {
	shown := open
	myui.Modal(c, &shown, body)
	return shown
}

// cardFooter is the row a card ends in: the one that backs out, then the one
// that does the thing. An empty cancel is a card with nothing to back out of.
// It keeps its height in a window too short for the card, so the buttons stay
// in the card instead of being squeezed out of it. The connection dialog's own
// bottom bar is the other dialogFooter, further up the window.
func cardFooter(c *myui.Context, cancelLabel string, cancel func(), okLabel string, ok func()) {
	cardFooterBusy(c, cancelLabel, cancel, okLabel, ok, false)
}

// cardFooterBusy is cardFooter with the button that does the thing held down
// while the dial it started is still out: the question is answered already,
// and a second answer would dial a second time for the same password.
func cardFooterBusy(c *myui.Context, cancelLabel string, cancel func(), okLabel string, ok func(), busy bool) {
	myui.Row(c).Gap(8).Justify(myui.End).Shrink(0).Children(func() {
		if cancelLabel != "" {
			myui.Button(c, T(cancelLabel)).OnClick(cancel)
		}
		myui.PrimaryButton(c, T(okLabel)).OnClick(ok).Disabled(busy)
	})
}

// askNote is the line under a question that is not the form itself: why the
// answer before it did not do, or that the dial it started is still running.
// A dial that is out says that instead of the failure it is replacing, so the
// card never shows a reason that has already been tried.
func askNote(c *myui.Context, k *Ask) {
	t := c.Theme()
	switch {
	case k.Busy:
		myui.Text(c, T("Connecting…")).FontSize(12).TextColor(t.TextMuted)
	case k.Err != "":
		myui.Text(c, k.Err).FontSize(12).TextColor(t.Danger)
	}
}
