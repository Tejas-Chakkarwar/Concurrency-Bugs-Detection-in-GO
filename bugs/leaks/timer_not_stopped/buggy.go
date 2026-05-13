//go:build buggy

package main

import (
	"fmt"
	"os"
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
	iterations := getEnvInt("ITERATIONS", 1000)

	// BUG: time.After inside a hot loop creates a new timer on every iteration.
	// Each timer's channel cannot be GC'd until the timer fires (1 second later),
	// so timers accumulate proportionally to loop speed vs. timer duration.
	for i := 0; i < iterations; i++ {
		select {
		case <-time.After(time.Second):
			// timeout path — never reached because default fires first
		default:
			// actual work
		}
	}

	// The leak is structural: every iteration above created an unreachable timer.
	fmt.Printf("BUG_TRIGGERED: timer_leak iterations=%d timers_created=%d\n",
		iterations, iterations)
}
