package memory

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestEventLog_AppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "events.jsonl")

	log, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	defer log.Close()

	entries := []types.EventLogEntry{
		{EventID: "1", EventType: types.EventStateTransition, Timestamp: time.Now(), Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`)},
		{EventID: "2", EventType: types.EventTaskDispatched, Timestamp: time.Now(), Payload: []byte(`{"task_id":"t1"}`)},
		{EventID: "3", EventType: types.EventTaskCompleted, Timestamp: time.Now(), Payload: []byte(`{"task_id":"t1"}`)},
	}

	for _, e := range entries {
		if err := log.Append(e); err != nil {
			t.Fatalf("Append(%s): %v", e.EventID, err)
		}
	}

	// Replay all entries.
	got, err := log.Replay("")
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3", len(got))
	}

	// Verify payloads and order are preserved.
	for i, e := range entries {
		if got[i].EventID != e.EventID {
			t.Errorf("entry %d: EventID = %q, want %q", i, got[i].EventID, e.EventID)
		}
		if got[i].EventType != e.EventType {
			t.Errorf("entry %d: EventType = %q, want %q", i, got[i].EventType, e.EventType)
		}
	}
}

func TestEventLog_ReplayFromEventID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "replay_from.jsonl")

	log, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	defer log.Close()

	for _, id := range []string{"a", "b", "c"} {
		if err := log.Append(types.EventLogEntry{
			EventID: id, EventType: types.EventStateTransition, Timestamp: time.Now(),
		}); err != nil {
			t.Fatal(err)
		}
	}

	got, err := log.Replay("b")
	if err != nil {
		t.Fatalf("Replay(b): %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2", len(got))
	}
	if got[0].EventID != "b" {
		t.Fatalf("first entry EventID = %q, want %q", got[0].EventID, "b")
	}
}

func TestEventLog_HashChain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chain.jsonl")

	log, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	defer log.Close()

	e1 := types.EventLogEntry{EventID: "e1", EventType: types.EventStateTransition, Timestamp: time.Now(), Payload: []byte(`{"v":1}`)}
	e2 := types.EventLogEntry{EventID: "e2", EventType: types.EventTaskDispatched, Timestamp: time.Now(), Payload: []byte(`{"v":2}`)}

	if err := log.Append(e1); err != nil {
		t.Fatal(err)
	}
	if err := log.Append(e2); err != nil {
		t.Fatal(err)
	}

	entries, err := log.Replay("")
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}

	if entries[0].PrevHash != "" {
		t.Errorf("entry[0].PrevHash = %q, want empty", entries[0].PrevHash)
	}
	if entries[0].Checksum == "" {
		t.Error("entry[0].Checksum is empty")
	}
	if entries[1].PrevHash != entries[0].Checksum {
		t.Errorf("entry[1].PrevHash = %q, want %q", entries[1].PrevHash, entries[0].Checksum)
	}
	if entries[1].Checksum == "" {
		t.Error("entry[1].Checksum is empty")
	}
}

func TestEventLog_ValidateDetectsCorruption(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "corrupt.jsonl")

	log, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}

	if err := log.Append(types.EventLogEntry{
		EventID: "1", EventType: types.EventStateTransition, Timestamp: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := log.Append(types.EventLogEntry{
		EventID: "2", EventType: types.EventMemoryCheck, Timestamp: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	// Validate before tampering.
	if err := log.Validate(); err != nil {
		t.Fatalf("Validate before corruption: %v", err)
	}
	log.Close()

	// Append a tampered line with wrong checksum.
	tampered := `{"event_id":"2","event_type":"memory_check","timestamp":"2024-01-01T00:00:00Z","payload":{},"checksum":"0000000000000000000000000000000000000000000000000000000000000000","prev_hash":"wrong"}`
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(tampered + "\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()

	log2, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog after tampering: %v", err)
	}
	defer log2.Close()

	if err := log2.Validate(); err == nil {
		t.Fatal("expected Validate to fail after tampering, got nil")
	}
}

func TestEventLog_ReplayEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.jsonl")

	log, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	defer log.Close()

	entries, err := log.Replay("")
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("got %d entries, want 0", len(entries))
	}
}

func TestEventLog_StartupRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "recovery.jsonl")

	// Write one valid entry via the real Append (so checksums are correct).
	log, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	if err := log.Append(types.EventLogEntry{
		EventID: "1", EventType: types.EventStateTransition, Timestamp: time.Now(), Payload: []byte(`{"ok":true}`),
	}); err != nil {
		t.Fatal(err)
	}
	log.Close()

	// Append an incomplete JSON line (no terminal newline).
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	corrupted := append(data, []byte(`{"event_id":"2","event_type":`)...)
	if err := os.WriteFile(path, corrupted, 0644); err != nil {
		t.Fatal(err)
	}

	// Re-open — should truncate the incomplete line.
	log2, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog after corruption: %v", err)
	}
	defer log2.Close()

	entries, err := log2.Replay("")
	if err != nil {
		t.Fatalf("Replay after recovery: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries after recovery, want 1", len(entries))
	}
	if entries[0].EventID != "1" {
		t.Errorf("entry EventID = %q, want %q", entries[0].EventID, "1")
	}

	// Validate must still pass after recovery.
	if err := log2.Validate(); err != nil {
		t.Fatalf("Validate after recovery: %v", err)
	}
}

func TestEventLog_ReplayAfterCloseReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reopen.jsonl")

	log, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	for _, id := range []string{"x", "y"} {
		if err := log.Append(types.EventLogEntry{
			EventID: id, EventType: types.EventStateTransition, Timestamp: time.Now(),
		}); err != nil {
			t.Fatal(err)
		}
	}
	log.Close()

	// Re-open and verify we can read the existing entries and append more.
	log2, err := NewEventLog(path)
	if err != nil {
		t.Fatalf("NewEventLog reopen: %v", err)
	}
	defer log2.Close()

	if err := log2.Append(types.EventLogEntry{
		EventID: "z", EventType: types.EventAllDone, Timestamp: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	entries, err := log2.Replay("")
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}
}
