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

	shared := make(map[int]int)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				key := i % 16
				mu.Lock()
				shared[key] = id*iterations + i
				_ = shared[key]
				mu.Unlock()
			}
		}(g)
	}

	wg.Wait()
	fmt.Println("COMPLETED_CLEAN")
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
