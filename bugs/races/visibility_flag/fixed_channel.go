//go:build fixed_channel

package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	// doneCh close() is the idiomatic Go happens-before mechanism.
	// A channel close is guaranteed to be visible to all receivers.
	doneCh := make(chan struct{})

	var wg sync.WaitGroup
	timeout := time.Duration(goroutines*iterations)*time.Microsecond*10 + 2*time.Second

	stallCh := make(chan struct{}, goroutines)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-doneCh:
				// done signal received cleanly
			case <-time.After(timeout):
				stallCh <- struct{}{}
			}
		}()
	}

	// Writer: simulate work, then close the channel to signal all waiters.
	for i := 0; i < iterations; i++ {
		// intentional busy work
		_ = i
	}
	close(doneCh)

	waitCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(waitCh)
	}()

	select {
	case <-waitCh:
		if len(stallCh) > 0 {
			fmt.Printf("BUG_TRIGGERED: unexpected stall (%d goroutine(s) timed out)\n", len(stallCh))
		} else {
			fmt.Println("COMPLETED_CLEAN")
		}
	case <-time.After(timeout + time.Second):
		fmt.Println("BUG_TRIGGERED: unexpected stall (goroutines did not terminate within timeout)")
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
