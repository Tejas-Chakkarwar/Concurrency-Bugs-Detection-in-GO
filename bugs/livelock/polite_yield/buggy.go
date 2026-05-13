//go:build buggy

package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

// politeYieldLivelock demonstrates a livelock using the classic "corridor"
// pattern: two actors both back off when they see the other, causing them
// to oscillate forever without making progress.
//
// Implementation uses a deterministic, synchronised version:
//   - Worker 0 is always in the "wants to work" state.
//   - Worker 1 is always in the "wants to work" state.
//   - Each time one checks, the other is still wanting to work, so both yield.
//   - After yielding, both immediately want to work again — infinite loop.
//
// The synchronization is enforced by a shared ticket counter: both workers
// must reach the same ticket before either can check, guaranteeing they
// always observe each other as active.

var (
	ticket  int64 // incremented by each worker on every round
	workDone int32
)

func worker(id int, done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		default:
		}

		// Grab a ticket — both workers grab one each round.
		myTicket := atomic.AddInt64(&ticket, 1)

		// Wait until the partner has also grabbed its ticket for this round
		// (i.e. ticket is at least myTicket+1, meaning both have entered).
		for atomic.LoadInt64(&ticket) < myTicket+1 {
			select {
			case <-done:
				return
			default:
			}
		}

		// BUG: now both workers are simultaneously active.  Each checks the
		// other's ticket parity to decide who "should" go first — but both
		// compute the same answer and both yield, so no work is ever done.
		if myTicket%2 == 0 {
			// "Even ticket: let the odd-ticket worker go first"
			continue // yield — but the other worker does the same!
		}
		// Odd-ticket path: same logic, same yield.
		continue
		// Work would go here — but we never reach it.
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
