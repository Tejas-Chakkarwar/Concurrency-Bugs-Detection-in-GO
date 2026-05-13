// Package timeout implements timeout-based deadlock detection.
package timeout

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

// Result from timeout-based detection.
type Result struct {
	Detected   bool
	DurationMS int64
}

// Run executes the binary and flags it as deadlocked if it exceeds the timeout.
func Run(ctx context.Context, binary string, env []string, timeoutDur time.Duration) (*Result, error) {
	runCtx, cancel := context.WithTimeout(ctx, timeoutDur)
	defer cancel()

	cmd := exec.CommandContext(runCtx, binary)
	cmd.Env = env
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	start := time.Now()
	_ = cmd.Run()
	elapsed := time.Since(start)

	output := buf.String()
	// Detected if: hard timeout fired OR the Go runtime's own deadlock detector
	// printed its fatal message (program exits immediately, before our timeout).
	deadlocked := runCtx.Err() != nil ||
		strings.Contains(output, "all goroutines are asleep") ||
		strings.Contains(output, "deadlock!")
	return &Result{
		Detected:   deadlocked,
		DurationMS: elapsed.Milliseconds(),
	}, nil
}
