//go:build fixed_channel

package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

type mapOp struct {
	key   int
	value int
}

func main() {
	goroutines := envInt("GOROUTINES", 8)
	iterations := envInt("ITERATIONS", 1000)

	opCh := make(chan mapOp, goroutines*2)

	// Map proxy goroutine — sole owner of the map.
	go func() {
		m := make(map[int]int)
		for op := range opCh {
			m[op.key] = op.value
		}
	}()

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				opCh <- mapOp{key: i % 16, value: id*iterations + i}
			}
		}(g)
	}

	wg.Wait()
	close(opCh)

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
