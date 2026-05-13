//go:build buggy

package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

func main() {
	goroutines := getEnvInt("GOROUTINES", 8)

	ch := make(chan struct{}) // never sent to

	for i := 0; i < goroutines; i++ {
		go func() {
			<-ch // blocks forever — goroutine leak
		}()
	}

	// Give goroutines time to start and block
	time.Sleep(200 * time.Millisecond)

	count := runtime.NumGoroutine()
	// count includes the main goroutine; everything else is leaked
	leaked := count - 1
	if leaked > 0 {
		fmt.Printf("BUG_TRIGGERED: leaked_goroutines=%d\n", leaked)
	} else {
		fmt.Println("COMPLETED_CLEAN")
	}
}
