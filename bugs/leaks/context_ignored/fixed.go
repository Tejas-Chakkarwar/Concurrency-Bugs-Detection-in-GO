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
	iterations := getEnvInt("ITERATIONS", 1000)

	ctx, cancel := context.WithCancel(context.Background())

	baseline := runtime.NumGoroutine()

	for i := 0; i < goroutines; i++ {
		go func() {
			// FIX: check ctx.Done() on every iteration so the goroutine
			// exits promptly when the context is cancelled.
			for j := 0; j < iterations; j++ {
				select {
				case <-ctx.Done():
					return
				default:
				}
				time.Sleep(time.Millisecond)
			}
		}()
	}

	// Cancel context after 50ms
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Allow goroutines time to notice cancellation and exit
	time.Sleep(150 * time.Millisecond)

	count := runtime.NumGoroutine()
	still := count - baseline
	if still > 1 {
		fmt.Printf("BUG_TRIGGERED: goroutines_still_running=%d\n", still)
	} else {
		fmt.Println("COMPLETED_CLEAN")
	}
}
