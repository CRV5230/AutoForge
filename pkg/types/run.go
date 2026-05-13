package types

import "time"

// AttemptStatus tracks the durable lifecycle of one concrete task execution.
// Attempt projections are rebuildable views; event-log attempt events remain the
// source of truth.
type AttemptStatus string

const (
	AttemptStarted     AttemptStatus = "started"
	AttemptCompleted   AttemptStatus = "completed"
	AttemptFailed      AttemptStatus = "failed"
	AttemptTimedOut    AttemptStatus = "timed_out"
	AttemptInterrupted AttemptStatus = "interrupted"
	AttemptBlocked     AttemptStatus = "blocked"
)

// Terminal reports whether an attempt status ends that attempt lifecycle.
func (s AttemptStatus) Terminal() bool {
	switch s {
	case AttemptCompleted, AttemptFailed, AttemptTimedOut, AttemptInterrupted:
		return true
	default:
		return false
	}
}

// RunProjection is the operator-facing projection for a run.
type RunProjection struct {
	RunID       string                       `json:"run_id"`
	Status      string                       `json:"status"`
	StartedAt   time.Time                    `json:"started_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`
	CompletedAt *time.Time                   `json:"completed_at,omitempty"`
	Attempts    map[string]AttemptProjection `json:"attempts"`
}

// AttemptProjection is the operator-facing projection for one task attempt.
type AttemptProjection struct {
	RunID        string        `json:"run_id"`
	AttemptID    string        `json:"attempt_id"`
	TaskID       string        `json:"task_id"`
	Status       AttemptStatus `json:"status"`
	Mode         string        `json:"mode"`
	StartedAt    time.Time     `json:"started_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	FinishedAt   *time.Time    `json:"finished_at,omitempty"`
	EvidencePath string        `json:"evidence_path,omitempty"`
	ErrorClass   string        `json:"error_class,omitempty"`
	ErrorMessage string        `json:"error_message,omitempty"`
	EventID      string        `json:"event_id,omitempty"`
}
