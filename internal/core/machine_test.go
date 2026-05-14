package core

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/autoforge/autoforge/pkg/types"
)

// testEventLogger stores entries in memory for test assertions.
type testEventLogger struct {
	entries []types.EventLogEntry
}

func (l *testEventLogger) Append(entry types.EventLogEntry) error {
	l.entries = append(l.entries, entry)
	return nil
}
func (l *testEventLogger) Replay(fromEventID string) ([]types.EventLogEntry, error) { return nil, nil }
func (l *testEventLogger) Validate() error                                          { return nil }

type mockEventLogger struct{}

func (m *mockEventLogger) Append(entry types.EventLogEntry) error { return nil }
func (m *mockEventLogger) Replay(fromEventID string) ([]types.EventLogEntry, error) {
	return nil, nil
}
func (m *mockEventLogger) Validate() error { return nil }

func newTestMachine() *Machine {
	return NewMachine(&mockEventLogger{})
}

func TestNewMachine_IDLE(t *testing.T) {
	m := newTestMachine()
	if m.CurrentState() != types.StateIDLE {
		t.Errorf("expected IDLE, got %s", m.CurrentState())
	}
}

func TestStart_OK(t *testing.T) {
	m := newTestMachine()
	if err := m.Start(); err != nil {
		t.Fatalf("Start() failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestStop_OK(t *testing.T) {
	m := newTestMachine()
	if err := m.Start(); err != nil {
		t.Fatalf("Start() failed: %v", err)
	}
	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() failed: %v", err)
	}
	if m.CurrentState() != types.StateRECOVERED {
		t.Errorf("expected RECOVERED, got %s", m.CurrentState())
	}
}

func TestRunningSelfLoop(t *testing.T) {
	m := newTestMachine()
	if err := m.Start(); err != nil {
		t.Fatalf("Start() failed: %v", err)
	}
	if err := m.Transition(types.StateRUNNING, "task_complete"); err != nil {
		t.Fatalf("task_complete transition failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestFailureRouting_Class1_2(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	if err := m.Transition(types.StateRETRYING, "class_1_2"); err != nil {
		t.Fatalf("class_1_2 transition failed: %v", err)
	}
	if m.CurrentState() != types.StateRETRYING {
		t.Errorf("expected RETRYING, got %s", m.CurrentState())
	}
}

func TestFailureRouting_Class2(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	if err := m.Transition(types.StateFIX_TASK_CREATED, "class_2"); err != nil {
		t.Fatalf("class_2 transition failed: %v", err)
	}
	if m.CurrentState() != types.StateFIX_TASK_CREATED {
		t.Errorf("expected FIX_TASK_CREATED, got %s", m.CurrentState())
	}
}

func TestFailureRouting_Class3(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	if err := m.Transition(types.StateBLOCKED, "class_3"); err != nil {
		t.Fatalf("class_3 transition failed: %v", err)
	}
	if m.CurrentState() != types.StateBLOCKED {
		t.Errorf("expected BLOCKED, got %s", m.CurrentState())
	}
}

func TestFailureRouting_Class4_5(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	if err := m.Transition(types.StateREPLAN_REQUIRED, "class_4_5"); err != nil {
		t.Fatalf("class_4_5 transition failed: %v", err)
	}
	if m.CurrentState() != types.StateREPLAN_REQUIRED {
		t.Errorf("expected REPLAN_REQUIRED, got %s", m.CurrentState())
	}
}

func TestFailureRouting_Class6(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	if err := m.Transition(types.StateSPEC_REVISION_REQUIRED, "class_6"); err != nil {
		t.Fatalf("class_6 transition failed: %v", err)
	}
	if m.CurrentState() != types.StateSPEC_REVISION_REQUIRED {
		t.Errorf("expected SPEC_REVISION_REQUIRED, got %s", m.CurrentState())
	}
}

func TestFailureRouting_Class7_8(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	if err := m.Transition(types.StateHUMAN_REQUIRED, "class_7_8"); err != nil {
		t.Fatalf("class_7_8 transition failed: %v", err)
	}
	if m.CurrentState() != types.StateHUMAN_REQUIRED {
		t.Errorf("expected HUMAN_REQUIRED, got %s", m.CurrentState())
	}
}

func TestHumanApproval(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateHUMAN_REQUIRED, "class_7_8")
	if err := m.Transition(types.StateRUNNING, "human_approved"); err != nil {
		t.Fatalf("human_approved transition failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestHumanBlocked(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateHUMAN_REQUIRED, "class_7_8")
	if err := m.Transition(types.StateBLOCKED, "human_blocked"); err != nil {
		t.Fatalf("human_blocked transition failed: %v", err)
	}
	if m.CurrentState() != types.StateBLOCKED {
		t.Errorf("expected BLOCKED, got %s", m.CurrentState())
	}
}

func TestRetrySuccess(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateRETRYING, "class_1_2")
	if err := m.Transition(types.StateRUNNING, "retry_success"); err != nil {
		t.Fatalf("retry_success transition failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestRetryExhausted(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateRETRYING, "class_1_2")
	if err := m.Transition(types.StateBLOCKED, "retry_exhausted"); err != nil {
		t.Fatalf("retry_exhausted transition failed: %v", err)
	}
	if m.CurrentState() != types.StateBLOCKED {
		t.Errorf("expected BLOCKED, got %s", m.CurrentState())
	}
}

func TestFixComplete(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateFIX_TASK_CREATED, "class_2")
	if err := m.Transition(types.StateRUNNING, "fix_complete"); err != nil {
		t.Fatalf("fix_complete transition failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestReplanReady(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateREPLAN_REQUIRED, "class_4_5")
	if err := m.Transition(types.StateHUMAN_REQUIRED, "replan_ready"); err != nil {
		t.Fatalf("replan_ready transition failed: %v", err)
	}
	if m.CurrentState() != types.StateHUMAN_REQUIRED {
		t.Errorf("expected HUMAN_REQUIRED, got %s", m.CurrentState())
	}
}

func TestSpecReviseReady(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateSPEC_REVISION_REQUIRED, "class_6")
	if err := m.Transition(types.StateHUMAN_REQUIRED, "spec_revise_ready"); err != nil {
		t.Fatalf("spec_revise_ready transition failed: %v", err)
	}
	if m.CurrentState() != types.StateHUMAN_REQUIRED {
		t.Errorf("expected HUMAN_REQUIRED, got %s", m.CurrentState())
	}
}

func TestUnblocked(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateBLOCKED, "class_3")
	if err := m.Transition(types.StateRUNNING, "unblocked"); err != nil {
		t.Fatalf("unblocked transition failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestRecoveredRestart(t *testing.T) {
	m := newTestMachine()
	m.Start()
	m.Stop()
	if err := m.Transition(types.StateIDLE, "session_start"); err != nil {
		t.Fatalf("session_start transition failed: %v", err)
	}
	if m.CurrentState() != types.StateIDLE {
		t.Errorf("expected IDLE, got %s", m.CurrentState())
	}
}

func TestInvalidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(m *Machine)
		to      types.State
		trigger string
	}{
		{
			name:    "start_twice",
			setup:   func(m *Machine) { m.Start() },
			to:      types.StateRUNNING,
			trigger: "start",
		},
		{
			name:    "stop_from_idle",
			setup:   func(m *Machine) {},
			to:      types.StateRECOVERED,
			trigger: "all_done",
		},
		{
			name:    "direct_to_blocked_from_idle",
			setup:   func(m *Machine) {},
			to:      types.StateBLOCKED,
			trigger: "unblocked",
		},
		{
			name:    "fail_without_running",
			setup:   func(m *Machine) {},
			to:      types.StateFAILED_CLASSIFIED,
			trigger: "task_failed",
		},
		{
			name:    "abort_terminal",
			setup:   func(m *Machine) { m.Start() },
			to:      types.StateABORTED,
			trigger: "abort",
		},
		{
			name:    "recovered_has_no_outgoing",
			setup:   func(m *Machine) { m.Start(); m.Stop() },
			to:      types.StateRUNNING,
			trigger: "start",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestMachine()
			tt.setup(m)
			if m.CanTransition(tt.to, tt.trigger) {
				t.Error("CanTransition returned true, expected false")
			}
			if err := m.Transition(tt.to, tt.trigger); err == nil {
				t.Error("Transition succeeded, expected error")
			}
		})
	}
}

func TestConcurrentTransitions(t *testing.T) {
	m := newTestMachine()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Only one Start() should succeed; the rest must not panic.
			m.Start()
		}()
	}
	wg.Wait()
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestCanTransition(t *testing.T) {
	m := newTestMachine()
	if !m.CanTransition(types.StateRUNNING, "start") {
		t.Error("expected CanTransition IDLE->RUNNING to be true")
	}
	if m.CanTransition(types.StateRUNNING, "start") {
		m.Start()
	}
	if m.CanTransition(types.StateRECOVERED, "all_done") {
		m.Stop()
	}
	if !m.CanTransition(types.StateIDLE, "session_start") {
		t.Error("expected CanTransition RECOVERED->IDLE to be true")
	}
}

func TestCurrentStateConcurrentSafe(t *testing.T) {
	m := newTestMachine()
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = m.CurrentState()
		}()
	}
	wg.Wait()
}

