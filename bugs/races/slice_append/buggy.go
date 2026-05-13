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

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	var shared []int
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				// Read len/cap, yield to let another goroutine also read the
				// same len/cap, then both write — one write gets lost.
				_ = len(shared) // read len before yield
				runtime.Gosched()
				time.Sleep(time.Microsecond) // widen the race window
				shared = append(shared, id*iterations+i)
			}
		}(g)
	}

	wg.Wait()

	expected := goroutines * iterations
	if len(shared) != expected {
		fmt.Printf("BUG_TRIGGERED: len=%d expected=%d\n", len(shared), expected)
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
