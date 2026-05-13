// Instrumented variant of deadlocks/channel_unbuffered_mismatch.
// go-deadlock does not cover channels; we use a timeout wrapper for detection.
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	timeout := 3 * time.Second
	done := make(chan struct{})

	go func() {
		ch := make(chan int) // unbuffered
		// Send with no receiver — blocks forever
		ch <- 42
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("COMPLETED_CLEAN")
	case <-time.After(timeout):
		fmt.Fprintln(os.Stderr, "POTENTIAL DEADLOCK: unbuffered channel send timed out after", timeout)
		fmt.Println("BUG_TRIGGERED: channel_unbuffered_mismatch deadlock (timeout)")
		os.Exit(1)
	}
}
