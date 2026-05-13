//go:build buggy

package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
)

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	var counter int
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				// Deliberately split read and write to widen the race window.
				tmp := counter
				runtime.Gosched()
				counter = tmp + 1
			}
		}()
	}

	wg.Wait()

	expected := goroutines * iterations
	if counter != expected {
		fmt.Printf("BUG_TRIGGERED: counter=%d expected=%d\n", counter, expected)
	} else {
		fmt.Println("COMPLETED_CLEAN")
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
