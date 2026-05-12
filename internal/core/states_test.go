package core

import (
	"testing"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestTransition_ToAborted_FromBlocked(t *testing.T) {
	m := NewMachine(nil)
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateBLOCKED, "class_3")

	// BLOCKED → ABORTED via "unrecoverable" should be valid.
	if !IsValidTransition(types.StateBLOCKED, types.StateABORTED, "unrecoverable") {
		t.Error("IsValidTransition(BLOCKED, ABORTED, unrecoverable) returned false, expected true")
	}
	if err := m.Transition(types.StateABORTED, "unrecoverable"); err != nil {
		t.Fatalf("Transition(BLOCKED→ABORTED, unrecoverable) failed: %v", err)
	}
	if m.CurrentState() != types.StateABORTED {
		t.Errorf("expected ABORTED, got %s", m.CurrentState())
	}
}

func TestTransition_ToAborted_FromFailedClassified(t *testing.T) {
	m := NewMachine(nil)
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")

	// FAILED_CLASSIFIED → ABORTED via "unrecoverable" should be valid.
	if !IsValidTransition(types.StateFAILED_CLASSIFIED, types.StateABORTED, "unrecoverable") {
		t.Error("IsValidTransition(FAILED_CLASSIFIED, ABORTED, unrecoverable) returned false, expected true")
	}
	if err := m.Transition(types.StateABORTED, "unrecoverable"); err != nil {
		t.Fatalf("Transition(FAILED_CLASSIFIED→ABORTED, unrecoverable) failed: %v", err)
	}
	if m.CurrentState() != types.StateABORTED {
		t.Errorf("expected ABORTED, got %s", m.CurrentState())
	}
}

func TestTransition_AbortedIsTerminal(t *testing.T) {
	m := NewMachine(nil)
	m.Start()
	m.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	m.Transition(types.StateBLOCKED, "class_3")
	m.Transition(types.StateABORTED, "unrecoverable")

	// ABORTED is terminal — no valid outbound transitions.
	if IsValidTransition(types.StateABORTED, types.StateRUNNING, "start") {
		t.Error("expected no valid transition from ABORTED")
	}
	if IsValidTransition(types.StateABORTED, types.StateIDLE, "session_start") {
		t.Error("expected no valid transition from ABORTED")
	}
}

func TestTransition_AbortedRequiresUnrecoverableTrigger(t *testing.T) {
	// ABORTED should only be reachable with "unrecoverable" trigger.
	if IsValidTransition(types.StateBLOCKED, types.StateABORTED, "wrong_trigger") {
		t.Error("ABORTED transition with wrong trigger should not be valid")
	}
}
