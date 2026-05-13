//go:build fixed

package main

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"
)

// FIX: instead of always yielding when the other worker is present, each
// worker uses randomised exponential backoff so that, on average, one of
// them will back off for longer than the other and allow progress.

var workDone int32

func worker(id int, done <-chan struct{}) {
	backoff := time.Millisecond // initial backoff duration

	for {
		select {
		case <-done:
			return
		default:
		}

		// FIX: randomised backoff — each worker waits a different, randomly
		// chosen duration before retrying, breaking the symmetry that causes
		// the livelock in the buggy version.
		//
		// In the buggy version both workers always yield by the same fixed
		// amount, so they always re-enter together.  Here the durations
		// diverge, so eventually one worker will re-enter while the other is
		// still waiting — and that worker gets to do the work.

		// Simulate "resource is still contested" with a random chance.
		if rand.Intn(2) == 0 {
			// Back off with jitter
			jitter := time.Duration(rand.Int63n(int64(backoff)))
			time.Sleep(jitter)
			// Cap the backoff to avoid very long waits
			if backoff < 16*time.Millisecond {
				backoff *= 2
			}
			continue
		}

		// Do work
		atomic.AddInt32(&workDone, 1)
		break
	}
}

func main() {
	done := make(chan struct{})

	go worker(0, done)
	go worker(1, done)

	time.Sleep(200 * time.Millisecond)
	close(done)
	time.Sleep(20 * time.Millisecond)

	completed := atomic.LoadInt32(&workDone)
	if completed == 0 {
		fmt.Printf("BUG_TRIGGERED: livelock detected work_done=%d\n", completed)
	} else {
		fmt.Printf("COMPLETED_CLEAN work_done=%d\n", completed)
	}
}
