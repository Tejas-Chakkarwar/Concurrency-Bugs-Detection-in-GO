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

func TestBuggyVisibilityFlag(t *testing.T) {
	out := runVariant(t, "buggy")
	t.Logf("buggy output: %s", out)
	if !strings.Contains(out, "BUG_TRIGGERED") && !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("unexpected output: %s", out)
	}
}

func TestFixedAtomicVisibilityFlag(t *testing.T) {
	out := runVariant(t, "fixed_atomic")
	t.Logf("fixed_atomic output: %s", out)
	if !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("fixed_atomic variant should always complete clean, got: %s", out)
	}
}

func TestFixedChannelVisibilityFlag(t *testing.T) {
	out := runVariant(t, "fixed_channel")
	t.Logf("fixed_channel output: %s", out)
	if !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("fixed_channel variant should always complete clean, got: %s", out)
	}
}
