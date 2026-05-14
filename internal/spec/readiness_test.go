package spec

import (
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

func TestReadinessGate_Pass(t *testing.T) {
	handoff := fullHandoff()
	report := SpecReadinessGateWithReview(handoff, validIndependentReview())

	if report.Result == types.GateFAILED {
		t.Fatalf("expected non-FAILED result, got %s with %d hard blocks",
			report.Result, len(report.HardBlocks))
	}

	// Verify all hard blocks passed.
	for _, hb := range report.HardBlocks {
		if !hb.Passed {
			t.Errorf("hard block %q failed: %s", hb.Name, hb.Evidence)
		}
	}
}

func TestReadinessGate_Fail_MissingGoal(t *testing.T) {
	handoff := fullHandoff()
	handoff.Goal = ""

	report := SpecReadinessGateWithReview(handoff, validIndependentReview())

	if report.Result != types.GateFAILED {
		t.Fatalf("expected FAILED, got %s", report.Result)
	}

	found := false
	for _, hb := range report.HardBlocks {
		if hb.Name == "goal-explicit" && !hb.Passed {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected goal-explicit hard block to fail")
	}
}

func TestReadinessGate_Fail_NoModules(t *testing.T) {
	handoff := fullHandoff()
	handoff.Modules = nil

	report := SpecReadinessGateWithReview(handoff, validIndependentReview())

	if report.Result != types.GateFAILED {
		t.Fatalf("expected FAILED, got %s", report.Result)
	}

	found := false
	for _, hb := range report.HardBlocks {
		if hb.Name == "modules-defined" && !hb.Passed {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected modules-defined hard block to fail")
	}
}

func TestReadinessGate_Advisory_Unresolved(t *testing.T) {
	handoff := fullHandoff()
	handoff.Unresolved = []string{"Need to decide on database technology"}

	report := SpecReadinessGateWithReview(handoff, validIndependentReview())

	if report.Result != types.GateADVISORY {
		t.Fatalf("expected ADVISORY when unresolved items exist, got %s", report.Result)
	}

	found := false
	for _, af := range report.AdvisoryFlags {
		if af.Name == "unresolved-items-flagged" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected unresolved-items-flagged advisory flag")
	}
}

func TestReadinessGate_NotVerifiedWhenIndependentReviewMissing(t *testing.T) {
	report := SpecReadinessGate(fullHandoff())

	if report.Result != types.GateNOTVERIFIED {
		t.Fatalf("expected NOT_VERIFIED without independent review, got %s", report.Result)
	}
	found := false
	for _, hb := range report.HardBlocks {
		if hb.Name == "independent-review" {
			found = true
			if hb.Passed {
				t.Fatal("independent-review must not pass without evidence")
			}
			if !strings.HasPrefix(hb.Evidence, "NOT_VERIFIED") {
				t.Fatalf("expected NOT_VERIFIED evidence, got %q", hb.Evidence)
			}
		}
	}
	if !found {
		t.Fatal("expected independent-review hard block")
	}
}

func TestReadinessGate_PassWithValidIndependentReview(t *testing.T) {
	report := SpecReadinessGateWithReview(fullHandoff(), validIndependentReview())

	if report.Result != types.GateVERIFIED {
		t.Fatalf("expected VERIFIED with valid independent review, got %s", report.Result)
	}
	found := false
	for _, hb := range report.HardBlocks {
		if hb.Name == "independent-review" {
			found = true
			if !hb.Passed || !strings.Contains(hb.Evidence, ".omx/audit/review/spec.md") {
				t.Fatalf("expected passed review evidence path, got passed=%v evidence=%q", hb.Passed, hb.Evidence)
			}
		}
	}
	if !found {
		t.Fatal("expected independent-review hard block")
	}
}

func TestReadinessGate_NotVerifiedWithMalformedIndependentReview(t *testing.T) {
	report := SpecReadinessGateWithReview(fullHandoff(), &IndependentReviewArtifact{Result: "pass"})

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
		EvidencePath: ".omx/audit/review/spec.md",
	}
}

func fullHandoff() *core.SpecHandoffPacket {
	return &core.SpecHandoffPacket{
		Goal: "Build a user authentication system",
		Modules: []core.ModuleSpec{
			{
				Name:       "auth-service",
				Purpose:    "Handle user authentication and authorization",
				Inputs:     []string{"user credentials"},
				Outputs:    []string{"JWT token"},
				Interfaces: []string{"REST API"},
			},
		},
		AcceptanceCriteria: []string{
			"should authenticate users with valid credentials",
			"should reject invalid tokens",
		},
		Risks:       []string{"Token expiration handling may cause UX issues"},
		Assumptions: []string{"Users have email accounts"},
		Unresolved:  nil,
	}
}
