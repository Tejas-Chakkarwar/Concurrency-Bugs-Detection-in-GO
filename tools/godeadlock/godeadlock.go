// Package godeadlock runs the go-deadlock instrumented variant for a given
// deadlock bug and reports whether a deadlock was detected.
package godeadlock

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

// Result from running an instrumented variant.
type Result struct {
	Detected          bool
	DetectionEvidence string
	DurationMS        int64
}

// Run builds and executes the instrumented variant at pkgPath (e.g.
// "tools/godeadlock/instrumented_variants/lock_order_inversion") and
// reports whether go-deadlock printed a POTENTIAL DEADLOCK message.
func Run(ctx context.Context, pkgPath string) (*Result, error) {
	start := time.Now()
	cmd := exec.CommandContext(ctx, "go", "run", pkgPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	_ = cmd.Run()
	dur := time.Since(start)

	stderrStr := stderr.String()
	detected := strings.Contains(stderrStr, "POTENTIAL DEADLOCK") ||
		strings.Contains(stderrStr, "deadlock detected")

	return &Result{
		Detected:          detected,
		DetectionEvidence: stderrStr,
		DurationMS:        dur.Milliseconds(),
	}, nil
}
