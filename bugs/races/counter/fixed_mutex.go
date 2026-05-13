//go:build fixed_mutex

package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	var counter int
	var mu sync.Mutex
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				mu.Lock()
				counter++
				mu.Unlock()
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
