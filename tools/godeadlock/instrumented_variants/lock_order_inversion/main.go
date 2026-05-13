// Instrumented variant of deadlocks/lock_order_inversion using go-deadlock.
// sync.Mutex is replaced with deadlock.Mutex so the library detects the AB/BA
// lock-order inversion at runtime and prints a diagnostic before the program
// would otherwise hang forever.
package main

import (
	"fmt"
	"time"

	"github.com/sasha-s/go-deadlock"
)

func main() {
	// go-deadlock prints to stderr and calls os.Exit when it detects a deadlock.
	deadlock.Opts.DeadlockTimeout = 3 * time.Second

	var mu1, mu2 deadlock.Mutex
	done := make(chan struct{})

	// Goroutine A: locks mu1 then mu2
	go func() {
		mu1.Lock()
		time.Sleep(time.Millisecond)
		mu2.Lock()
		mu2.Unlock()
		mu1.Unlock()
		close(done)
	}()

	// Goroutine B (main): locks mu2 then mu1 — opposite order
	mu2.Lock()
	time.Sleep(time.Millisecond)
	mu1.Lock() // go-deadlock will detect the cycle here
	mu1.Unlock()
	mu2.Unlock()

	<-done
	fmt.Println("COMPLETED_CLEAN")
}
