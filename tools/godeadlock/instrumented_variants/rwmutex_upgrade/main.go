// Instrumented variant of deadlocks/rwmutex_upgrade using go-deadlock.
// deadlock.RWMutex replaces sync.RWMutex so the library can detect that a
// goroutine holding an RLock is trying to acquire a write Lock on the same
// mutex (self-deadlock / upgrade without release).
package main

import (
	"fmt"
	"time"

	"github.com/sasha-s/go-deadlock"
)

func main() {
	deadlock.Opts.DeadlockTimeout = 3 * time.Second

	var mu deadlock.RWMutex

	mu.RLock()
	// Attempting to upgrade to write lock without releasing RLock first.
	// go-deadlock will detect that this goroutine is waiting for a lock it
	// indirectly holds and report POTENTIAL DEADLOCK.
	mu.Lock()
	mu.Unlock()
	mu.RUnlock()

	fmt.Println("COMPLETED_CLEAN")
}
