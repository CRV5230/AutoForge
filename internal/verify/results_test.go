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
