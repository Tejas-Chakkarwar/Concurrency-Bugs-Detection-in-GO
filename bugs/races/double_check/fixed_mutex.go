//go:build fixed_mutex

package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

type Singleton struct {
	id int
}

var (
	instance *Singleton
	once     sync.Once
)

// getInstance uses sync.Once to guarantee exactly one initialization,
// providing proper happens-before guarantees.
func getInstance() *Singleton {
	once.Do(func() {
		instance = &Singleton{id: 1}
	})
	return instance
}

func main() {
	goroutines := envInt("GOROUTINES", 8)

	results := make([]*Singleton, goroutines)
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		idx := g
		go func() {
			defer wg.Done()
			results[idx] = getInstance()
		}()
	}

	wg.Wait()

	seen := make(map[*Singleton]bool)
	for _, r := range results {
		if r != nil {
			seen[r] = true
		}
	}

	if len(seen) > 1 {
		fmt.Printf("BUG_TRIGGERED: double init detected (%d unique instances)\n", len(seen))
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
