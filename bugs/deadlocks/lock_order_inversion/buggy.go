//go:build buggy

package main

import (
	"sync"
	"time"
)

func main() {
	var mu1, mu2 sync.Mutex
	done := make(chan struct{})

	// Goroutine A: locks mu1 then mu2
	go func() {
		mu1.Lock()
		time.Sleep(time.Millisecond) // ensure B acquires mu2 first
		mu2.Lock()
		mu2.Unlock()
		mu1.Unlock()
		close(done)
	}()

	// Goroutine B: locks mu2 then mu1 (opposite order — AB/BA deadlock)
	mu2.Lock()
	time.Sleep(time.Millisecond) // ensure A acquires mu1 first
	mu1.Lock()                   // waits for A to release mu1, but A waits for mu2
	mu1.Unlock()
	mu2.Unlock()

	<-done
}