func TestTransitionLogsEvent(t *testing.T) {
	logger := &testEventLogger{}
	m := NewMachine(logger)

	if err := m.Start(); err != nil {
		t.Fatalf("Start() failed: %v", err)
	}
	if len(logger.entries) != 1 {
		t.Fatalf("expected 1 event entry, got %d", len(logger.entries))
	}

	entry := logger.entries[0]
	if entry.EventType != types.EventStateTransition {
		t.Errorf("expected EventStateTransition, got %s", entry.EventType)
	}
	if entry.EventID == "" {
		t.Error("expected non-empty EventID")
	}
	if entry.Timestamp.IsZero() {
		t.Error("expected non-zero Timestamp")
	}

	var payload struct {
		From    string `json:"from"`
		To      string `json:"to"`
		Trigger string `json:"trigger"`
	}
	if err := json.Unmarshal(entry.Payload, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if payload.From != "IDLE" {
		t.Errorf("expected from=IDLE, got %q", payload.From)
	}
	if payload.To != "RUNNING" {
		t.Errorf("expected to=RUNNING, got %q", payload.To)
	}
	if payload.Trigger != "start" {
		t.Errorf("expected trigger=start, got %q", payload.Trigger)
	}
}

// --- Replay tests ---

func TestReplay_StateTransition(t *testing.T) {
	m := NewMachine(nil)
	payload, _ := json.Marshal(map[string]string{"from": "IDLE", "to": "RUNNING", "trigger": "start"})
	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventStateTransition, Payload: payload},
	}
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestReplay_MultipleEvents(t *testing.T) {
	m := NewMachine(nil)
	payload1, _ := json.Marshal(map[string]string{"from": "IDLE", "to": "RUNNING", "trigger": "start"})
	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventStateTransition, Payload: payload1},
		{EventID: "e2", EventType: types.EventAllDone, Payload: json.RawMessage(`{}`)},
	}
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateRECOVERED {
		t.Errorf("expected RECOVERED, got %s", m.CurrentState())
	}
}

