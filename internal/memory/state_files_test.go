package memory

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestStateProjection_SaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.jsonl")
	statePath := filepath.Join(dir, "state.json")

	log, err := NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}

	// Append a few entries and a state transition so the log is not empty.
	if err := log.Append(types.EventLogEntry{
		EventID: "e1", EventType: types.EventStateTransition,
		Timestamp: time.Now(), Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`),
	}); err != nil {
		t.Fatal(err)
	}
	log.Close()

	sp := NewStateProjection(statePath, logPath)

	if err := sp.Save(types.StateRUNNING); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := sp.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != types.StateRUNNING {
		t.Errorf("Load returned %v, want RUNNING", got)
	}
}

func TestStateProjection_MissingStateFile(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.jsonl")
	statePath := filepath.Join(dir, "state.json")

	log, err := NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	if err := log.Append(types.EventLogEntry{
		EventID: "tr1", EventType: types.EventStateTransition,
		Timestamp: time.Now(), Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`),
	}); err != nil {
		t.Fatal(err)
	}
	log.Close()

	// No state file exists — Load should reconstruct from the event log.
	sp := NewStateProjection(statePath, logPath)
	got, err := sp.Load()
	if err != nil {
		t.Fatalf("Load from missing state file: %v", err)
	}
	if got != types.StateRUNNING {
		t.Errorf("got %v, want RUNNING", got)
	}
}

func TestStateProjection_CorruptedStateFile(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.jsonl")
	statePath := filepath.Join(dir, "state.json")

	log, err := NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	if err := log.Append(types.EventLogEntry{
		EventID: "tr1", EventType: types.EventStateTransition,
		Timestamp: time.Now(), Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`),
	}); err != nil {
		t.Fatal(err)
	}
	log.Close()

	// Write garbage as state file.
	if err := os.WriteFile(statePath, []byte("{not json"), 0644); err != nil {
		t.Fatal(err)
	}

	sp := NewStateProjection(statePath, logPath)
	got, err := sp.Load()
	if err != nil {
		// Reconstruction succeeded despite a note about corruption.
		t.Fatalf("Load after corruption: %v", err)
	}
	if got != types.StateRUNNING {
		t.Errorf("got %v, want RUNNING", got)
	}
}

func TestStateProjection_DetectsChecksumMismatch(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "events.jsonl")
	statePath := filepath.Join(dir, "state.json")

	log, err := NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	if err := log.Append(types.EventLogEntry{
		EventID: "tr1", EventType: types.EventStateTransition,
		Timestamp: time.Now(), Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`),
	}); err != nil {
		t.Fatal(err)
	}
	log.Close()

	sp := NewStateProjection(statePath, logPath)
	if err := sp.Save(types.StateRUNNING); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Tamper with the event log to break the hash chain.
	log2, err := NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	if err := log2.Append(types.EventLogEntry{
		EventID: "tampered", EventType: types.EventStateTransition,
		Timestamp: time.Now(), Payload: []byte(`{"from":"RUNNING","to":"ABORTED"}`),
	}); err != nil {
		t.Fatal(err)
	}
	log2.Close()

	// Now the state file's checksum doesn't match the log's last checksum.
	// Load should fall back to reconstruction (including the tampered entry).
	got, err := sp.Load()
	if err != nil {
		t.Logf("Load returned informational error (expected): %v", err)
	}
	// After replaying, the final state should be ABORTED.
	if got != types.StateABORTED {
		t.Errorf("got %v, want ABORTED", got)
	}
}

func TestStateProjection_EmptyLog(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "empty.jsonl")
	statePath := filepath.Join(dir, "state.json")

	sp := NewStateProjection(statePath, logPath)

	if err := sp.Save(types.StateIDLE); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := sp.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != types.StateIDLE {
		t.Errorf("got %v, want IDLE", got)
	}
}

func TestStateProjection_MultipleTransitions(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "multi.jsonl")
	statePath := filepath.Join(dir, "state.json")

	log, err := NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}

	transitions := []struct {
		id  string
		to  string
		exp types.State
	}{
		{"t1", "RUNNING", types.StateRUNNING},
		{"t2", "BLOCKED", types.StateBLOCKED},
		{"t3", "HUMAN_REQUIRED", types.StateHUMAN_REQUIRED},
		{"t4", "RECOVERED", types.StateRECOVERED},
		{"t5", "IDLE", types.StateIDLE},
	}

	for _, tr := range transitions {
		if err := log.Append(types.EventLogEntry{
			EventID: tr.id, EventType: types.EventStateTransition,
			Timestamp: time.Now(), Payload: []byte(`{"from":"","to":"` + tr.to + `"}`),
		}); err != nil {
			t.Fatal(err)
		}
	}
	log.Close()

	sp := NewStateProjection(statePath, logPath)

	// Without a state file, reconstruction should walk all transitions.
	got, err := sp.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != types.StateIDLE {
		t.Errorf("got %v, want IDLE", got)
	}

	// Save and verify round-trip.
	if err := sp.Save(types.StateIDLE); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err = sp.Load()
	if err != nil {
		t.Fatalf("Load after save: %v", err)
	}
	if got != types.StateIDLE {
		t.Errorf("got %v, want IDLE", got)
	}
}
