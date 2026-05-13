//go:build fixed

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false

	// Signaler: sets ready = true then signals.
	go func() {
		time.Sleep(time.Millisecond)
		mu.Lock()
		ready = true
		cond.Signal()
		mu.Unlock()
	}()

	// Waiter: checks the predicate in a loop so a missed signal is harmless.
	mu.Lock()
	for !ready {
		cond.Wait()
	}
	mu.Unlock()

	fmt.Println("COMPLETED_CLEAN")
}
