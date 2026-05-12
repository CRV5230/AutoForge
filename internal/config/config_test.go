package config

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.EventLogPath != ".autoforge/event.log" {
		t.Errorf("EventLogPath = %q, want %q", cfg.EventLogPath, ".autoforge/event.log")
	}
	if cfg.RetryBudget != 3 {
		t.Errorf("RetryBudget = %d, want 3", cfg.RetryBudget)
	}
	if cfg.InterviewCap != 20 {
		t.Errorf("InterviewCap = %d, want 20", cfg.InterviewCap)
	}
}

func TestLoadDefault(t *testing.T) {
	cfg, err := Load([]byte(""))
	if err != nil {
		t.Fatalf("Load empty: %v", err)
	}
	if cfg.RetryBudget != 3 {
		t.Errorf("RetryBudget = %d, want default 3", cfg.RetryBudget)
	}
}

func TestLoadOverride(t *testing.T) {
	cfg, err := Load([]byte("retry_budget: 5\nphase_max_tasks: 10\n"))
	if err != nil {
		t.Fatalf("Load override: %v", err)
	}
	if cfg.RetryBudget != 5 {
		t.Errorf("RetryBudget = %d, want 5", cfg.RetryBudget)
	}
	if cfg.PhaseMaxTasks != 10 {
		t.Errorf("PhaseMaxTasks = %d, want 10", cfg.PhaseMaxTasks)
	}
	if cfg.EventLogPath != ".autoforge/event.log" {
		t.Errorf("EventLogPath = %q, want default", cfg.EventLogPath)
	}
}
