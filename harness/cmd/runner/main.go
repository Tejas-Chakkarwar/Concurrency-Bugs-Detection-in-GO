package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tejaschakkarwar/concurrency-bug-study/harness/internal"
	"github.com/tejaschakkarwar/concurrency-bug-study/tools/godeadlock"
	"github.com/tejaschakkarwar/concurrency-bug-study/tools/govet"
	"github.com/tejaschakkarwar/concurrency-bug-study/tools/race"
	"github.com/tejaschakkarwar/concurrency-bug-study/tools/staticcheck"
	"github.com/tejaschakkarwar/concurrency-bug-study/tools/timeout"
)

func main() {
	configPath := flag.String("config", "", "Path to experiment config YAML (required)")
	outputDir := flag.String("output", "results/raw", "Directory for JSONL output")
	bugsFilter := flag.String("bugs", "", "Comma-separated list of bug IDs to run (default: all)")
	mode := flag.String("mode", "experiments", "Mode: experiments | tools")
	flag.Parse()

	if *configPath == "" {
		log.Fatal("--config is required")
	}

	cfg, err := internal.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("creating output dir: %v", err)
	}

	timestamp := time.Now().Format("20060102-150405")
	var outFile string
	if *mode == "tools" {
		outFile = filepath.Join(*outputDir, timestamp+"-tools.jsonl")
	} else {
		outFile = filepath.Join(*outputDir, timestamp+".jsonl")
	}

	writer, err := internal.NewJSONLWriter(outFile)
	if err != nil {
		log.Fatalf("creating output file: %v", err)
	}
	defer writer.Close()

	catalog, err := internal.LoadCatalog("bugs")
	if err != nil {
		log.Fatalf("loading catalog: %v", err)
	}

	// Build filter set
	filter := map[string]bool{}
	if *bugsFilter != "" {
		for _, id := range strings.Split(*bugsFilter, ",") {
			filter[strings.TrimSpace(id)] = true
		}
	} else if !cfg.Bugs.All {
		for _, id := range cfg.Bugs.IDs {
			filter[id] = true
		}
	}

	if *mode == "tools" {
		runToolsMode(catalog, filter, *outputDir, writer)
		return
	}

	runExperimentsMode(catalog, filter, cfg, writer, outFile)
}

// runExperimentsMode runs the experiment sweep (Phase 3 behaviour).
func runExperimentsMode(catalog []*internal.BugManifest, filter map[string]bool, cfg *internal.ExperimentConfig, writer *internal.JSONLWriter, outFile string) {
	conditions := internal.Sweep(cfg)
	to := time.Duration(cfg.TimeoutSeconds) * time.Second

	total := 0
	for _, manifest := range catalog {
		if len(filter) > 0 && !filter[manifest.ID] {
			continue
		}

		for _, variant := range manifest.Variants {
			for _, cond := range conditions {
				for rep := 0; rep < cfg.Repetitions; rep++ {
					ctx, cancel := context.WithTimeout(context.Background(), to)
					result, err := internal.RunVariant(ctx, "bugs", manifest.ID, variant.Name, cond)
					cancel()
					if err != nil {
						log.Printf("WARN: %s/%s rep=%d: %v", manifest.ID, variant.Name, rep, err)
					}
					if result != nil {
						if err := writer.Write(result); err != nil {
							log.Printf("WARN: writing result: %v", err)
						}
						total++
						if total%100 == 0 {
							fmt.Printf("Progress: %d runs written\n", total)
						}
					}
				}
			}
		}
	}

	fmt.Printf("Done. %d runs written to %s\n", total, outFile)
}

