// analyzer reads a runtime/trace file produced by the collector and emits a
// JSON summary with key scheduling statistics: goroutine counts over time,
// blocked-goroutine intervals, GC events, and proc utilization.
//
// Usage:
//
//	go run ./traces/analyzer --trace traces/output/races_counter.trace --bug races/counter
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	exptrace "golang.org/x/exp/trace"
)

// TraceSummary holds extracted statistics from a .trace file.
type TraceSummary struct {
	BugID            string  `json:"bug_id"`
	TraceFile        string  `json:"trace_file"`
	DurationNS       int64   `json:"duration_ns"`
	MaxGoroutines    int     `json:"max_goroutines"`
	BlockedIntervals int     `json:"blocked_intervals"`
	GCEvents         int     `json:"gc_events"`
	ProcUtilization  float64 `json:"proc_utilization"`
	TotalEvents      int     `json:"total_events"`
}

func main() {
	traceFile := flag.String("trace", "", "Path to .trace file (required)")
	bugID := flag.String("bug", "", "Bug ID label (e.g. races/counter)")
	outputFile := flag.String("output", "", "Output JSON summary file (default: stdout)")
	flag.Parse()

	if *traceFile == "" {
		log.Fatal("--trace is required")
	}

	summary, err := analyzeTrace(*traceFile, *bugID)
	if err != nil {
		log.Fatalf("analyzing trace: %v", err)
	}

	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		log.Fatalf("marshaling summary: %v", err)
	}

	if *outputFile != "" {
		if err := os.WriteFile(*outputFile, data, 0644); err != nil {
			log.Fatalf("writing output: %v", err)
		}
		fmt.Printf("Summary written to %s\n", *outputFile)
	} else {
		fmt.Println(string(data))
	}
}

func analyzeTrace(traceFile, bugID string) (*TraceSummary, error) {
	f, err := os.Open(traceFile)
	if err != nil {
		return nil, fmt.Errorf("opening trace: %w", err)
	}
	defer f.Close()

	r, err := exptrace.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("creating trace reader: %w", err)
	}

	var (
		totalEvents      int
		gcEvents         int
		blockedIntervals int
		maxGoroutines    int
		activeGoroutines = map[exptrace.GoID]exptrace.GoState{}

		// For proc utilization: count executing ticks vs total proc-time ticks
		procRunningNS int64
		procTotalNS   int64
		procStart     = map[exptrace.ProcID]int64{} // proc -> start ns

		firstEventNS int64
		lastEventNS  int64
		firstSeen    bool
	)

	for {
		ev, err := r.ReadEvent()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading event: %w", err)
		}

		totalEvents++
		nowNS := int64(ev.Time())

		if !firstSeen {
			firstEventNS = nowNS
			firstSeen = true
		}
		lastEventNS = nowNS

		switch ev.Kind() {
		case exptrace.EventStateTransition:
			st := ev.StateTransition()
			res := st.Resource

			switch res.Kind {
			case exptrace.ResourceGoroutine:
				gid := res.Goroutine()
				_, to := st.Goroutine()
				switch to {
				case exptrace.GoNotExist:
					delete(activeGoroutines, gid)
				default:
					activeGoroutines[gid] = to
				}
				// Count goroutines blocked (waiting)
				waitingCount := 0
				for _, state := range activeGoroutines {
					if state == exptrace.GoWaiting {
						waitingCount++
					}
				}
				if waitingCount > 0 {
					blockedIntervals++
				}
				if len(activeGoroutines) > maxGoroutines {
					maxGoroutines = len(activeGoroutines)
				}

			case exptrace.ResourceProc:
				pid := res.Proc()
				_, to := st.Proc()
				switch to {
				case exptrace.ProcRunning:
					procStart[pid] = nowNS
				case exptrace.ProcIdle, exptrace.ProcUndetermined:
					if start, ok := procStart[pid]; ok {
						procRunningNS += nowNS - start
						delete(procStart, pid)
					}
				}
				procTotalNS += 1 // increment as a counter; real utilization below
			}

		case exptrace.EventRangeBegin:
			r2 := ev.Range()
			if r2.Name == "GC concurrent mark phase" || r2.Name == "GC mark assist" {
				gcEvents++
			}
		}
	}

	// Compute proc utilization as ratio of proc-running time to total elapsed time.
	durationNS := lastEventNS - firstEventNS
	var procUtil float64
	if durationNS > 0 {
		procUtil = float64(procRunningNS) / float64(durationNS)
		if procUtil > 1.0 {
			procUtil = 1.0 // cap at 100% (multi-proc running time can exceed wall time)
		}
	}

	return &TraceSummary{
		BugID:            bugID,
		TraceFile:        traceFile,
		DurationNS:       durationNS,
		MaxGoroutines:    maxGoroutines,
		BlockedIntervals: blockedIntervals,
		GCEvents:         gcEvents,
		ProcUtilization:  procUtil,
		TotalEvents:      totalEvents,
	}, nil
}
