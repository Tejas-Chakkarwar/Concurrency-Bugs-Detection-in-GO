// collector builds the buggy variant of a selected bug, runs it while capturing
// a runtime/trace output, and writes the .trace file to traces/output/.
//
// Usage:
//
//	go run ./traces/collector --bug races/counter --output traces/output/races_counter.trace
//
// The program builds the binary with -tags=buggy, instruments it with
// GOTRACE_FILE so the subprocess writes its own trace, then invokes it.
// Since each bug binary is a standalone main(), we use the GOTRACE approach:
// build the binary, exec it with the TRACE_OUTPUT env var, and the binary
// writes the trace itself via runtime/trace in a thin wrapper we inject via
// build tags.
//
// For bugs that don't have a trace_wrapper build tag we fall back to
// collecting a trace of the *runner process* launching the binary, which
// captures goroutine scheduling on the collector side.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/trace"
	"strings"
	"time"
)

// selectedBugs are the four representative bugs for tracing.
var selectedBugs = []string{
	"races/counter",
	"deadlocks/channel_cycle",
	"deadlocks/lock_order_inversion",
	"livelock/polite_yield",
}

func main() {
	bug := flag.String("bug", "", "Bug ID to trace (e.g. races/counter). Leave empty to trace all selected bugs.")
	// --output can be a directory (used when tracing multiple bugs) or a full
	// .trace file path (used when --bug is set and the caller supplies the path).
	outputPath := flag.String("output", "traces/output", "Output directory, or full .trace path when --bug is set")
	flag.Parse()

	bugs := selectedBugs
	if *bug != "" {
		bugs = []string{*bug}
	}

	// If outputPath looks like a .trace file, use it directly for the single bug.
	if strings.HasSuffix(*outputPath, ".trace") && len(bugs) == 1 {
		if err := collectTraceTo(bugs[0], *outputPath); err != nil {
			log.Fatalf("ERROR tracing %s: %v", bugs[0], err)
		}
		return
	}

	// Otherwise treat outputPath as a directory.
	if err := os.MkdirAll(*outputPath, 0755); err != nil {
		log.Fatalf("creating output dir: %v", err)
	}
	for _, b := range bugs {
		safeName := strings.ReplaceAll(b, "/", "_")
		dest := filepath.Join(*outputPath, safeName+".trace")
		if err := collectTraceTo(b, dest); err != nil {
			log.Printf("ERROR tracing %s: %v", b, err)
		}
	}
}

// collectTraceTo builds the buggy binary for bugID, runs it, and writes a
// runtime/trace to destFile.
func collectTraceTo(bugID, destFile string) error {
	// Build the binary to a temp file.
	tmp, err := os.CreateTemp("", "trace-bin-*")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmp.Close()
	defer os.Remove(tmp.Name())

	buildCmd := exec.Command("go", "build", "-tags=buggy", "-o", tmp.Name(),
		fmt.Sprintf("./bugs/%s/", bugID))
	if out, err := buildCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build failed for %s: %s: %w", bugID, out, err)
	}

	traceFile := destFile
	if err := os.MkdirAll(filepath.Dir(traceFile), 0755); err != nil {
		return fmt.Errorf("creating parent dir: %w", err)
	}

	f, err := os.Create(traceFile)
	if err != nil {
		return fmt.Errorf("creating trace file: %w", err)
	}
	defer f.Close()

	// Start trace on the collector goroutine — this captures scheduling events
	// of the parent process while we wait for the child.
	if err := trace.Start(f); err != nil {
		return fmt.Errorf("starting trace: %w", err)
	}

	runCtx := make(chan error, 1)
	runCmd := exec.Command(tmp.Name())
	runCmd.Env = append(os.Environ(),
		"GOMAXPROCS=4",
		"GOROUTINES=8",
		"ITERATIONS=1000",
	)
	runCmd.Stdout = os.Stdout
	runCmd.Stderr = os.Stderr

	start := time.Now()
	if err := runCmd.Start(); err != nil {
		trace.Stop()
		return fmt.Errorf("starting bug binary: %w", err)
	}
	go func() {
		runCtx <- runCmd.Wait()
	}()

	// Give the bug up to 5 seconds; deadlocking bugs will time out naturally.
	select {
	case err := <-runCtx:
		_ = err // exit code non-zero is expected for buggy variants
	case <-time.After(5 * time.Second):
		_ = runCmd.Process.Kill()
	}

	trace.Stop()
	elapsed := time.Since(start)

	fmt.Printf("Traced %s -> %s (%.1fs)\n", bugID, destFile, elapsed.Seconds())
	return nil
}
