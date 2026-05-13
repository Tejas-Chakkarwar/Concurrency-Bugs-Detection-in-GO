package internal

import (
	"encoding/json"
	"os"
	"time"
)

// RunResult captures the outcome of a single experiment run.
type RunResult struct {
	RunID     string    `json:"run_id"`
	Timestamp time.Time `json:"timestamp"`
	BugID     string    `json:"bug_id"`
	Variant   string    `json:"variant"`
	Condition Condition `json:"condition"`
	Result    Outcome   `json:"result"`
}

// Condition parameterizes a single run.
type Condition struct {
	GOMAXPROCS   int  `json:"gomaxprocs"`
	Goroutines   int  `json:"goroutines"`
	Iterations   int  `json:"iterations"`
	RaceDetector bool `json:"race_detector"`
}

// Outcome captures what happened during the run.
type Outcome struct {
	ExitCode      int     `json:"exit_code"`
	DurationMS    float64 `json:"duration_ms"`
	RaceDetected  bool    `json:"race_detected"`
	Deadlocked    bool    `json:"deadlocked"`
	TriggerMarker bool    `json:"triggered_marker"`
	StderrExcerpt string  `json:"stderr_excerpt"`
	Stdout        string  `json:"stdout"`
}

// ToolResult captures detection by a static/dynamic analysis tool.
type ToolResult struct {
	BugID             string `json:"bug_id"`
	Tool              string `json:"tool"`
	Detected          bool   `json:"detected"`
	DetectionTimeMS   int64  `json:"detection_time_ms"`
	DetectionEvidence string `json:"detection_evidence"`
}

// JSONLWriter appends JSON lines to a file.
type JSONLWriter struct {
	f *os.File
}

func NewJSONLWriter(path string) (*JSONLWriter, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &JSONLWriter{f: f}, nil
}

func (w *JSONLWriter) Write(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = w.f.Write(b)
	return err
}

func (w *JSONLWriter) Close() error {
	return w.f.Close()
}
