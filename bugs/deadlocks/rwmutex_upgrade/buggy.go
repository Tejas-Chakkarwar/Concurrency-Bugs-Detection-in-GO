//go:build buggy

package main

import (
	"sync"
)

func main() {
	var mu sync.RWMutex

	mu.RLock()
	// Attempting to "upgrade" to write lock without releasing RLock first.
	// Lock() waits for all RLocks to be released, but this goroutine holds
	// an RLock — self-deadlock.
	mu.Lock()   // blocks forever: waits for the RLock held by this goroutine
	mu.Unlock()
	mu.RUnlock()
}
