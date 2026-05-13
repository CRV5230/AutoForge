package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

type gateTestLog struct {
	entries []types.EventLogEntry
}

func (l *gateTestLog) Append(entry types.EventLogEntry) error {
	l.entries = append(l.entries, entry)
	return nil
}
func (l *gateTestLog) Replay(fromEventID string) ([]types.EventLogEntry, error) {
	return l.entries, nil
}
func (l *gateTestLog) Validate() error { return nil }

func TestGateCmd_AppendsGateResultEvent(t *testing.T) {
	dir := t.TempDir()
	af := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(filepath.Join(af, "evidence"), 0755); err != nil {
		t.Fatal(err)
	}
	writeJSON(t, filepath.Join(af, "spec.json"), core.SpecHandoffPacket{
		Goal:               "ship",
		AcceptanceCriteria: []string{"criterion"},
	})
	writeJSON(t, filepath.Join(af, "plan.json"), types.TaskDAG{
		Tasks: []types.Task{{ID: "T1", Intent: "criterion", Status: types.TaskPending, SpecRef: "spec:criterion"}},
	})

	log := &gateTestLog{}
	rt := &Runtime{
		ProjectDir: dir,
		Machine:    core.NewMachine(log),
		EventLog:   log,
	}
	cmd := NewGateCmd(rt)
	cmd.SetOut(new(bytes.Buffer))
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE failed: %v", err)
	}

	var found bool
	for _, entry := range log.entries {
		if entry.EventType != types.EventGateResult {
			continue
		}
		found = true
		var payload struct {
			Result      string   `json:"result"`
			EvidenceDir string   `json:"evidence_dir"`
			Evidence    []string `json:"evidence"`
		}
		if err := json.Unmarshal(entry.Payload, &payload); err != nil {
			t.Fatalf("gate payload unmarshal: %v", err)
		}
		if payload.Result == "" {
			t.Fatal("gate event result is empty")
		}
		if payload.EvidenceDir != filepath.Join(af, "evidence") {
			t.Fatalf("evidence_dir = %q, want project evidence dir", payload.EvidenceDir)
		}
		if len(payload.Evidence) == 0 {
			t.Fatal("gate event should carry evidence references")
		}
	}
	if !found {
		t.Fatal("expected EventGateResult to be appended")
	}
}
