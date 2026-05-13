package main_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const gobin = "/opt/homebrew/Cellar/go/1.26.0/libexec/bin/go"

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not determine test file path")
	}
	// .../bugs/deadlocks/lock_order_inversion/bug_test.go — 3 levels up
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// isDeadlocked returns true if the output or exit code indicates a deadlock.
// The Go runtime detects some deadlocks and exits with status 2 ("all goroutines asleep").
// Others must be killed by the test timeout.
func isDeadlocked(out string, err error, timedOut bool) bool {
	if timedOut {
		return true
	}
	return strings.Contains(out, "deadlock") ||
		strings.Contains(out, "goroutines are asleep")
}

func TestBuggyDeadlocks(t *testing.T) {
	root := moduleRoot(t)
	cmd := exec.Command(gobin, "run", "-tags=buggy", "./bugs/deadlocks/lock_order_inversion/")
	cmd.Dir = root

	done := make(chan struct {
		out []byte
		err error
	}, 1)
	go func() {
		out, err := cmd.CombinedOutput()
		done <- struct {
			out []byte
			err error
		}{out, err}
	}()

	timedOut := false
	var res struct {
		out []byte
		err error
	}

	select {
	case <-time.After(3 * time.Second):
		timedOut = true
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	case res = <-done:
	}

	if !isDeadlocked(string(res.out), res.err, timedOut) {
		t.Fatalf("expected deadlock but program completed cleanly.\nOutput: %s", res.out)
	}
	t.Logf("deadlock confirmed (timeout=%v): %s", timedOut, string(res.out))
}

func TestFixedCompletes(t *testing.T) {
	root := moduleRoot(t)
	cmd := exec.Command(gobin, "run", "-tags=fixed", "./bugs/deadlocks/lock_order_inversion/")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fixed program failed: %v\n%s", err, out)
	}
}
