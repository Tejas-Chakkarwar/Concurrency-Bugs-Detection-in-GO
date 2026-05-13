//go:build fixed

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

	// FIX: create the timer once outside the loop and reset it on each
	// iteration. Stop the timer when we are done to release resources.
	timer := time.NewTimer(time.Second)
	if !timer.Stop() {
		<-timer.C
	}

	for i := 0; i < iterations; i++ {
		timer.Reset(time.Second)

		select {
		case <-timer.C:
			// timeout path
		default:
			// actual work — stop the timer so its channel is drained
			if !timer.Stop() {
				<-timer.C
			}
		}
	}

	timer.Stop()
	fmt.Println("COMPLETED_CLEAN")
}
