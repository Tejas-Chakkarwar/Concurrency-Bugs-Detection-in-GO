//go:build buggy

package main

func main() {
	ch := make(chan int) // unbuffered: send blocks until a receiver is ready

	// No goroutine is started to receive from ch.
	// This send blocks forever — deadlock.
	ch <- 42
}
