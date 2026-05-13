package internal

import (
	"os"

	"gopkg.in/yaml.v3"
)

// ExperimentConfig is loaded from a YAML config file.
type ExperimentConfig struct {
	Name           string     `yaml:"name"`
	Description    string     `yaml:"description"`
	Bugs           BugList    `yaml:"bugs"`
	Conditions     Conditions `yaml:"conditions"`
	Repetitions    int        `yaml:"repetitions"`
	TimeoutSeconds int        `yaml:"timeout_seconds"`
	Parallel       int        `yaml:"parallel"`
}

// BugList handles both "all" string and a list of bug IDs.
type BugList struct {
	All bool
	IDs []string
}

func (b *BugList) UnmarshalYAML(value *yaml.Node) error {
	if value.Value == "all" {
		b.All = true
		return nil
	}
	return value.Decode(&b.IDs)
}

// Conditions defines the parameter sweep space.
type Conditions struct {
	GOMAXPROCS   []int  `yaml:"gomaxprocs"`
	Goroutines   []int  `yaml:"goroutines"`
	Iterations   []int  `yaml:"iterations"`
	RaceDetector []bool `yaml:"race_detector"`
}

// LoadConfig reads a YAML config file from disk.
func LoadConfig(path string) (*ExperimentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg ExperimentConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
