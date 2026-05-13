//go:build fixed_atomic

package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// done is an atomic.Bool, guaranteeing visibility across goroutines
// by providing proper happens-before ordering on every load/store.
var done atomic.Bool

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	var wg sync.WaitGroup
	timeout := time.Duration(goroutines*iterations)*time.Microsecond*10 + 2*time.Second

	stallCh := make(chan struct{}, goroutines)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			deadline := time.Now().Add(timeout)
			for !done.Load() {
				if time.Now().After(deadline) {
					stallCh <- struct{}{}
					return
				}
			}
		}()
	}

	// Writer: simulate work, then atomically set done.
	for i := 0; i < iterations; i++ {
		// intentional busy work
		_ = i
	}
	done.Store(true)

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
