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
const pkgMap = "./bugs/races/map_access/"

func rootDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not determine test file path")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func runVariant(t *testing.T, root, pkg, tag string) string {
	t.Helper()
	cmd := exec.Command(gobin, "run", "-tags="+tag, pkg)
	cmd.Dir = root
	out, _ := cmd.CombinedOutput()
	return strings.TrimSpace(string(out))
}

func TestMapBuggy(t *testing.T) {
	root := rootDir(t)
	triggered := false
	for attempt := 0; attempt < 10; attempt++ {
		out := runVariant(t, root, pkgMap, "buggy")
		if strings.Contains(out, "BUG_TRIGGERED") ||
			strings.Contains(out, "concurrent map") ||
			strings.Contains(out, "fatal error") {
			triggered = true
			t.Logf("BUG_TRIGGERED on attempt %d: %s", attempt+1, out)
			break
		}
	}
	if !triggered {
		t.Error("expected BUG_TRIGGERED at least once in 10 runs, but always got COMPLETED_CLEAN")
	}
}

func TestMapFixedMutex(t *testing.T) {
	root := rootDir(t)
	for attempt := 0; attempt < 5; attempt++ {
		out := runVariant(t, root, pkgMap, "fixed_mutex")
		if !strings.Contains(out, "COMPLETED_CLEAN") {
			t.Errorf("attempt %d: expected COMPLETED_CLEAN, got: %s", attempt+1, out)
		}
	}
}

func TestMapFixedChannel(t *testing.T) {
	root := rootDir(t)
	for attempt := 0; attempt < 5; attempt++ {
		out := runVariant(t, root, pkgMap, "fixed_channel")
		if !strings.Contains(out, "COMPLETED_CLEAN") {
			t.Errorf("attempt %d: expected COMPLETED_CLEAN, got: %s", attempt+1, out)
		}
	}
}
