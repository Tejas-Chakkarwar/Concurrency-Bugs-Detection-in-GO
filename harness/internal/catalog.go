package internal

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// BugManifest describes a single bug directory.
type BugManifest struct {
	ID          string                `yaml:"id"`
	Category    string                `yaml:"category"`
	Title       string                `yaml:"title"`
	Description string                `yaml:"description"`
	Variants    []Variant             `yaml:"variants"`
	Parameters  Parameters            `yaml:"parameters"`
	Detection   DetectionExpectations `yaml:"detection_expectations"`
	PaperNotes  string                `yaml:"paper_notes"`
}

// Variant describes one buggy or fixed file within a bug directory.
type Variant struct {
	Name             string `yaml:"name"`
	File             string `yaml:"file"`
	ExpectedBehavior string `yaml:"expected_behavior"`
	FixTechnique     string `yaml:"fix_technique"`
}

// Parameters describes the sweep dimensions for this bug.
type Parameters struct {
	Goroutines []int `yaml:"goroutines"`
	Iterations []int `yaml:"iterations"`
}

// DetectionExpectations records which tools should catch this bug.
type DetectionExpectations struct {
	RaceDetector bool `yaml:"race_detector"`
	GoVet        bool `yaml:"go_vet"`
	GoDeadlock   bool `yaml:"go_deadlock"`
	Staticcheck  bool `yaml:"staticcheck"`
	Timeout      bool `yaml:"timeout"`
}

// LoadCatalog walks bugsDir and loads every manifest.yaml it finds.
func LoadCatalog(bugsDir string) ([]*BugManifest, error) {
	var manifests []*BugManifest
	err := filepath.Walk(bugsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Name() != "manifest.yaml" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var m BugManifest
		if err := yaml.Unmarshal(data, &m); err != nil {
			return err
		}
		manifests = append(manifests, &m)
		return nil
	})
	return manifests, err
}
