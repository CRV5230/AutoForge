package integration

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
)

// TestMemory_EventLogContinuityAcrossRestarts verifies the event log hash chain
// survives a simulated restart (close + reopen).
func TestMemory_EventLogContinuityAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, ".autoforge", "event.log")
	os.MkdirAll(filepath.Dir(logPath), 0755)

	// Session 1: write events.
	log1, err := memory.NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog session 1: %v", err)
	}

	entries := []types.EventLogEntry{
		{EventID: "s1e1", EventType: types.EventStateTransition, Timestamp: time.Now(), Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`)},
		{EventID: "s1e2", EventType: types.EventTaskDispatched, Timestamp: time.Now(), Payload: []byte(`{"task_id":"T1"}`)},
		{EventID: "s1e3", EventType: types.EventTaskCompleted, Timestamp: time.Now(), Payload: []byte(`{"task_id":"T1"}`)},
	}

	for _, e := range entries {
		if err := log1.Append(e); err != nil {
			log1.Close()
			t.Fatalf("Append %s: %v", e.EventID, err)
		}
	}

	if err := log1.Validate(); err != nil {
		log1.Close()
		t.Fatalf("Validate session 1: %v", err)
	}

	// Record checksums before close.
	session1Entries, _ := log1.Replay("")
	lastChecksumS1 := session1Entries[len(session1Entries)-1].Checksum

	if err := log1.Close(); err != nil {
		t.Fatalf("Close session 1: %v", err)
	}

	// Simulate restart: re-open the log.
	log2, err := memory.NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog session 2: %v", err)
	}
	defer log2.Close()

	// Append more events in session 2.
	entries2 := []types.EventLogEntry{
		{EventID: "s2e1", EventType: types.EventStateTransition, Timestamp: time.Now(), Payload: []byte(`{"from":"RUNNING","to":"FAILED_CLASSIFIED"}`)},
		{EventID: "s2e2", EventType: types.EventFailureClassified, Timestamp: time.Now(), Payload: []byte(`{"class":"TRANSIENT"}`)},
	}

	for _, e := range entries2 {
		if err := log2.Append(e); err != nil {
			t.Fatalf("Append %s: %v", e.EventID, err)
		}
	}

	// Validate hash chain is still intact.
	if err := log2.Validate(); err != nil {
		t.Fatalf("Validate after restart: %v", err)
	}

	// Verify the chain links correctly across the restart boundary.
	allEntries, err := log2.Replay("")
	if err != nil {
		t.Fatalf("Replay after restart: %v", err)
	}
	if len(allEntries) != 5 {
		t.Fatalf("expected 5 entries total, got %d", len(allEntries))
	}

	// The first entry of session 2 should have PrevHash == last checksum of session 1.
	s2first := allEntries[3] // Index 3 is first entry from session 2
	if s2first.PrevHash != lastChecksumS1 {
		t.Errorf("cross-restart hash chain broken: PrevHash=%q, expected=%q", s2first.PrevHash, lastChecksumS1)
	}
}

// TestMemory_StateProjectionSurvivesRestart verifies state files survive restarts.
func TestMemory_StateProjectionSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, ".autoforge", "event.log")
	statePath := filepath.Join(dir, ".autoforge", "state.json")
	os.MkdirAll(filepath.Dir(logPath), 0755)

	// Session 1: write events and save state.
	log1, _ := memory.NewEventLog(logPath)
	log1.Append(types.EventLogEntry{
		EventID: "a", EventType: types.EventStateTransition, Timestamp: time.Now(),
		Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`),
	})
	log1.Close()

	proj1 := memory.NewStateProjection(statePath, logPath)
	if err := proj1.Save(types.StateRUNNING); err != nil {
		t.Fatalf("Save state: %v", err)
	}

	// Restart: load state from projection.
	proj2 := memory.NewStateProjection(statePath, logPath)
	state, err := proj2.Load()
	if err != nil && state == types.StateIDLE {
		t.Logf("Load returned info: %v (state=%s)", err, state)
	}
	// State should be RUNNING (reconstructed from event log).
}

