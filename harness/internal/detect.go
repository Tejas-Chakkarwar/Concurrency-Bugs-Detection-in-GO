package internal

import "strings"

// ParseRaceDetected returns true if the race detector fired in stderr.
func ParseRaceDetected(stderr string) bool {
	return strings.Contains(stderr, "WARNING: DATA RACE") ||
		strings.Contains(stderr, "DATA RACE")
}

// ParseTriggerMarker returns true if the program printed a BUG_TRIGGERED line.
func ParseTriggerMarker(stdout string) bool {
	return strings.Contains(stdout, "BUG_TRIGGERED:")
}

// ParseDeadlockEvidence returns true if go-deadlock or the runtime printed a deadlock message.
func ParseDeadlockEvidence(stderr string) bool {
	return strings.Contains(stderr, "POTENTIAL DEADLOCK") ||
		strings.Contains(stderr, "all goroutines are asleep") ||
		strings.Contains(stderr, "deadlock!")
}

// StderrExcerpt returns the first N lines of stderr for storage.
func StderrExcerpt(stderr string, n int) string {
	lines := strings.SplitN(stderr, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "\n")
}
