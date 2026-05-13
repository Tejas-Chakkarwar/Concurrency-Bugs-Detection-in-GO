//go:build buggy

package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
)

type Point struct {
	X int64
	Y int64
}

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	// Ensure even split
	half := goroutines / 2
	if half == 0 {
		half = 1
	}

	var s Point
	var wg sync.WaitGroup

	// First half increments X
	for g := 0; g < half; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				tmp := s.X
				runtime.Gosched()
				s.X = tmp + 1
			}
		}()
	}

	// Second half increments Y
	for g := 0; g < half; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				tmp := s.Y
				runtime.Gosched()
				s.Y = tmp + 1
			}
		}()
	}

	wg.Wait()

	expectedX := int64(half * iterations)
	expectedY := int64(half * iterations)

	if s.X != expectedX || s.Y != expectedY {
		fmt.Printf("BUG_TRIGGERED: struct field race X=%d expected=%d Y=%d expected=%d\n",
			s.X, expectedX, s.Y, expectedY)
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
