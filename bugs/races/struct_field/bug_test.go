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
		// Race conditions can cause non-zero exit; still check output
		t.Logf("exit error (may be expected for buggy variant): %v", err)
	}
	return strings.TrimSpace(string(out))
}

func TestBuggyStructField(t *testing.T) {
	out := runVariant(t, "buggy")
	t.Logf("buggy output: %s", out)
	// The buggy variant should either trigger the bug or (rarely) complete clean.
	// We just ensure it produces one of the two expected outputs.
	if !strings.Contains(out, "BUG_TRIGGERED") && !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("unexpected output: %s", out)
	}
}

func TestFixedMutexStructField(t *testing.T) {
	out := runVariant(t, "fixed_mutex")
	t.Logf("fixed_mutex output: %s", out)
	if !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("fixed_mutex variant should always complete clean, got: %s", out)
	}
}

func TestFixedAtomicStructField(t *testing.T) {
	out := runVariant(t, "fixed_atomic")
	t.Logf("fixed_atomic output: %s", out)
	if !strings.Contains(out, "COMPLETED_CLEAN") {
		t.Errorf("fixed_atomic variant should always complete clean, got: %s", out)
	}
}