func TestReplay_EmptyEvents(t *testing.T) {
	m := NewMachine(nil)
	if err := m.Replay(nil); err != nil {
		t.Fatalf("Replay of nil events failed: %v", err)
	}
	if m.CurrentState() != types.StateIDLE {
		t.Errorf("expected IDLE, got %s", m.CurrentState())
	}
	if err := m.Replay([]types.EventLogEntry{}); err != nil {
		t.Fatalf("Replay of empty events failed: %v", err)
	}
	if m.CurrentState() != types.StateIDLE {
		t.Errorf("expected IDLE, got %s", m.CurrentState())
	}
}

func TestReplay_DecisionResponded_Approved(t *testing.T) {
	m := NewMachine(nil)
	payload, _ := json.Marshal(map[string]string{"outcome": "approved", "card_id": "card-1"})
	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventDecisionResponded, Payload: payload},
	}
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
}

func TestReplay_DecisionResponded_Blocked(t *testing.T) {
	m := NewMachine(nil)
	payload, _ := json.Marshal(map[string]string{"outcome": "blocked", "card_id": "card-1"})
	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventDecisionResponded, Payload: payload},
	}
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateBLOCKED {
		t.Errorf("expected BLOCKED, got %s", m.CurrentState())
	}
}

func TestReplay_RecoveryAction(t *testing.T) {
	m := NewMachine(nil)
	payload, _ := json.Marshal(map[string]string{"to_state": "RETRYING", "action": "retry"})
	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventRecoveryAction, Payload: payload},
	}
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateRETRYING {
		t.Errorf("expected RETRYING, got %s", m.CurrentState())
	}
}

