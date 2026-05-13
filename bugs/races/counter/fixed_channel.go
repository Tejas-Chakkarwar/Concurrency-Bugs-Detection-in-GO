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

	// incCh carries increment requests; doneCh carries the final count back.
	incCh := make(chan struct{}, goroutines*2)
	doneCh := make(chan int)

	// Counter owner goroutine — the only goroutine that touches counter.
	go func() {
		count := 0
		for range incCh {
			count++
		}
		doneCh <- count
	}()

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				incCh <- struct{}{}
			}
		}()
	}

	wg.Wait()
	close(incCh)

	counter := <-doneCh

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
