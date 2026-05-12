package spec

import (
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

func TestReadinessGate_Pass(t *testing.T) {
	handoff := fullHandoff()
	report := SpecReadinessGate(handoff)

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

	report := SpecReadinessGate(handoff)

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

	report := SpecReadinessGate(handoff)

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

	report := SpecReadinessGate(handoff)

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
