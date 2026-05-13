package integration

import (
	"encoding/json"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// inMemLogger stores events in memory for integration testing.
type inMemLogger struct {
	entries []types.EventLogEntry
}

func (l *inMemLogger) Append(entry types.EventLogEntry) error {
	l.entries = append(l.entries, entry)
	return nil
}
func (l *inMemLogger) Replay(fromEventID string) ([]types.EventLogEntry, error) { return nil, nil }
func (l *inMemLogger) Validate() error                                          { return nil }

// TestStateMachine_AllValidTransitions exercises every defined valid transition.
func TestStateMachine_AllValidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(m *core.Machine)
		to      types.State
		trigger string
	}{
		// IDLE transitions
		{"IDLE -> RUNNING (start)", nil, types.StateRUNNING, "start"},

		// RUNNING transitions
		{"RUNNING -> RUNNING (task_complete)", func(m *core.Machine) { m.Start() }, types.StateRUNNING, "task_complete"},
		{"RUNNING -> FAILED_CLASSIFIED (task_failed)", func(m *core.Machine) { m.Start() }, types.StateFAILED_CLASSIFIED, "task_failed"},
		{"RUNNING -> HUMAN_REQUIRED (phase_complete)", func(m *core.Machine) { m.Start() }, types.StateHUMAN_REQUIRED, "phase_complete"},
		{"RUNNING -> RECOVERED (all_done)", func(m *core.Machine) { m.Start() }, types.StateRECOVERED, "all_done"},

		// FAILED_CLASSIFIED transitions (all 7 routing triggers)
		{"FAILED -> RETRYING (class_1_2)", func(m *core.Machine) { m.Start(); m.Transition(types.StateFAILED_CLASSIFIED, "task_failed") }, types.StateRETRYING, "class_1_2"},
		{"FAILED -> FIX_TASK (class_2)", func(m *core.Machine) { m.Start(); m.Transition(types.StateFAILED_CLASSIFIED, "task_failed") }, types.StateFIX_TASK_CREATED, "class_2"},
		{"FAILED -> BLOCKED (class_3)", func(m *core.Machine) { m.Start(); m.Transition(types.StateFAILED_CLASSIFIED, "task_failed") }, types.StateBLOCKED, "class_3"},
		{"FAILED -> REPLAN (class_4_5)", func(m *core.Machine) { m.Start(); m.Transition(types.StateFAILED_CLASSIFIED, "task_failed") }, types.StateREPLAN_REQUIRED, "class_4_5"},
		{"FAILED -> SPEC_REVISE (class_6)", func(m *core.Machine) { m.Start(); m.Transition(types.StateFAILED_CLASSIFIED, "task_failed") }, types.StateSPEC_REVISION_REQUIRED, "class_6"},
		{"FAILED -> HUMAN_REQUIRED (class_7_8)", func(m *core.Machine) { m.Start(); m.Transition(types.StateFAILED_CLASSIFIED, "task_failed") }, types.StateHUMAN_REQUIRED, "class_7_8"},

		// RETRYING transitions
		{"RETRYING -> RUNNING (retry_success)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateRETRYING, "class_1_2")
		}, types.StateRUNNING, "retry_success"},
		{"RETRYING -> BLOCKED (retry_exhausted)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateRETRYING, "class_1_2")
		}, types.StateBLOCKED, "retry_exhausted"},

		// FIX_TASK_CREATED
		{"FIX_TASK -> RUNNING (fix_complete)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateFIX_TASK_CREATED, "class_2")
		}, types.StateRUNNING, "fix_complete"},

		// REPLAN_REQUIRED
		{"REPLAN -> HUMAN (replan_ready)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateREPLAN_REQUIRED, "class_4_5")
		}, types.StateHUMAN_REQUIRED, "replan_ready"},

		// SPEC_REVISION_REQUIRED
		{"SPEC_REVISE -> HUMAN (spec_revise_ready)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateSPEC_REVISION_REQUIRED, "class_6")
		}, types.StateHUMAN_REQUIRED, "spec_revise_ready"},

		// HUMAN_REQUIRED
		{"HUMAN -> RUNNING (human_approved)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateHUMAN_REQUIRED, "class_7_8")
		}, types.StateRUNNING, "human_approved"},
		{"HUMAN -> BLOCKED (human_blocked)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateHUMAN_REQUIRED, "class_7_8")
		}, types.StateBLOCKED, "human_blocked"},

		// BLOCKED
		{"BLOCKED -> RUNNING (unblocked)", func(m *core.Machine) {
			m.Start()
			m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
			m.Transition(types.StateBLOCKED, "class_3")
		}, types.StateRUNNING, "unblocked"},

		// RECOVERED
		{"RECOVERED -> IDLE (session_start)", func(m *core.Machine) { m.Start(); m.Stop() }, types.StateIDLE, "session_start"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := &inMemLogger{}
			m := core.NewMachine(logger)
			if tt.setup != nil {
				tt.setup(m)
			}
			if err := m.Transition(tt.to, tt.trigger); err != nil {
				t.Fatalf("valid transition failed: %v", err)
			}
			if m.CurrentState() != tt.to {
				t.Errorf("expected state %s, got %s", tt.to, m.CurrentState())
			}
		})
	}
}

