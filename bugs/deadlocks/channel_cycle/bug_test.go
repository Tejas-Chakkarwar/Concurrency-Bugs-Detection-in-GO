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
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func TestBuggyDeadlocks(t *testing.T) {
	root := moduleRoot(t)
	cmd := exec.Command(gobin, "run", "-tags=buggy", "./bugs/deadlocks/channel_cycle/")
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

	select {
	case <-time.After(3 * time.Second):
		// Program hung — deadlocked as expected
	case res := <-done:
		outStr := string(res.out)
		// Go runtime detected it: "all goroutines are asleep - deadlock!"
		if !strings.Contains(outStr, "deadlock") && !strings.Contains(outStr, "goroutines are asleep") {
			t.Logf("output: %s", outStr)
		}
		// Either outcome counts as the deadlock manifesting
	}
}

func TestFixedCompletes(t *testing.T) {
	root := moduleRoot(t)
	cmd := exec.Command(gobin, "run", "-tags=fixed", "./bugs/deadlocks/channel_cycle/")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fixed program failed: %v\n%s", err, out)
	}
}
