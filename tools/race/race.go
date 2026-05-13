// Package race wraps `go test -race` for use in the harness.
package race

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Result from running the race detector on a package.
type Result struct {
	Detected   bool
	Evidence   string
	DurationMS int64
}

// Run executes `go run -race -tags=buggy pkgPath` and returns whether a race
// was detected. We use `go run` rather than `go test` because bug_test.go
// excludes itself when -tags=buggy is active (it tests the fixed variants),
// leaving no test files for `go test` to compile.
func Run(ctx context.Context, pkgPath string) (*Result, error) {
	start := time.Now()
	cmd := exec.CommandContext(ctx, "go", "run", "-race", "-tags=buggy", pkgPath)
	cmd.Env = append(os.Environ(),
		"GOMAXPROCS=4",
		"GOROUTINES=8",
		"ITERATIONS=1000",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	_ = cmd.Run()
	dur := time.Since(start)
	combined := stderr.String() + stdout.String()
	detected := strings.Contains(combined, "WARNING: DATA RACE") ||
		strings.Contains(combined, "DATA RACE") ||
		strings.Contains(combined, "all goroutines are asleep") ||
		strings.Contains(combined, "deadlock!")
	return &Result{
		Detected:   detected,
		Evidence:   combined,
		DurationMS: dur.Milliseconds(),
	}, nil
}
