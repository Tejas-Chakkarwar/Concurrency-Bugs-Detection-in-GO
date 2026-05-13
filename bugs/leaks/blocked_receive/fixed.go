//go:build fixed

package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

func main() {
	goroutines := getEnvInt("GOROUTINES", 8)

	ch := make(chan struct{}) // still never sent to

	// FIX: use a context so goroutines can be cancelled before main returns.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < goroutines; i++ {
		go func() {
			select {
			case <-ch:
				// would receive a value if ch were ever sent to
			case <-ctx.Done():
				// context cancelled — exit cleanly
				return
			}
		}()
	}

	time.Sleep(200 * time.Millisecond)

	// Cancel before we check — goroutines will have exited
	cancel()
	// Give them a moment to clean up
	time.Sleep(10 * time.Millisecond)

	count := runtime.NumGoroutine()
	leaked := count - 1 // subtract main
	if leaked > 0 {
		fmt.Printf("BUG_TRIGGERED: leaked_goroutines=%d\n", leaked)
	} else {
		fmt.Println("COMPLETED_CLEAN")
	}
}
