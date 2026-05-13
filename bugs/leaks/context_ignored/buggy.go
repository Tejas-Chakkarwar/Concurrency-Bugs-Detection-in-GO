//go:build buggy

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
			// BUG: work loop never checks ctx.Done()
			for j := 0; j < iterations; j++ {
				time.Sleep(time.Millisecond)
			}
		}()
	}

	// Cancel context after 50ms — goroutines won't notice
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Check goroutine count after cancellation
	time.Sleep(150 * time.Millisecond)

	count := runtime.NumGoroutine()
	still := count - baseline
	if still > 1 {
		fmt.Printf("BUG_TRIGGERED: goroutines_still_running=%d\n", still)
	} else {
		fmt.Println("COMPLETED_CLEAN")
	}

	// keep ctx referenced so the compiler does not optimise the cancel away
	_ = ctx
}