func TestReplay_UnknownEventType(t *testing.T) {
	m := NewMachine(nil)
	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventType("unknown_type"), Payload: json.RawMessage(`{}`)},
	}
	if err := m.Replay(events); err == nil {
		t.Error("expected error for unknown event type, got nil")
	}
}

func TestReplay_TaskEventsIdempotent(t *testing.T) {
	m := NewMachine(nil)
	// Task events should not change state — they are acknowledged only.
	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventTaskDispatched, Payload: json.RawMessage(`{"task_id":"T1"}`)},
		{EventID: "e2", EventType: types.EventTaskCompleted, Payload: json.RawMessage(`{"task_id":"T1"}`)},
		{EventID: "e3", EventType: types.EventTaskFailed, Payload: json.RawMessage(`{"task_id":"T1"}`)},
		{EventID: "e4", EventType: types.EventFailureClassified, Payload: json.RawMessage(`{}`)},
	}
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateIDLE {
		t.Errorf("expected IDLE, got %s", m.CurrentState())
	}
}

// --- CompleteTaskAndAdvance tests ---

func TestCompleteTaskAndAdvance_Success(t *testing.T) {
	m := NewMachine(nil)
	m.Start() // IDLE → RUNNING

	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "do thing", Status: types.TaskPending},
			{ID: "T2", Intent: "do next", Status: types.TaskPending},
		},
		Edges: []types.Edge{
			{From: "T1", To: "T2", Type: "blocks"},
		},
	}
	result, err := m.CompleteTaskAndAdvance("T1", json.RawMessage(`{"status":"ok"}`), dag)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionDISPATCH_TASK {
		t.Errorf("expected DISPATCH_TASK, got %s", result.NextAction)
	}
	if result.NextTask == nil {
		t.Fatal("expected NextTask, got nil")
	}
	if result.NextTask.ID != "T2" {
		t.Errorf("expected NextTask T2, got %s", result.NextTask.ID)
	}
	if result.NewState != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_LastTask(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "only task", Status: types.TaskPending},
		},
	}
	result, err := m.CompleteTaskAndAdvance("T1", json.RawMessage(`{"status":"ok"}`), dag)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionRUN_VERIFICATION {
		t.Errorf("expected RUN_VERIFICATION, got %s", result.NextAction)
	}
}

func TestCompleteTaskAndAdvance_NilDAG(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1", json.RawMessage(`{"status":"ok"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionRUN_VERIFICATION {
		t.Errorf("expected RUN_VERIFICATION, got %s", result.NextAction)
	}
}

func TestCompleteTaskAndAdvance_NotRunning(t *testing.T) {
	m := NewMachine(nil)
	// Machine is IDLE — not running.
	_, err := m.CompleteTaskAndAdvance("T1", json.RawMessage(`{"status":"ok"}`), nil)
	if err == nil {
		t.Error("expected error for non-RUNNING state, got nil")
	}
}

