package verify

import (
	"testing"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestAggregateResults_DriftDetectedRequiresActualDriftFlag(t *testing.T) {
	report := AggregateResults(
		[]types.HardBlock{{Name: "Test Failure", Passed: true}},
		[]types.AdvisoryFlag{{
			Name:        "Architecture Drift",
			Severity:    "medium",
			Description: "No drift detected — all directories follow expected layout",
		}},
	)
	if report.DriftDetected {
		t.Fatal("DriftDetected=true for non-drift architecture advisory")
	}

	report = AggregateResults(
		[]types.HardBlock{{Name: "Test Failure", Passed: true}},
		[]types.AdvisoryFlag{{
			Name:        "Spec-Plan Drift: missing criterion",
			Severity:    "high",
			Description: "Acceptance criterion is uncovered",
		}},
	)
	if !report.DriftDetected {
		t.Fatal("DriftDetected=false for actual drift advisory")
	}
}

func TestAggregateResultsGateResultContract(t *testing.T) {
	tests := []struct {
		name   string
		blocks []types.HardBlock
		flags  []types.AdvisoryFlag
		want   types.GateResult
	}{
		{
			name: "FAILED means at least one hard block failed",
			blocks: []types.HardBlock{
				{Name: "Log Integrity", Passed: true, Enforcement: "hard", Evidence: "VERIFIED"},
				{Name: "Build Failure", Passed: false, Enforcement: "hard", Evidence: "FAILED: go test failed"},
			},
			want: types.GateFAILED,
		},
		{
			name:   "NOT_VERIFIED means required proof is unavailable without hard failure",
			blocks: []types.HardBlock{{Name: "State Replay", Passed: false, Enforcement: "skip_if_missing", Evidence: "NOT_VERIFIED: no event log"}},
			want:   types.GateNOTVERIFIED,
		},
		{
			name:   "ADVISORY means hard checks passed but advisory risks exist",
			blocks: []types.HardBlock{{Name: "Log Integrity", Passed: true, Enforcement: "hard", Evidence: "VERIFIED"}},
			flags:  []types.AdvisoryFlag{{Name: "Independent Review Skipped", Severity: "medium", Description: "No review"}},
			want:   types.GateADVISORY,
		},
		{
			name:   "VERIFIED means hard checks passed and no advisory risks exist",
			blocks: []types.HardBlock{{Name: "Log Integrity", Passed: true, Enforcement: "hard", Evidence: "VERIFIED"}},
			want:   types.GateVERIFIED,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AggregateResults(tt.blocks, tt.flags)
			if got.Result != tt.want {
				t.Fatalf("Result = %s, want %s", got.Result.String(), tt.want.String())
			}
		})
	}
}
