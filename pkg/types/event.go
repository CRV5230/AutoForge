package types

import (
	"encoding/json"
	"time"
)

// EventType enumerates the types of events that can be recorded.
type EventType string

const (
	EventStateTransition       EventType = "state_transition"
	EventTaskDispatched        EventType = "task_dispatched"
	EventTaskCompleted         EventType = "task_completed"
	EventTaskFailed            EventType = "task_failed"
	EventHumanDecision         EventType = "human_decision"
	EventGateResult            EventType = "gate_result"
	EventSpecChanged           EventType = "spec_changed"
	EventPlanChanged           EventType = "plan_changed"
	EventFailureClassified     EventType = "failure_classified"
	EventRecoveryAction        EventType = "recovery_action"
	EventDecisionCardCreated   EventType = "decision_card_created"
	EventDecisionCardExpired   EventType = "decision_card_expired"
	EventDecisionRequested     EventType = "decision_requested"
	EventDecisionResponded     EventType = "decision_responded"
	EventTaskDispatchRequested EventType = "task_dispatch_requested"
	EventMemoryCheck           EventType = "memory_check"
	EventDriftDetected         EventType = "drift_detected"
	EventAllDone               EventType = "all_done"
	EventCheckpoint            EventType = "checkpoint"
)

// EventLogEntry is a single append-only record in the event log.
// PrevHash forms a SHA-256 hash chain for tamper detection.
type EventLogEntry struct {
	EventID   string          `json:"event_id"`
	EventType EventType       `json:"event_type"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
	Checksum  string          `json:"checksum"`
	PrevHash  string          `json:"prev_hash"`
}
