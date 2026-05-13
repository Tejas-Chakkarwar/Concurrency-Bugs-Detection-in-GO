// Package govet wraps `go vet` for use in the harness.
package govet

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
)

// Result from running go vet on a package.
type Result struct {
	Detected bool
	Evidence string
}

// Run executes `go vet -tags=buggy ./pkgPath` and returns whether any issues were found.
func Run(ctx context.Context, pkgPath string) (*Result, error) {
	cmd := exec.CommandContext(ctx, "go", "vet", "-tags=buggy", pkgPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	evidence := stderr.String()
	detected := err != nil && strings.TrimSpace(evidence) != ""
	return &Result{
		Detected: detected,
		Evidence: evidence,
	}, nil
}