// runToolsMode runs each bug through all four detection tools and writes a
// ToolResult per (bug_id, tool) cell. The go-deadlock instrumented variants
// are used for deadlock bugs; the others use the standard bug package path.
func runToolsMode(catalog []*internal.BugManifest, filter map[string]bool, outputDir string, writer *internal.JSONLWriter) {
	ctx := context.Background()
	toolTimeout := 15 * time.Second

	total := 0
	for _, manifest := range catalog {
		if len(filter) > 0 && !filter[manifest.ID] {
			continue
		}

		pkgPath := fmt.Sprintf("./bugs/%s/", manifest.ID)
		bugID := manifest.ID

		// 1. go vet
		vetCtx, vetCancel := context.WithTimeout(ctx, toolTimeout)
		vetResult, _ := govet.Run(vetCtx, pkgPath)
		vetCancel()
		_ = writer.Write(internal.ToolResult{
			BugID:             bugID,
			Tool:              "go_vet",
			Detected:          vetResult != nil && vetResult.Detected,
			DetectionTimeMS:   0,
			DetectionEvidence: evidence(vetResult),
		})

		// 2. staticcheck
		scCtx, scCancel := context.WithTimeout(ctx, toolTimeout)
		scResult, _ := staticcheck.Run(scCtx, pkgPath)
		scCancel()
		_ = writer.Write(internal.ToolResult{
			BugID:             bugID,
			Tool:              "staticcheck",
			Detected:          scResult != nil && scResult.Detected,
			DetectionTimeMS:   0,
			DetectionEvidence: evidenceSC(scResult),
		})

		// 3. race detector (via go test -race on the package)
		raceCtx, raceCancel := context.WithTimeout(ctx, toolTimeout)
		raceResult, _ := race.Run(raceCtx, pkgPath)
		raceCancel()
		var raceDurMS int64
		if raceResult != nil {
			raceDurMS = raceResult.DurationMS
		}
		_ = writer.Write(internal.ToolResult{
			BugID:             bugID,
			Tool:              "race_detector",
			Detected:          raceResult != nil && raceResult.Detected,
			DetectionTimeMS:   raceDurMS,
			DetectionEvidence: raceEvidence(raceResult),
		})

		// 4. timeout-based detection — build the binary first, then run with tight timeout.
		// Pass default parameters so the bug actually executes its workload.
		timeoutDur := 5 * time.Second
		bugEnv := append(os.Environ(),
			"GOMAXPROCS=4",
			"GOROUTINES=8",
			"ITERATIONS=1000",
		)
		binary, buildErr := buildBugBinary(bugID)
		if buildErr == nil {
			toCtx, toCancel := context.WithTimeout(ctx, toolTimeout)
			toResult, _ := timeout.Run(toCtx, binary, bugEnv, timeoutDur)
			toCancel()
			_ = os.Remove(binary)
			var toDurMS int64
			if toResult != nil {
				toDurMS = toResult.DurationMS
			}
			_ = writer.Write(internal.ToolResult{
				BugID:           bugID,
				Tool:            "timeout",
				Detected:        toResult != nil && toResult.Detected,
				DetectionTimeMS: toDurMS,
			})
		} else {
			_ = writer.Write(internal.ToolResult{
				BugID:             bugID,
				Tool:              "timeout",
				Detected:          false,
				DetectionEvidence: buildErr.Error(),
			})
		}

		// 5. go-deadlock (only for deadlock bugs that have an instrumented variant)
		if manifest.Category == "deadlock" {
			deadlockName := filepath.Base(bugID)
			instrPath := fmt.Sprintf("./tools/godeadlock/instrumented_variants/%s", deadlockName)
			dlCtx, dlCancel := context.WithTimeout(ctx, toolTimeout)
			dlResult, _ := godeadlock.Run(dlCtx, instrPath)
			dlCancel()
			var dlDurMS int64
			var dlEvidence string
			var dlDetected bool
			if dlResult != nil {
				dlDurMS = dlResult.DurationMS
				dlEvidence = dlResult.DetectionEvidence
				dlDetected = dlResult.Detected
			}
			_ = writer.Write(internal.ToolResult{
				BugID:             bugID,
				Tool:              "go_deadlock",
				Detected:          dlDetected,
				DetectionTimeMS:   dlDurMS,
				DetectionEvidence: dlEvidence,
			})
		} else {
			// Not applicable for non-deadlock bugs
			_ = writer.Write(internal.ToolResult{
				BugID:             bugID,
				Tool:              "go_deadlock",
				Detected:          false,
				DetectionEvidence: "N/A: not a mutex-based deadlock bug",
			})
		}

		total++
		fmt.Printf("Tools run for: %s\n", bugID)
	}

	fmt.Printf("Done. Tools results for %d bugs written.\n", total)
}

// buildBugBinary compiles the buggy variant of a bug to a temp binary.
func buildBugBinary(bugID string) (string, error) {
	tmp, err := os.CreateTemp("", "bug-binary-*")
	if err != nil {
		return "", err
	}
	tmp.Close()

	cmd := fmt.Sprintf("go build -tags=buggy -o %s ./bugs/%s/", tmp.Name(), bugID)
	parts := strings.Fields(cmd)
	c := exec.Command(parts[0], parts[1:]...)
	out, err := c.CombinedOutput()
	if err != nil {
		os.Remove(tmp.Name())
		return "", fmt.Errorf("build failed: %s: %w", out, err)
	}
	return tmp.Name(), nil
}

func evidence(r *govet.Result) string {
	if r == nil {
		return ""
	}
	return r.Evidence
}

func evidenceSC(r *staticcheck.Result) string {
	if r == nil {
		return ""
	}
	return r.Evidence
}

func raceEvidence(r *race.Result) string {
	if r == nil {
		return ""
	}
	return r.Evidence
}