func TestCompleteTaskAndAdvance_FailureTransient(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"connection refused"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionRETRY_TASK {
		t.Errorf("expected RETRY_TASK, got %s", result.NextAction)
	}
	if result.FailureClass == nil {
		t.Fatal("expected FailureClass, got nil")
	}
	if *result.FailureClass != types.FailureTransient {
		t.Errorf("expected TRANSIENT, got %s", *result.FailureClass)
	}
	if result.NewState != types.StateRETRYING {
		t.Errorf("expected RETRYING, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_FailureDeterministic(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"build fail: type error"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionCREATE_FIX_TASK {
		t.Errorf("expected CREATE_FIX_TASK, got %s", result.NextAction)
	}
	if result.FailureClass == nil {
		t.Fatal("expected FailureClass, got nil")
	}
	if *result.FailureClass != types.FailureDeterministic {
		t.Errorf("expected DETERMINISTIC_CODE, got %s", *result.FailureClass)
	}
	if result.NewState != types.StateFIX_TASK_CREATED {
		t.Errorf("expected FIX_TASK_CREATED, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_FailureHighRisk(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"migration irreversible"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionHUMAN_REQUIRED {
		t.Errorf("expected HUMAN_REQUIRED, got %s", result.NextAction)
	}
	if result.FailureClass == nil {
		t.Fatal("expected FailureClass, got nil")
	}
	if *result.FailureClass != types.FailureHighRiskIrreversible {
		t.Errorf("expected HIGH_RISK_IRREVERSIBLE, got %s", *result.FailureClass)
	}
	if result.NewState != types.StateHUMAN_REQUIRED {
		t.Errorf("expected HUMAN_REQUIRED, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_FailureMemoryCorruption(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"state file mismatch: corrupt"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionMEMORY_CORRUPTED {
		t.Errorf("expected MEMORY_CORRUPTED, got %s", result.NextAction)
	}
	if *result.FailureClass != types.FailureMemoryCorruption {
		t.Errorf("expected MEMORY_CORRUPTION, got %s", *result.FailureClass)
	}
	if result.NewState != types.StateHUMAN_REQUIRED {
		t.Errorf("expected HUMAN_REQUIRED, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_FailureSpecContradiction(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"contradictory requirement cannot proceed"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionSPEC_REVISION_REQUIRED {
		t.Errorf("expected SPEC_REVISION_REQUIRED, got %s", result.NextAction)
	}
	if *result.FailureClass != types.FailureSpecContradiction {
		t.Errorf("expected SPEC_CONTRADICTION, got %s", *result.FailureClass)
	}
	if result.NewState != types.StateSPEC_REVISION_REQUIRED {
		t.Errorf("expected SPEC_REVISION_REQUIRED, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_FailurePlanStructural(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"missing prerequisite: interface mismatch"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionREPLAN_REQUIRED {
		t.Errorf("expected REPLAN_REQUIRED, got %s", result.NextAction)
	}
	if *result.FailureClass != types.FailurePlanStructural {
		t.Errorf("expected PLAN_STRUCTURAL, got %s", *result.FailureClass)
	}
	if result.NewState != types.StateREPLAN_REQUIRED {
		t.Errorf("expected REPLAN_REQUIRED, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_FailureTaskDefinition(t *testing.T) {
	m := NewMachine(nil)
	m.Start()

	result, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"vague task: missing context"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if result.NextAction != types.ActionBLOCKED {
		t.Errorf("expected BLOCKED, got %s", result.NextAction)
	}
	if *result.FailureClass != types.FailureTaskDefinition {
		t.Errorf("expected TASK_DEFINITION, got %s", *result.FailureClass)
	}
	if result.NewState != types.StateBLOCKED {
		t.Errorf("expected BLOCKED, got %s", result.NewState)
	}
}

func TestCompleteTaskAndAdvance_EventLogging(t *testing.T) {
	logger := &testEventLogger{}
	m := NewMachine(logger)
	m.Start()

	_, err := m.CompleteTaskAndAdvance("T1", json.RawMessage(`{"status":"ok"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if len(logger.entries) == 0 {
		t.Fatal("expected event log entries, got none")
	}
	// Last entry should be the task completed event.
	last := logger.entries[len(logger.entries)-1]
	if last.EventType != types.EventTaskCompleted {
		t.Errorf("expected EventTaskCompleted, got %s", last.EventType)
	}
}

func TestCompleteTaskAndAdvance_FailureEventLogging(t *testing.T) {
	logger := &testEventLogger{}
	m := NewMachine(logger)
	m.Start()

	_, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"timeout: connection refused"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}
	if len(logger.entries) == 0 {
		t.Fatal("expected event log entries, got none")
	}
	// Check that we logged the failure and classification.
	hasFailed := false
	hasClassified := false
	for _, e := range logger.entries {
		if e.EventType == types.EventTaskFailed {
			hasFailed = true
		}
		if e.EventType == types.EventFailureClassified {
			hasClassified = true
		}
	}
	if !hasFailed {
		t.Error("expected EventTaskFailed entry in log")
	}
	if !hasClassified {
		t.Error("expected EventFailureClassified entry in log")
	}
}

func TestNilEventLoggerDoesNotCrash(t *testing.T) {
	m := NewMachine(nil)
	if err := m.Start(); err != nil {
		t.Fatalf("Start() failed: %v", err)
	}
	if m.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING, got %s", m.CurrentState())
	}
	// A second transition should also work without a logger
	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() failed: %v", err)
	}
	if m.CurrentState() != types.StateRECOVERED {
		t.Errorf("expected RECOVERED, got %s", m.CurrentState())
	}
}

// --- Fix #3 Acceptance Tests (Two-Step Failure Transition + Replay) ---

func TestHandleTaskFailure_LogsTwoStateTransitions(t *testing.T) {
	logger := &testEventLogger{}
	m := NewMachine(logger)
	m.Start()

	_, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"connection refused"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}

	// Count EventStateTransition entries — should be at least 2 (RUNNING->FAILED_CLASSIFIED and FAILED_CLASSIFIED->RETRYING)
	// plus the initial Start() transition (IDLE->RUNNING)
	transitionCount := 0
	for _, e := range logger.entries {
		if e.EventType == types.EventStateTransition {
			transitionCount++
		}
	}
	if transitionCount < 3 {
		t.Errorf("expected at least 3 state transitions (1 from Start + 2 from failure), got %d", transitionCount)
	}
}

func TestReplay_FailureStateReconstructed(t *testing.T) {
	// Build a failure path via event log entries and replay it.
	startPayload, _ := json.Marshal(map[string]string{"from": "IDLE", "to": "RUNNING", "trigger": "start"})
	failEntryPayload, _ := json.Marshal(map[string]string{"from": "RUNNING", "to": "FAILED_CLASSIFIED", "trigger": "task_failed"})
	routePayload, _ := json.Marshal(map[string]string{"from": "FAILED_CLASSIFIED", "to": "HUMAN_REQUIRED", "trigger": "class_7_8"})

	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventStateTransition, Payload: startPayload},
		{EventID: "e2", EventType: types.EventTaskFailed, Payload: json.RawMessage(`{"task_id":"T1","evidence":"corruption detected"}`)},
		{EventID: "e3", EventType: types.EventFailureClassified, Payload: json.RawMessage(`{"class":"MEMORY_CORRUPTION"}`)},
		{EventID: "e4", EventType: types.EventStateTransition, Payload: failEntryPayload},
		{EventID: "e5", EventType: types.EventStateTransition, Payload: routePayload},
	}

	m := NewMachine(nil)
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateHUMAN_REQUIRED {
		t.Errorf("expected HUMAN_REQUIRED, got %s", m.CurrentState())
	}
}

func TestReplayFullCycle_FaultInjection(t *testing.T) {
	// Simulate a full cycle with a failure injected mid-stream.
	startPayload, _ := json.Marshal(map[string]string{"from": "IDLE", "to": "RUNNING", "trigger": "start"})
	failEntryPayload, _ := json.Marshal(map[string]string{"from": "RUNNING", "to": "FAILED_CLASSIFIED", "trigger": "task_failed"})
	retryPayload, _ := json.Marshal(map[string]string{"from": "FAILED_CLASSIFIED", "to": "RETRYING", "trigger": "class_1_2"})
	recoverPayload, _ := json.Marshal(map[string]string{"from": "RETRYING", "to": "RUNNING", "trigger": "retry_success"})
	donePayload, _ := json.Marshal(map[string]string{"from": "RUNNING", "to": "RECOVERED", "trigger": "all_done"})

	events := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventStateTransition, Payload: startPayload},
		{EventID: "e2", EventType: types.EventStateTransition, Payload: failEntryPayload},
		{EventID: "e3", EventType: types.EventStateTransition, Payload: retryPayload},
		{EventID: "e4", EventType: types.EventStateTransition, Payload: recoverPayload},
		{EventID: "e5", EventType: types.EventStateTransition, Payload: donePayload},
	}

	m := NewMachine(nil)
	if err := m.Replay(events); err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if m.CurrentState() != types.StateRECOVERED {
		t.Errorf("expected RECOVERED, got %s", m.CurrentState())
	}
}

func TestHandleTaskFailure_InvalidClass_DefaultsToClass1_2(t *testing.T) {
	// All failure classes mapped in triggerMap fall through to a valid trigger.
	// If somehow an unknown class slips through, trigger defaults to "class_1_2".
	logger := &testEventLogger{}
	m := NewMachine(logger)
	m.Start()

	_, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"unknown error pattern"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}

	// Unknown errors classify as FailureTransient (class_1_2) as per the default case in ClassifyFailure.
	if m.CurrentState() != types.StateRETRYING {
		t.Errorf("expected RETRYING, got %s", m.CurrentState())
	}

	// Verify both EventStateTransition entries exist with correct triggers.
	hasTaskFailed := false
	hasClass1_2 := false
	for _, e := range logger.entries {
		if e.EventType != types.EventStateTransition {
			continue
		}
		var p struct {
			Trigger string `json:"trigger"`
		}
		json.Unmarshal(e.Payload, &p)
		if p.Trigger == "task_failed" {
			hasTaskFailed = true
		}
		if p.Trigger == "class_1_2" {
			hasClass1_2 = true
		}
	}
	if !hasTaskFailed {
		t.Error("expected 'task_failed' trigger in state transition events")
	}
	if !hasClass1_2 {
		t.Error("expected 'class_1_2' trigger in state transition events")
	}
}

// --- FAILED_CLASSIFIED semantics tests ---

func TestFAILED_CLASSIFIED_AllSevenOutboundTransitions(t *testing.T) {
	tests := []struct {
		failureClass types.FailureClass
		trigger      string
		targetState  types.State
	}{
		{types.FailureTransient, "class_1_2", types.StateRETRYING},
		{types.FailureDeterministic, "class_2", types.StateFIX_TASK_CREATED},
		{types.FailureTaskDefinition, "class_3", types.StateBLOCKED},
		{types.FailurePlanStructural, "class_4_5", types.StateREPLAN_REQUIRED},
		{types.FailureSpecContradiction, "class_6", types.StateSPEC_REVISION_REQUIRED},
		{types.FailureVerificationGap, "class_2", types.StateFIX_TASK_CREATED},
		{types.FailureMemoryCorruption, "class_7_8", types.StateHUMAN_REQUIRED},
		{types.FailureHighRiskIrreversible, "class_7_8", types.StateHUMAN_REQUIRED},
	}
	for _, tc := range tests {
		t.Run(tc.failureClass.String(), func(t *testing.T) {
			if !IsValidTransition(types.StateFAILED_CLASSIFIED, tc.targetState, tc.trigger) {
				t.Errorf("FAILED_CLASSIFIED --[%s]--> %s should be valid", tc.trigger, tc.targetState)
			}
		})
	}
	if !IsValidTransition(types.StateFAILED_CLASSIFIED, types.StateABORTED, "unrecoverable") {
		t.Error("FAILED_CLASSIFIED --[unrecoverable]--> ABORTED should be valid")
	}
}

func TestFAILED_CLASSIFIED_NoDirectRunningToRecovery(t *testing.T) {
	if IsValidTransition(types.StateRUNNING, types.StateRETRYING, "class_1_2") {
		t.Error("RUNNING --[class_1_2]--> RETRYING should NOT be valid (must route through FAILED_CLASSIFIED)")
	}
	if IsValidTransition(types.StateRUNNING, types.StateHUMAN_REQUIRED, "class_7_8") {
		t.Error("RUNNING --[class_7_8]--> HUMAN_REQUIRED should NOT be valid (must route through FAILED_CLASSIFIED)")
	}
	if IsValidTransition(types.StateRUNNING, types.StateBLOCKED, "class_3") {
		t.Error("RUNNING --[class_3]--> BLOCKED should NOT be valid (must route through FAILED_CLASSIFIED)")
	}
}

func TestFAILED_CLASSIFIED_UnrecoverableTriggerValid(t *testing.T) {
	if !IsValidTransition(types.StateFAILED_CLASSIFIED, types.StateABORTED, "unrecoverable") {
		t.Error("FAILED_CLASSIFIED --[unrecoverable]--> ABORTED should be valid")
	}
	if !IsValidTransition(types.StateBLOCKED, types.StateABORTED, "unrecoverable") {
		t.Error("BLOCKED --[unrecoverable]--> ABORTED should be valid")
	}
}

func TestCompleteTaskAndAdvance_RedactsFailureClassificationSecrets(t *testing.T) {
	logger := &testEventLogger{}
	m := NewMachine(logger)
	if err := m.Start(); err != nil {
		t.Fatalf("Start() failed: %v", err)
	}

	_, err := m.CompleteTaskAndAdvance("T-secret",
		json.RawMessage(`{"status":"failed","error":"verification fail password=supersecret token=abc123 api_key=sk-live-secret"}`), nil)
	if err != nil {
		t.Fatalf("CompleteTaskAndAdvance failed: %v", err)
	}

	for _, entry := range logger.entries {
		payload := string(entry.Payload)
		for _, secret := range []string{"supersecret", "abc123", "sk-live-secret"} {
			if containsAny(payload, secret) {
				t.Fatalf("%s payload leaked secret %q: %s", entry.EventType, secret, payload)
			}
		}
	}
}