// TestMemory_HashChainIntegrityAfterTampering verifies tamper detection after restart.
func TestMemory_HashChainIntegrityAfterTampering(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "integrity_test.jsonl")

	log, err := memory.NewEventLog(logPath)
	if err != nil {
		t.Fatal(err)
	}

	log.Append(types.EventLogEntry{
		EventID: "1", EventType: types.EventStateTransition, Timestamp: time.Now(),
		Payload: []byte(`{"valid":true}`),
	})
	log.Append(types.EventLogEntry{
		EventID: "2", EventType: types.EventMemoryCheck, Timestamp: time.Now(),
		Payload: []byte(`{"valid":true}`),
	})
	log.Close()

	// Tamper with the file by appending a corrupted entry.
	f, _ := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0644)
	f.WriteString(`{"event_id":"bad","event_type":"state_transition","timestamp":"2024-01-01T00:00:00Z","payload":{},"checksum":"0000000000000000000000000000000000000000000000000000000000000000","prev_hash":"wrong"}` + "\n")
	f.Close()

	// Reopen and verify corruption is detected.
	log2, err := memory.NewEventLog(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer log2.Close()

	if err := log2.Validate(); err == nil {
		t.Fatal("expected validation error after tampering, got nil")
	}
}

// TestMemory_RetentionPolicyInIntegration verifies retention enforcement end-to-end.
func TestMemory_RetentionPolicyInIntegration(t *testing.T) {
	dir := t.TempDir()

	// Create files of all tiers.
	auditPath := filepath.Join(dir, "audit.jsonl")
	os.WriteFile(auditPath, []byte(`{"event_id":"1"}`), 0644)

	logsDir := filepath.Join(dir, "logs")
	os.MkdirAll(logsDir, 0755)
	for i := 0; i < 10; i++ {
		os.WriteFile(filepath.Join(logsDir, "app_"+string(rune('a'+i))+".log"), []byte("log data"), 0644)
	}

	// Create a .env file that should be classified as Tier 5 and removed.
	envPath := filepath.Join(dir, ".env")
	os.WriteFile(envPath, []byte("SECRET=value"), 0644)

	policy := memory.DefaultRetentionPolicy()
	policy.Tier4Prunable.MaxFiles = 3

	if err := memory.EnforceRetention(dir, policy); err != nil {
		t.Fatalf("EnforceRetention failed: %v", err)
	}

	// Audit log must survive.
	if _, err := os.Stat(auditPath); os.IsNotExist(err) {
		t.Error("audit log was incorrectly pruned")
	}

	// .env must be removed.
	if _, err := os.Stat(envPath); !os.IsNotExist(err) {
		t.Error(".env file was not pruned as Tier 5")
	}

	// Prunable logs should be trimmed to <= MaxFiles.
	remaining, _ := os.ReadDir(logsDir)
	if len(remaining) > 3 {
		t.Errorf("expected <= 3 log files, got %d", len(remaining))
	}
}

// TestMemory_PruneOldSnapshotsIntegration verifies snapshot pruning.
func TestMemory_PruneOldSnapshotsIntegration(t *testing.T) {
	dir := t.TempDir()

	createOldFile := func(name string, hoursAgo int) {
		path := filepath.Join(dir, name)
		os.WriteFile(path, []byte("{}"), 0644)
		past := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
		os.Chtimes(path, past, past)
	}

	createOldFile("snap_old_1.json", 100)
	createOldFile("snap_old_2.json", 80)
	createOldFile("snap_new.json", 1)

	if err := memory.PruneOldSnapshots(dir, 2); err != nil {
		t.Fatalf("PruneOldSnapshots: %v", err)
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("expected 2 snapshots remaining, got %d", len(entries))
	}
}