// TestStateMachine_InvalidTransitionsAreRejected verifies that invalid transitions
// are properly rejected with errors.
func TestStateMachine_InvalidTransitionsAreRejected(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(m *core.Machine)
		to      types.State
		trigger string
	}{
		{"start from RUNNING", func(m *core.Machine) { m.Start() }, types.StateRUNNING, "start"},
		{"stop from IDLE", nil, types.StateRECOVERED, "all_done"},
		{"task_failed from IDLE", nil, types.StateFAILED_CLASSIFIED, "task_failed"},
		{"human_approved from IDLE", nil, types.StateRUNNING, "human_approved"},
		{"retry_success from IDLE", nil, types.StateRUNNING, "retry_success"},
		{"class_1_2 from IDLE (skip FAILED)", nil, types.StateRETRYING, "class_1_2"},
		{"unblocked from RUNNING", func(m *core.Machine) { m.Start() }, types.StateRUNNING, "unblocked"},
		{"session_start from RUNNING", func(m *core.Machine) { m.Start() }, types.StateIDLE, "session_start"},
		// ABORTED is a terminal state with no outgoing edges.
		// There are no defined transitions into ABORTED, so attempting invalid ones should fail.
		{"nonexistent_trigger from IDLE", nil, types.StateRUNNING, "nonexistent_trigger"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := &inMemLogger{}
			m := core.NewMachine(logger)
			if tt.setup != nil {
				tt.setup(m)
			}
			if err := m.Transition(tt.to, tt.trigger); err == nil {
				t.Errorf("expected error for invalid transition %s->%s (%s), got nil", m.CurrentState(), tt.to, tt.trigger)
			}
		})
	}
}

// TestStateMachine_TransitionLogsPayload verifies that transition events are logged
// with correct payload data.
func TestStateMachine_TransitionLogsPayload(t *testing.T) {
	logger := &inMemLogger{}
	m := core.NewMachine(logger)

	m.Start()                                                 // IDLE -> RUNNING
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed") // RUNNING -> FAILED
	m.Transition(types.StateRETRYING, "class_1_2")            // FAILED -> RETRYING
	m.Transition(types.StateRUNNING, "retry_success")         // RETRYING -> RUNNING
	m.Stop()                                                  // RUNNING -> RECOVERED

	if len(logger.entries) != 5 {
		t.Fatalf("expected 5 event entries, got %d", len(logger.entries))
	}

	expected := []struct {
		from, to, trigger string
	}{
		{"IDLE", "RUNNING", "start"},
		{"RUNNING", "FAILED_CLASSIFIED", "task_failed"},
		{"FAILED_CLASSIFIED", "RETRYING", "class_1_2"},
		{"RETRYING", "RUNNING", "retry_success"},
		{"RUNNING", "RECOVERED", "all_done"},
	}

	for i, exp := range expected {
		var payload struct {
			From    string `json:"from"`
			To      string `json:"to"`
			Trigger string `json:"trigger"`
		}
		if err := json.Unmarshal(logger.entries[i].Payload, &payload); err != nil {
			t.Fatalf("entry %d: unmarshal payload: %v", i, err)
		}
		if payload.From != exp.from || payload.To != exp.to || payload.Trigger != exp.trigger {
			t.Errorf("entry %d: got from=%s to=%s trigger=%s, want from=%s to=%s trigger=%s",
				i, payload.From, payload.To, payload.Trigger, exp.from, exp.to, exp.trigger)
		}
	}
}

// TestStateMachine_CanTransitionAPI verifies CanTransition for all states.
func TestStateMachine_CanTransitionAPI(t *testing.T) {
	logger := &inMemLogger{}
	m := core.NewMachine(logger)

	// IDLE can only transition to RUNNING with "start".
	if !m.CanTransition(types.StateRUNNING, "start") {
		t.Error("IDLE should accept 'start' to RUNNING")
	}
	if m.CanTransition(types.StateRECOVERED, "all_done") {
		t.Error("IDLE should not accept 'all_done' to RECOVERED")
	}

	m.Start()

	// RUNNING can self-loop on task_complete.
	if !m.CanTransition(types.StateRUNNING, "task_complete") {
		t.Error("RUNNING should accept 'task_complete'")
	}

	// RUNNING can go to FAILED_CLASSIFIED.
	if !m.CanTransition(types.StateFAILED_CLASSIFIED, "task_failed") {
		t.Error("RUNNING should accept 'task_failed'")
	}

	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")

	// FAILED_CLASSIFIED can route to multiple states.
	if !m.CanTransition(types.StateRETRYING, "class_1_2") {
		t.Error("FAILED_CLASSIFIED should accept class_1_2 -> RETRYING")
	}
	if !m.CanTransition(types.StateBLOCKED, "class_3") {
		t.Error("FAILED_CLASSIFIED should accept class_3 -> BLOCKED")
	}
}
