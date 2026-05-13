//go:build fixed

package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.RWMutex

	mu.RLock()
	// Read the shared state here...
	mu.RUnlock() // release RLock before acquiring write Lock

	mu.Lock() // now safe: no RLock held
	// Write shared state here...
	mu.Unlock()

	fmt.Println("COMPLETED_CLEAN")
}
