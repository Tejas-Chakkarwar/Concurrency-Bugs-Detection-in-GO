//go:build buggy

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)

	// Signaler: fires Signal() before the waiter calls Wait().
	go func() {
		time.Sleep(time.Millisecond) // let main goroutine reach Sleep below
		cond.Signal()                // signal sent — but waiter hasn't registered yet
	}()

	// Waiter: sleeps longer than the signaler, then calls Wait().
	// The signal has already been consumed (missed), so Wait() blocks forever.
	time.Sleep(10 * time.Millisecond)
	mu.Lock()
	cond.Wait() // blocks forever: the signal was sent before Wait() registered
	mu.Unlock()

	fmt.Println("COMPLETED_CLEAN") // never reached
}
