package verify

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
)

func TestMemoryChecksDirect_EventLogIntegrityReplayProjectionAndRestart(t *testing.T) {
	dir := t.TempDir()
	afDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(afDir, 0755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(afDir, "event.log")
	log, err := memory.NewEventLog(logPath)
	if err != nil {
		t.Fatalf("NewEventLog: %v", err)
	}
	payload, _ := json.Marshal(map[string]string{"to": types.StateRUNNING.String()})
	if err := log.Append(types.EventLogEntry{EventID: "evt-1", EventType: types.EventStateTransition, Timestamp: time.Now(), Payload: payload}); err != nil {
		t.Fatalf("append event: %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	projection := memory.NewStateProjection(filepath.Join(afDir, "state.json"), logPath)
	if err := projection.Save(types.StateRUNNING); err != nil {
		t.Fatalf("save projection: %v", err)
	}

	for _, check := range []struct {
		name string
		hb   types.HardBlock
	}{
		{"integrity", CheckEventLogIntegrity(dir)},
		{"replay", CheckEventLogReplay(dir)},
		{"projection", CheckProjectionConsistency(dir)},
		{"restart", CheckRestartRecovery(dir)},
	} {
		if !check.hb.Passed || !strings.HasPrefix(check.hb.Evidence, "VERIFIED") {
			t.Fatalf("%s check = passed %v evidence %q, want VERIFIED pass", check.name, check.hb.Passed, check.hb.Evidence)
		}
	}
}

func TestMemoryChecksDirect_MissingAndCorruptLogsDoNotPass(t *testing.T) {
	missing := t.TempDir()
	if hb := CheckEventLogReplay(missing); hb.Passed || !strings.HasPrefix(hb.Evidence, "NOT_VERIFIED") {
		t.Fatalf("missing replay = passed %v evidence %q, want NOT_VERIFIED non-pass", hb.Passed, hb.Evidence)
	}

	corrupt := t.TempDir()
	afDir := filepath.Join(corrupt, ".autoforge")
	if err := os.MkdirAll(afDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(afDir, "event.log"), []byte("{not-json}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, hb := range []types.HardBlock{
		CheckEventLogIntegrity(corrupt),
		CheckEventLogReplay(corrupt),
		CheckProjectionConsistency(corrupt),
		CheckRestartRecovery(corrupt),
	} {
		if hb.Passed {
			t.Fatalf("corrupt check %q unexpectedly passed with evidence %q", hb.Name, hb.Evidence)
		}
	}
}

func TestDecisionContextDriftDirect_CountsDecisionCards(t *testing.T) {
	dir := t.TempDir()
	evidenceDir := filepath.Join(dir, ".autoforge", "evidence")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}
	card := types.DecisionCard{ID: "card-1", Gate: "release", Decision: "Approve / Revise / Block", CreatedAt: time.Now()}
	data, err := json.Marshal(card)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(evidenceDir, "card-1.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	hb := CheckDecisionContextDrift(dir)
	if !hb.Passed || !strings.Contains(hb.Evidence, "1 decision card") {
		t.Fatalf("drift check = passed %v evidence %q, want one-card VERIFIED pass", hb.Passed, hb.Evidence)
	}
}
