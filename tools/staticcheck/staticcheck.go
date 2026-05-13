// Package staticcheck wraps the staticcheck tool for use in the harness.
package staticcheck

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
)

// Result from running staticcheck on a package.
type Result struct {
	Detected bool
	Evidence string
}

// Run executes `staticcheck -tags=buggy ./pkgPath` and returns whether issues were found.
func Run(ctx context.Context, pkgPath string) (*Result, error) {
	cmd := exec.CommandContext(ctx, "staticcheck", "-tags=buggy", pkgPath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	evidence := stdout.String() + stderr.String()
	detected := err != nil && strings.TrimSpace(evidence) != ""
	return &Result{
		Detected: detected,
		Evidence: evidence,
	}, nil
}
