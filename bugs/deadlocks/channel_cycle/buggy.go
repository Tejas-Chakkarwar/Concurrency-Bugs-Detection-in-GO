//go:build buggy

package main

func main() {
	chA := make(chan struct{})
	chB := make(chan struct{})

	// Goroutine A: waits to receive from chB before it ever sends on chA
	go func() {
		<-chB      // blocks: B never sends on chB
		chA <- struct{}{}
	}()

	// Main (Goroutine B): waits to receive from chA before it ever sends on chB
	<-chA      // blocks: A never sends on chA (it is blocked on chB)
	chB <- struct{}{}
}
