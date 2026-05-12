// Package config manages AutoForge V2's YAML-based project configuration.
package config

import (
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all project-level configuration for AutoForge V2.
type Config struct {
	EventLogPath    string        `yaml:"event_log_path"`
	StateDir        string        `yaml:"state_dir"`
	DecisionTimeout time.Duration `yaml:"decision_timeout"`
	RetryBudget     int           `yaml:"retry_budget"`
	PhaseMaxTasks   int           `yaml:"phase_max_tasks"`
	CriticalPathMax int           `yaml:"critical_path_max"`
	DAGMaxLevels    int           `yaml:"dag_max_levels"`
	ActiveFrontier  int           `yaml:"active_frontier"`
	InterviewCap    int           `yaml:"interview_cap"`
	NoGit           bool          `yaml:"no_git"`
}

// DefaultConfig returns sensible defaults for all fields.
func DefaultConfig() *Config {
	return &Config{
		EventLogPath:    ".autoforge/event.log",
		StateDir:        ".autoforge/state",
		DecisionTimeout: 24 * time.Hour,
		RetryBudget:     3,
		PhaseMaxTasks:   12,
		CriticalPathMax: 10,
		DAGMaxLevels:    4,
		ActiveFrontier:  5,
		InterviewCap:    20,
		NoGit:           false,
	}
}

// Load parses YAML bytes into a Config, applying defaults for missing fields.
func Load(data []byte) (*Config, error) {
	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
