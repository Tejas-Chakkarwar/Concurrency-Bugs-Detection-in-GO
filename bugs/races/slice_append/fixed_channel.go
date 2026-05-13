//go:build fixed_channel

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

	itemCh := make(chan int, goroutines*2)
	doneCh := make(chan []int)

	// Collector goroutine — sole appender.
	go func() {
		result := make([]int, 0, goroutines*iterations)
		for v := range itemCh {
			result = append(result, v)
		}
		doneCh <- result
	}()

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				itemCh <- id*iterations + i
			}
		}(g)
	}

	wg.Wait()
	close(itemCh)

	shared := <-doneCh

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
