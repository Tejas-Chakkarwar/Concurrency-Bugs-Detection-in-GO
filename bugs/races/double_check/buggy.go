//go:build buggy

package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
)

type Singleton struct {
	id int
}

var instance *Singleton
var initialized bool
var instanceCounter int

// getInstance uses the classic double-checked locking anti-pattern without atomics.
// The check of `initialized` and the subsequent write are not atomic, allowing
// multiple goroutines to race through and create multiple instances.
func getInstance() *Singleton {
	if !initialized {
		// Yield to widen the window between the check and the assignment,
		// making it more likely another goroutine also passes the check.
		runtime.Gosched()
		instanceCounter++
		instance = &Singleton{id: instanceCounter}
		initialized = true
	}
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

	// Collect unique pointer values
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
