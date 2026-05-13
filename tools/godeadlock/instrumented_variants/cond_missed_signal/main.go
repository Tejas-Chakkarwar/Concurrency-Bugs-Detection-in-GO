// Instrumented variant of deadlocks/cond_missed_signal.
// go-deadlock can instrument the mutex underlying the Cond; the Wait() call
// will appear as a goroutine blocked while holding the mu lock, which go-deadlock
// will flag after its DeadlockTimeout.
package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/sasha-s/go-deadlock"
)

func main() {
	deadlock.Opts.DeadlockTimeout = 3 * time.Second

	var dmu deadlock.Mutex
	// sync.Cond requires a sync.Locker; use a thin adapter
	cond := sync.NewCond(&dmu)

	// Signaler fires before the waiter calls Wait — signal is missed
	go func() {
		time.Sleep(time.Millisecond)
		cond.Signal()
	}()

	time.Sleep(10 * time.Millisecond)
	dmu.Lock()
	cond.Wait() // blocked forever; go-deadlock will detect dmu is held here
	dmu.Unlock()

	fmt.Println("COMPLETED_CLEAN")
}
