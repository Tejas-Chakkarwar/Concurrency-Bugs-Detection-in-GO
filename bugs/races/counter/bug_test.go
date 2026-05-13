//go:build !buggy && !fixed_mutex && !fixed_atomic && !fixed_channel

package main_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const gobin = "/opt/homebrew/Cellar/go/1.26.0/libexec/bin/go"
const pkgCounter = "./bugs/races/counter/"

// rootDir returns the module root derived from this test file's location.
func rootDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not determine test file path")
	}
	// file is .../bugs/races/counter/bug_test.go — go up 3 levels
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func runVariant(t *testing.T, root, pkg, tag string) string {
	t.Helper()
	cmd := exec.Command(gobin, "run", "-tags="+tag, pkg)
	cmd.Dir = root
	out, _ := cmd.CombinedOutput()
	return strings.TrimSpace(string(out))
}

func TestCounterBuggy(t *testing.T) {
	root := rootDir(t)
	triggered := false
	for attempt := 0; attempt < 10; attempt++ {
		out := runVariant(t, root, pkgCounter, "buggy")
		if strings.Contains(out, "BUG_TRIGGERED") {
			triggered = true
			t.Logf("BUG_TRIGGERED on attempt %d: %s", attempt+1, out)
			break
		}
	}
	if !triggered {
		t.Error("expected BUG_TRIGGERED at least once in 10 runs, but always got COMPLETED_CLEAN")
	}
}

func TestCounterFixedMutex(t *testing.T) {
	root := rootDir(t)
	for attempt := 0; attempt < 5; attempt++ {
		out := runVariant(t, root, pkgCounter, "fixed_mutex")
		if !strings.Contains(out, "COMPLETED_CLEAN") {
			t.Errorf("attempt %d: expected COMPLETED_CLEAN, got: %s", attempt+1, out)
		}
	}
}

func TestCounterFixedAtomic(t *testing.T) {
	root := rootDir(t)
	for attempt := 0; attempt < 5; attempt++ {
		out := runVariant(t, root, pkgCounter, "fixed_atomic")
		if !strings.Contains(out, "COMPLETED_CLEAN") {
			t.Errorf("attempt %d: expected COMPLETED_CLEAN, got: %s", attempt+1, out)
		}
	}
}

func TestCounterFixedChannel(t *testing.T) {
	root := rootDir(t)
	for attempt := 0; attempt < 5; attempt++ {
		out := runVariant(t, root, pkgCounter, "fixed_channel")
		if !strings.Contains(out, "COMPLETED_CLEAN") {
			t.Errorf("attempt %d: expected COMPLETED_CLEAN, got: %s", attempt+1, out)
		}
	}
}
