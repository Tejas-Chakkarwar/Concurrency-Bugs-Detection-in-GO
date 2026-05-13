//go:build fixed_atomic

package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
)

type AtomicPoint struct {
	X atomic.Int64
	Y atomic.Int64
}

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	half := goroutines / 2
	if half == 0 {
		half = 1
	}

	var s AtomicPoint
	var wg sync.WaitGroup

	// First half increments X
	for g := 0; g < half; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				s.X.Add(1)
			}
		}()
	}

	// Second half increments Y
	for g := 0; g < half; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				s.Y.Add(1)
			}
		}()
	}

	wg.Wait()

	expectedX := int64(half * iterations)
	expectedY := int64(half * iterations)
	gotX := s.X.Load()
	gotY := s.Y.Load()

	if gotX != expectedX || gotY != expectedY {
		fmt.Printf("BUG_TRIGGERED: unexpected values X=%d expected=%d Y=%d expected=%d\n",
			gotX, expectedX, gotY, expectedY)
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
