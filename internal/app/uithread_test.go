package app

// A test has no window, so Do would run a callback on whichever goroutine
// posted it: the dial of a link comes back on its own goroutine and writes the
// link, while the test reads the same fields between frames. A window hands the
// callback to its thread and the two never meet; uiThread is the test's thread,
// a queue the test drains, so the same holds for a test.

// uiThread gives a the queue Do posts to, and answers with the drain: call it
// where a window would build its next frame, before reading what a goroutine
// off the UI thread has done.
func uiThread(a *App) func() {
	q := make(chan func(), 64)
	a.uiQueue = q
	return func() {
		for {
			select {
			case fn := <-q:
				fn()
			default:
				return
			}
		}
	}
}
