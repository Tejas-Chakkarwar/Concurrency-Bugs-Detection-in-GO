// Instrumented variant of deadlocks/channel_cycle.
// go-deadlock does not instrument channels, so we rely on the Go runtime's own
// "all goroutines are asleep - deadlock!" detection plus a hard timeout wrapper.
// This file exists so the tools runner has a uniform binary to invoke.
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
		chA := make(chan struct{})
		chB := make(chan struct{})

		// Goroutine A: blocked waiting on chB which nobody ever sends on
		go func() {
			<-chB
			chA <- struct{}{}
		}()

		// Goroutine B: blocked waiting on chA which nobody ever sends on
		<-chA
		chB <- struct{}{}

		close(done)
	}()

	select {
	case <-done:
		fmt.Println("COMPLETED_CLEAN")
	case <-time.After(timeout):
		fmt.Fprintln(os.Stderr, "POTENTIAL DEADLOCK: channel cycle timed out after", timeout)
		fmt.Println("BUG_TRIGGERED: channel_cycle deadlock (timeout)")
		os.Exit(1)
	}
}
