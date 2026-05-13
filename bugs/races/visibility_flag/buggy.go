//go:build buggy

package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// done is a plain bool with no synchronization.
// The writer sets it to true; readers spin-wait on it.
// Without happens-before guarantees, the readers may stall indefinitely.
var done bool

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	var wg sync.WaitGroup
	// timeout to detect visibility stalls
	timeout := time.Duration(goroutines*iterations)*time.Microsecond*10 + 2*time.Second

	// Launch reader goroutines that spin-wait until done == true
	stallCh := make(chan struct{}, goroutines)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			deadline := time.Now().Add(timeout)
			for !done {
				if time.Now().After(deadline) {
					stallCh <- struct{}{}
					return
				}
				runtime.Gosched()
			}
		}()
	}

	// Writer: simulate work with iterations, then set done.
	for i := 0; i < iterations; i++ {
		runtime.Gosched()
	}
	done = true

	// Wait with timeout
	waitCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(waitCh)
	}()

	select {
	case <-waitCh:
		if len(stallCh) > 0 {
			fmt.Printf("BUG_TRIGGERED: visibility stall detected (%d goroutine(s) timed out)\n", len(stallCh))
		} else {
			fmt.Println("COMPLETED_CLEAN")
		}
	case <-time.After(timeout + time.Second):
		fmt.Printf("BUG_TRIGGERED: visibility stall detected (goroutines did not terminate within timeout)\n")
	}
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
