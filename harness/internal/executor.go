package internal

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/google/uuid"
)

// RunVariant builds and executes a single bug variant under the given condition.
// bugsDir is the root of the bugs/ tree; bugID is e.g. "races/counter".
func RunVariant(ctx context.Context, bugsDir, bugID, variant string, cond Condition) (*RunResult, error) {
	start := time.Now()

	// Build args
	buildArgs := []string{"run"}
	if cond.RaceDetector {
		buildArgs = append(buildArgs, "-race")
	}
	buildArgs = append(buildArgs, fmt.Sprintf("-tags=%s", variant))
	buildArgs = append(buildArgs, fmt.Sprintf("./%s/%s/", bugsDir, bugID))

	cmd := exec.CommandContext(ctx, "go", buildArgs...)
	cmd.Env = append(cmd.Environ(),
		fmt.Sprintf("GOMAXPROCS=%d", cond.GOMAXPROCS),
		fmt.Sprintf("GOROUTINES=%d", cond.Goroutines),
		fmt.Sprintf("ITERATIONS=%d", cond.Iterations),
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	duration := time.Since(start)

	exitCode := 0
	deadlocked := false
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		if ctx.Err() != nil {
			deadlocked = true
			exitCode = -1
		}
	}

	stdoutStr := stdout.String()
	stderrStr := stderr.String()

	if ParseDeadlockEvidence(stderrStr) {
		deadlocked = true
	}

	result := &RunResult{
		RunID:     uuid.New().String(),
		Timestamp: start.UTC(),
		BugID:     bugID,
		Variant:   variant,
		Condition: cond,
		Result: Outcome{
			ExitCode:      exitCode,
			DurationMS:    float64(duration.Milliseconds()),
			RaceDetected:  ParseRaceDetected(stderrStr),
			Deadlocked:    deadlocked,
			TriggerMarker: ParseTriggerMarker(stdoutStr),
			StderrExcerpt: StderrExcerpt(stderrStr, 20),
			Stdout:        stdoutStr,
		},
	}

	return result, nil
}
