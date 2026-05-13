//go:build fixed

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu1, mu2 sync.Mutex
	var wg sync.WaitGroup

	wg.Add(2)

	// Goroutine A: locks mu1 then mu2
	go func() {
		defer wg.Done()
		mu1.Lock()
		time.Sleep(time.Millisecond)
		mu2.Lock()
		mu2.Unlock()
		mu1.Unlock()
	}()

	// Goroutine B: also locks mu1 then mu2 (consistent order — no deadlock)
	go func() {
		defer wg.Done()
		mu1.Lock()
		time.Sleep(time.Millisecond)
		mu2.Lock()
		mu2.Unlock()
		mu1.Unlock()
	}()

	wg.Wait()
	fmt.Println("COMPLETED_CLEAN")
}
