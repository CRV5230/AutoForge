package types

import (
	"encoding/json"
	"testing"
	"time"
)

func TestGateReportEnvelopeJSONContract(t *testing.T) {
	ts := time.Date(2026, 5, 14, 2, 3, 4, 0, time.UTC)
	envelope := GateReportEnvelope{
		SchemaVersion: GateReportSchemaVersion,
		ReportID:      "gate-report-001",
		RunID:         "run-123",
		MachineState:  StateRUNNING.String(),
		GateResult:    GateFAILED.String(),
		Timestamp:     ts,
		HardBlocks: []HardBlock{{
			Name:        "Test Failure",
			Passed:      false,
			Enforcement: "hard",
			Evidence:    "FAILED: go test failed",
		}},
		AdvisoryFlags: []AdvisoryFlag{{
			Name:        "Independent Review Skipped",
			Severity:    "medium",
			Description: "No external review",
		}},
		DriftDetected:       true,
		SourceEvidencePaths: []string{".autoforge/event.log", ".autoforge/evidence/task-1.md"},
		EventLogCheckpoint: &GateEventRef{
			LogPath:     ".autoforge/event.log",
			LastEventID: "event-9",
			LastHash:    "abc123",
		},
		Invocation: GateInvocation{
			Command:     "autoforge verify",
			Args:        []string{"target"},
			FlagArgs:    []string{"--dir", "/tmp/project", "--json", "--report", "/tmp/project/.autoforge/reports/verify.json"},
			CWD:         "/tmp",
			ProjectRoot: "/tmp/project",
			ReportPath:  "/tmp/project/.autoforge/reports/verify.json",
			JSONOutput:  true,
		},
		EvidenceRefs: []GateEvidenceRef{{Kind: "event_log", Path: ".autoforge/event.log"}},
	}

	data, err := json.Marshal(envelope)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal envelope map: %v", err)
	}
	for _, key := range []string{"schema_version", "report_id", "run_id", "machine_state", "gate_result", "timestamp", "hard_blocks", "advisory_flags", "drift_detected", "source_evidence_paths", "event_log_checkpoint", "invocation", "evidence_refs"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("missing JSON key %q in %s", key, string(data))
		}
	}
	if got["schema_version"] != GateReportSchemaVersion {
		t.Fatalf("schema_version = %v, want %q", got["schema_version"], GateReportSchemaVersion)
	}
	if got["gate_result"] != "FAILED" {
		t.Fatalf("gate_result = %v, want FAILED", got["gate_result"])
	}

	var roundTrip GateReportEnvelope
	if err := json.Unmarshal(data, &roundTrip); err != nil {
		t.Fatalf("round trip unmarshal: %v", err)
	}
	if roundTrip.ReportID != envelope.ReportID || !roundTrip.Timestamp.Equal(ts) {
		t.Fatalf("round trip mismatch: %#v", roundTrip)
	}
}
