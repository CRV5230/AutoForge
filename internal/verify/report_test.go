package verify

import (
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestBuildGateReportEnvelopeContracts(t *testing.T) {
	ts := time.Date(2026, 5, 14, 3, 4, 5, 0, time.FixedZone("test", 2*60*60))
	report := &types.GateReport{
		Result: types.GateADVISORY,
		HardBlocks: []types.HardBlock{{
			Name:        "Log Integrity",
			Passed:      true,
			Enforcement: "hard",
			Evidence:    "VERIFIED: chain valid",
		}},
		AdvisoryFlags: []types.AdvisoryFlag{{
			Name:        "Independent Review Skipped",
			Severity:    "medium",
			Description: "No external independent review has been performed",
		}},
		DriftDetected: false,
	}

	envelope, err := BuildGateReportEnvelope(report, ReportMetadata{
		ReportID:            "gate-report-test",
		RunID:               "run-1",
		MachineState:        types.StateRUNNING.String(),
		Timestamp:           ts,
		SourceEvidencePaths: []string{".autoforge/event.log"},
		EventLogCheckpoint:  &types.GateEventRef{LogPath: ".autoforge/event.log", LastEventID: "evt-1", LastHash: "hash-1"},
		Invocation:          types.GateInvocation{Command: "autoforge verify", Args: []string{"--json"}, CWD: "/tmp/project"},
		EvidenceRefs:        []types.GateEvidenceRef{{Kind: "event_log", Path: ".autoforge/event.log"}},
	})
	if err != nil {
		t.Fatalf("BuildGateReportEnvelope returned error: %v", err)
	}

	if envelope.SchemaVersion != types.GateReportSchemaVersion {
		t.Fatalf("SchemaVersion = %q", envelope.SchemaVersion)
	}
	if envelope.GateResult != "ADVISORY" {
		t.Fatalf("GateResult = %q, want ADVISORY", envelope.GateResult)
	}
	if envelope.Timestamp.Location() != time.UTC {
		t.Fatalf("Timestamp location = %v, want UTC", envelope.Timestamp.Location())
	}
	if envelope.EventLogCheckpoint == nil || envelope.EventLogCheckpoint.LastEventID != "evt-1" {
		t.Fatalf("missing event checkpoint: %#v", envelope.EventLogCheckpoint)
	}

	// Builder must protect the report contract from caller slice mutation.
	report.HardBlocks[0].Name = "mutated"
	if envelope.HardBlocks[0].Name != "Log Integrity" {
		t.Fatalf("envelope hard blocks mutated through source report")
	}
}

func TestBuildGateReportEnvelopeRequiresStableIdentityInputs(t *testing.T) {
	base := &types.GateReport{Result: types.GateVERIFIED}
	if _, err := BuildGateReportEnvelope(nil, ReportMetadata{ReportID: "r", Timestamp: time.Now()}); err == nil {
		t.Fatal("expected nil report error")
	}
	if _, err := BuildGateReportEnvelope(base, ReportMetadata{Timestamp: time.Now()}); err == nil {
		t.Fatal("expected missing report id error")
	}
	if _, err := BuildGateReportEnvelope(base, ReportMetadata{ReportID: "r"}); err == nil {
		t.Fatal("expected missing timestamp error")
	}
}

func TestBuildGateReportEnvelopeResultStates(t *testing.T) {
	tests := []types.GateResult{
		types.GateVERIFIED,
		types.GateFAILED,
		types.GateNOTVERIFIED,
		types.GateADVISORY,
		types.GateREQUIRESHUMAN,
	}
	for _, result := range tests {
		t.Run(result.String(), func(t *testing.T) {
			envelope, err := BuildGateReportEnvelope(&types.GateReport{Result: result}, ReportMetadata{
				ReportID:  "report-" + result.String(),
				Timestamp: time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC),
			})
			if err != nil {
				t.Fatalf("BuildGateReportEnvelope returned error: %v", err)
			}
			if envelope.GateResult != result.String() {
				t.Fatalf("GateResult = %q, want %q", envelope.GateResult, result.String())
			}
		})
	}
}
