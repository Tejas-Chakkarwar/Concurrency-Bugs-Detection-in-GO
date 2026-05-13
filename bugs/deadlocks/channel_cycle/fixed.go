//go:build fixed

package main

import "fmt"

func main() {
	chA := make(chan struct{}, 1)
	chB := make(chan struct{}, 1)

	// Send first (buffered channels don't block), then receive.
	chA <- struct{}{}
	chB <- struct{}{}

	<-chA
	<-chB

	fmt.Println("COMPLETED_CLEAN")
}
