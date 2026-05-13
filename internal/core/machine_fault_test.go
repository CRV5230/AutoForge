package core

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/autoforge/autoforge/pkg/types"
)

// faultEventLogger returns an error on Append, used for fault-injection testing.
type faultEventLogger struct {
	err error
}

func (l *faultEventLogger) Append(entry types.EventLogEntry) error { return l.err }
func (l *faultEventLogger) Replay(fromEventID string) ([]types.EventLogEntry, error) {
	return nil, nil
}
func (l *faultEventLogger) Validate() error { return nil }

func TestLogTaskEvent_AppendError_IsReturned(t *testing.T) {
	logger := &faultEventLogger{err: fmt.Errorf("disk full")}
	m := NewMachine(logger)
	m.Start()

	_, err := m.CompleteTaskAndAdvance("T1", json.RawMessage(`{"status":"ok"}`), nil)
	if err == nil {
		t.Fatal("expected error from logTaskEvent, got nil")
	}
	if !contains(err.Error(), "log task completed") {
		t.Errorf("expected 'log task completed' in error, got: %v", err)
	}
}

func TestLogFailureClassified_AppendError_IsReturned(t *testing.T) {
	logger := &faultEventLogger{err: fmt.Errorf("disk full")}
	m := NewMachine(logger)
	m.Start()

	_, err := m.CompleteTaskAndAdvance("T1",
		json.RawMessage(`{"status":"failed","error":"timeout: connection refused"}`), nil)
	if err == nil {
		t.Fatal("expected error from logTaskEvent/logFailureClassified, got nil")
	}
}

func TestCompleteTaskAndAdvance_LogError_Propagated(t *testing.T) {
	logger := &faultEventLogger{err: fmt.Errorf("disk full")}
	m := NewMachine(logger)
	m.Start()

	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "do thing", Status: types.TaskPending},
			{ID: "T2", Intent: "do next", Status: types.TaskPending},
		},
		Edges: []types.Edge{
			{From: "T1", To: "T2", Type: "blocks"},
		},
	}
	// First task completes and triggers a dispatch log for T2.
	_, err := m.CompleteTaskAndAdvance("T1", json.RawMessage(`{"status":"ok"}`), dag)
	if err == nil {
		t.Fatal("expected propagated log error, got nil")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
