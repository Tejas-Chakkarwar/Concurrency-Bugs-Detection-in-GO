package main_test

import (
	"os/exec"
	"strings"
	"testing"
)

func runVariant(t *testing.T, tag string) string {
	t.Helper()
	cmd := exec.Command("go", "run", "-tags="+tag, ".")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("exit error (may be expected for buggy variant): %v", err)
	}
	return strings.TrimSpace(string(out))
}

func TestBuggyDoubleCheck(t *testing.T) {
	out := runVariant(t, "buggy")
	t.Logf("buggy output: %s", out)
	if !strings.Contains(out, "BUG_TRIGGERED") && !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("unexpected output: %s", out)
	}
}

func TestFixedMutexDoubleCheck(t *testing.T) {
	out := runVariant(t, "fixed_mutex")
	t.Logf("fixed_mutex output: %s", out)
	if !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("fixed_mutex variant should always complete clean, got: %s", out)
	}
}

func TestFixedAtomicDoubleCheck(t *testing.T) {
	out := runVariant(t, "fixed_atomic")
	t.Logf("fixed_atomic output: %s", out)
	if !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("fixed_atomic variant should always complete clean, got: %s", out)
	}
}
