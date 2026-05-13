//go:build fixed

package main

import "fmt"

func main() {
	ch := make(chan int, 1) // buffered: send does not block when capacity is available

	ch <- 42
	val := <-ch
	_ = val

	fmt.Println("COMPLETED_CLEAN")
}
