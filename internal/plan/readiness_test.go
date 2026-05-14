package plan

import (
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestPlanReadinessGate_Pass(t *testing.T) {
	b := NewDAGBuilder()
	h := makeHandoff()
	h.AcceptanceCriteria = nil // coverage check passes trivially with no criteria
	dag, err := b.BuildDAG(h)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}
	report := PlanReadinessGateWithReview(dag, h, validIndependentReview())
	if report.Result.String() != "VERIFIED" {
		t.Errorf("readiness = %v, want VERIFIED. Checks:", report.Result)
		for _, c := range report.HardBlocks {
			if !c.Passed {
				t.Logf("  FAIL: %s — %s", c.Name, c.Evidence)
			}
		}
	}
}

func TestPlanReadinessGate_NoDAG(t *testing.T) {
	report := PlanReadinessGate(nil, makeHandoff())
	if report.Result.String() == "VERIFIED" {
		t.Errorf("readiness = %v with nil DAG, should not be VERIFIED", report.Result)
	}
}

func TestPlanReadinessGate_HandoffNil(t *testing.T) {
	b := NewDAGBuilder()
	dag, _ := b.BuildDAG(makeHandoff())
	report := PlanReadinessGate(dag, nil)
	// Should not panic
	if len(report.HardBlocks) == 0 {
		t.Error("expected checks even with nil handoff")
	}
}

func TestPlanReadinessGate_Fail_Coverage(t *testing.T) {
	// Manually construct a DAG where tasks don't cover the criteria.
	// (The enhanced BuildDAG creates tasks from all criteria, so coverage
	// always passes when using BuildDAG alone.)
	h := makeHandoff()
	h.AcceptanceCriteria = []string{"uncovered criterion that nothing matches"}
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "Do something unrelated", CompletionCheck: "check unrelated", RiskLevel: "low", Reversible: true},
			{ID: "T2", Intent: "Do another unrelated thing", CompletionCheck: "check another", RiskLevel: "low", Reversible: true},
		},
	}
	report := PlanReadinessGateWithReview(dag, h, validIndependentReview())
	for _, c := range report.HardBlocks {
		if c.Name == "Spec Coverage" && c.Passed {
			t.Errorf("expected Spec Coverage to fail with uncovered criteria")
		}
	}
}

func TestPlanReadinessGate_NotVerifiedWhenIndependentReviewMissing(t *testing.T) {
	b := NewDAGBuilder()
	h := makeHandoff()
	h.AcceptanceCriteria = nil
	dag, err := b.BuildDAG(h)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	report := PlanReadinessGate(dag, h)
	if report.Result != types.GateNOTVERIFIED {
		t.Fatalf("expected NOT_VERIFIED without independent review, got %s", report.Result)
	}
	found := false
	for _, hb := range report.HardBlocks {
		if hb.Name == "Independent Review" {
			found = true
			if hb.Passed {
				t.Fatal("independent review must not pass without evidence")
			}
			if !strings.HasPrefix(hb.Evidence, "NOT_VERIFIED") {
				t.Fatalf("expected NOT_VERIFIED evidence, got %q", hb.Evidence)
			}
		}
	}
	if !found {
		t.Fatal("expected Independent Review hard block")
	}
}

func TestPlanReadinessGate_PassWithValidIndependentReview(t *testing.T) {
	b := NewDAGBuilder()
	h := makeHandoff()
	h.AcceptanceCriteria = nil
	dag, err := b.BuildDAG(h)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	report := PlanReadinessGateWithReview(dag, h, validIndependentReview())
	if report.Result != types.GateVERIFIED {
		t.Fatalf("expected VERIFIED with valid independent review, got %s", report.Result)
	}
}

func TestPlanReadinessGate_NotVerifiedWithMalformedIndependentReview(t *testing.T) {
	b := NewDAGBuilder()
	h := makeHandoff()
	h.AcceptanceCriteria = nil
	dag, err := b.BuildDAG(h)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	report := PlanReadinessGateWithReview(dag, h, &IndependentReviewArtifact{Result: "pass"})
	if report.Result != types.GateNOTVERIFIED {
		t.Fatalf("expected NOT_VERIFIED for malformed review artifact, got %s", report.Result)
	}
}

func validIndependentReview() *IndependentReviewArtifact {
	return &IndependentReviewArtifact{
		Reviewer:     "external-agent",
		Source:       "code-review",
		Timestamp:    time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC),
		Result:       "pass",
		EvidencePath: ".omx/audit/review/plan.md",
	}
}

func TestPlanReadinessGate_Fail_Acyclic(t *testing.T) {
	// Manually create a DAG with a cycle
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "task1", CompletionCheck: "ok", RiskLevel: "low", Reversible: true},
			{ID: "T2", Intent: "task2", CompletionCheck: "ok", RiskLevel: "low", Reversible: true},
			{ID: "T3", Intent: "task3", CompletionCheck: "ok", RiskLevel: "low", Reversible: true},
		},
		Edges: []types.Edge{
			{From: "T1", To: "T2", Type: "blocks"},
			{From: "T2", To: "T3", Type: "blocks"},
			{From: "T3", To: "T1", Type: "blocks"}, // creates cycle
		},
	}
	report := PlanReadinessGateWithReview(dag, nil, validIndependentReview())
	for _, c := range report.HardBlocks {
		if c.Name == "DAG Acyclic" && c.Passed {
			t.Errorf("expected DAG Acyclic to fail for cyclic graph")
		}
	}
}
