//go:build buggy

package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
)

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	shared := make(map[int]int)
	var triggered int32
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer func() {
				if r := recover(); r != nil {
					// The Go runtime fatals on concurrent map access; recover
					// catches the panic that sometimes surfaces before the fatal.
					if atomic.CompareAndSwapInt32(&triggered, 0, 1) {
						fmt.Printf("BUG_TRIGGERED: concurrent map access detected (%v)\n", r)
					}
				}
				wg.Done()
			}()
			for i := 0; i < iterations; i++ {
				key := i % 16
				shared[key] = id*iterations + i // write
				runtime.Gosched()
				_ = shared[key] // read
			}
		}(g)
	}

	wg.Wait()

	if atomic.LoadInt32(&triggered) == 0 {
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
