package spec

import (
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

func TestConvergence(t *testing.T) {
	ie := NewInterviewEngine()

	// Round 1: establish goal via structured input.
	converged := ie.Ask("What is the goal?", "Goal: Build a user authentication system")
	if converged {
		t.Fatal("expected no convergence after first round")
	}

	// Round 2: same structured input, entities dedup, goal unchanged -> convergence.
	converged = ie.Ask("Confirming goal", "Goal: Build a user authentication system")
	if !converged {
		t.Fatal("expected convergence after two stable rounds")
	}
}

func TestNoConvergence(t *testing.T) {
	ie := NewInterviewEngine()

	// Zero rounds asked => not converged.
	if ie.Convergence() {
		t.Fatal("expected no convergence with zero rounds")
	}

	// Single round => not converged (roundCount < 2).
	ie.Ask("What is the goal?", "Goal: Build a user authentication system")
	if ie.Convergence() {
		t.Fatal("expected no convergence after single round")
	}

	// Two rounds with same input => convergence (goal stable, entities stable).
	converged := ie.Ask("Confirming goal", "Goal: Build a user authentication system")
	if !converged {
		t.Fatal("expected convergence after two stable rounds with structured input")
	}

	if ie.RoundCount() != 2 {
		t.Fatalf("expected 2 rounds, got %d", ie.RoundCount())
	}

	// Create a new engine and test that changing entities prevents convergence.
	ie2 := NewInterviewEngine()
	ie2.Ask("Round 1", "Goal: Build X\nModules:\n- auth")
	ie2.Ask("Round 2", "Goal: Build X\nModules:\n- auth\n- payment")
	if ie2.Convergence() {
		t.Fatal("expected no convergence when modules change between rounds")
	}
}

func TestCapReached(t *testing.T) {
	ie := NewInterviewEngine()

	// Run 20 rounds with no meaningful content.
	for i := 0; i < 20; i++ {
		ie.Ask("question", "short answer")
	}

	if ie.RoundCount() != 20 {
		t.Fatalf("expected round count 20, got %d", ie.RoundCount())
	}

	if !ie.HasBlockingAmbiguity() {
		t.Fatal("expected blocking ambiguity after 20 rounds with no goal or modules")
	}

	// Set a goal and modules, should no longer be blocking.
	ie.goal = "Build a system"
	ie.modules = append(ie.modules, createTestModule("auth"))
	if ie.HasBlockingAmbiguity() {
		t.Fatal("expected no blocking ambiguity with goal and modules set")
	}
}

func TestEntityTracking(t *testing.T) {
	ie := NewInterviewEngine()

	// entityStable should be true when both old and new are empty (before any Ask).
	if !ie.entityStable() {
		t.Fatal("expected entities to be stable when both old and new are empty")
	}

	ie.Ask("What is the goal?", "Goal: Build a system")

	// Structured input extracts an entity from the goal section.
	entities := ie.Entities()
	if len(entities) != 1 {
		t.Fatalf("expected 1 entity from structured input, got %d", len(entities))
	}
	if entities[0].Evidence.Confidence != ConfidenceExplicit {
		t.Fatalf("expected explicit confidence, got %s", entities[0].Evidence.Confidence)
	}
	if entities[0].Evidence.RuleName != "section:goal" {
		t.Fatalf("expected rule 'section:goal', got %q", entities[0].Evidence.RuleName)
	}
}

func createTestModule(name string) core.ModuleSpec {
	return core.ModuleSpec{
		Name:       name,
		Purpose:    "Test purpose",
		Inputs:     []string{"in"},
		Outputs:    []string{"out"},
		Interfaces: []string{},
	}
}

// TestExtraction_StructuredInput verifies that a fully structured answer
// extracts the goal, modules, criteria, risks, assumptions, and unresolved items.
func TestExtraction_StructuredInput(t *testing.T) {
	ie := NewInterviewEngine()

	answer := `Goal: Build a user authentication system

Modules:
- auth-service: Handle user authentication and authorization
- user-management: CRUD operations for user profiles

Acceptance Criteria:
- should authenticate users with valid credentials
- should reject invalid tokens
- should support password reset flow

Risks:
- Token expiration handling may cause UX issues
- Password hashing algorithm choice affects security

Assumptions:
- Users have email accounts
- System runs on Linux containers

Interfaces:
- REST API
- gRPC for internal services

Open Questions:
- Which database to use for session storage
- OAuth2 provider selection`

	ie.Ask("Describe the system", answer)

	// Goal should be extracted.
	if ie.goal != "Build a user authentication system" {
		t.Errorf("expected goal 'Build a user authentication system', got %q", ie.goal)
	}

	// Modules should be extracted.
	if len(ie.modules) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(ie.modules))
	}
	if ie.modules[0].Name != "auth-service" {
		t.Errorf("expected first module 'auth-service', got %q", ie.modules[0].Name)
	}
	if ie.modules[0].Purpose != "Handle user authentication and authorization" {
		t.Errorf("expected auth-service purpose, got %q", ie.modules[0].Purpose)
	}
	if ie.modules[1].Name != "user-management" {
		t.Errorf("expected second module 'user-management', got %q", ie.modules[1].Name)
	}

	// Acceptance criteria.
	if len(ie.acceptanceCriteria) != 3 {
		t.Fatalf("expected 3 acceptance criteria, got %d", len(ie.acceptanceCriteria))
	}

	// Risks.
	if len(ie.risks) != 2 {
		t.Fatalf("expected 2 risks, got %d", len(ie.risks))
	}

	// Assumptions.
	if len(ie.assumptions) != 2 {
		t.Fatalf("expected 2 assumptions, got %d", len(ie.assumptions))
	}

	// Unresolved.
	if len(ie.unresolved) != 2 {
		t.Fatalf("expected 2 unresolved items, got %d", len(ie.unresolved))
	}

	// Entities should have evidence.
	entities := ie.Entities()
	if len(entities) == 0 {
		t.Fatal("expected entities to be extracted")
	}
	for _, e := range entities {
		if e.Evidence.SourceText == "" {
			t.Errorf("entity %q has empty SourceText", e.Name)
		}
		if e.Evidence.RuleName == "" {
			t.Errorf("entity %q has empty RuleName", e.Name)
		}
	}
}

// TestExtraction_SemiStructuredInput verifies that semi-structured input
// extracts named entities even when not all sections are present.
func TestExtraction_SemiStructuredInput(t *testing.T) {
	ie := NewInterviewEngine()

	answer := `Goal: Simple CLI tool

Modules:
- parser: Parse input files
- executor

Risks: performance, compatibility`

	ie.Ask("What should we build?", answer)

	// Goal.
	if ie.goal != "Simple CLI tool" {
		t.Errorf("expected goal 'Simple CLI tool', got %q", ie.goal)
	}

	// Modules: two module candidates.
	if len(ie.modules) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(ie.modules))
	}
	if ie.modules[0].Name != "parser" {
		t.Errorf("expected first module 'parser', got %q", ie.modules[0].Name)
	}
	if ie.modules[1].Name != "executor" {
		t.Errorf("expected second module 'executor', got %q", ie.modules[1].Name)
	}

	// Risks: comma-separated.
	if len(ie.risks) != 2 {
		t.Fatalf("expected 2 risks, got %d", len(ie.risks))
	}

	// Acceptance criteria and assumptions should be empty (not in input).
	if len(ie.acceptanceCriteria) != 0 {
		t.Errorf("expected 0 acceptance criteria, got %d", len(ie.acceptanceCriteria))
	}
	if len(ie.assumptions) != 0 {
		t.Errorf("expected 0 assumptions, got %d", len(ie.assumptions))
	}
}

// TestExtraction_VagueInput verifies that vague, unstructured input
// produces unresolved items rather than inventing entities.
func TestExtraction_VagueInput(t *testing.T) {
	ie := NewInterviewEngine()

	answer := "I want to build something that helps people manage tasks. Not sure about the details yet."

	ie.Ask("What do you want to build?", answer)

	// Goal should be empty (no section header).
	if ie.goal != "" {
		t.Errorf("expected empty goal, got %q", ie.goal)
	}

	// No modules.
	if len(ie.modules) != 0 {
		t.Errorf("expected 0 modules, got %d", len(ie.modules))
	}

	// Should have unresolved items.
	if len(ie.unresolved) == 0 {
		t.Fatal("expected unresolved items from vague input")
	}

	// Entities should be tagged as unresolved.
	entities := ie.Entities()
	if len(entities) == 0 {
		t.Fatal("expected at least one entity from vague input")
	}
	for _, e := range entities {
		if e.Evidence.Confidence != ConfidenceUnresolved {
			t.Errorf("entity %q should have unresolved confidence, got %s",
				e.Name, e.Evidence.Confidence)
		}
	}
}

// TestExtraction_DuplicateInput verifies that duplicate input does not
// duplicate entries in spec fields or entities.
func TestExtraction_DuplicateInput(t *testing.T) {
	ie := NewInterviewEngine()

	answer := `Goal: Build a task manager

Modules:
- backend: API server
- frontend: Web UI

Acceptance Criteria:
- should create tasks
- should mark tasks complete

Risks:
- Data loss on crash`

	// Ask the same question twice.
	ie.Ask("Describe the system", answer)
	ie.Ask("Confirm the system", answer)

	// Goal should remain the same.
	if ie.goal != "Build a task manager" {
		t.Errorf("expected goal 'Build a task manager', got %q", ie.goal)
	}

	// Modules should not duplicate.
	if len(ie.modules) != 2 {
		t.Fatalf("expected 2 modules (no duplicates), got %d", len(ie.modules))
	}

	// Acceptance criteria should not duplicate.
	if len(ie.acceptanceCriteria) != 2 {
		t.Fatalf("expected 2 acceptance criteria (no duplicates), got %d", len(ie.acceptanceCriteria))
	}

	// Risks should not duplicate.
	if len(ie.risks) != 1 {
		t.Fatalf("expected 1 risk (no duplicates), got %d", len(ie.risks))
	}

	// Entities should not duplicate.
	entities := ie.Entities()
	entityNames := make(map[string]int)
	for _, e := range entities {
		entityNames[e.Name]++
	}
	for name, count := range entityNames {
		if count > 1 {
			t.Errorf("entity %q appears %d times (expected no duplicates)", name, count)
		}
	}

	// Round count should be 2.
	if ie.RoundCount() != 2 {
		t.Fatalf("expected 2 rounds, got %d", ie.RoundCount())
	}
}

// TestReadinessGate_CompleteSpec verifies that ReadinessGate passes
// on a complete spec with all required fields.
func TestReadinessGate_CompleteSpec(t *testing.T) {
	ie := NewInterviewEngine()

	// Build a complete spec through the interview.
	answer := `Goal: Build a user authentication system

Modules:
- auth-service: Handle authentication and authorization
- token-service: Manage JWT token lifecycle

Interfaces:
- REST API
- gRPC

Acceptance Criteria:
- should authenticate users with valid credentials
- should reject expired tokens

Risks:
- Token expiration handling

Assumptions:
- Users have email accounts`

	ie.Ask("Describe the system", answer)

	// Populate module inputs/outputs/interfaces (these require
	// more structured follow-up or manual specification).
	for i := range ie.modules {
		ie.modules[i].Inputs = []string{"request"}
		ie.modules[i].Outputs = []string{"response"}
		ie.modules[i].Interfaces = []string{"REST API", "gRPC"}
	}

	packet, _ := ie.HandoffPacket()
	report := ie.ReadinessGate(packet)

	// Complete spec content is still not release-verified until explicit
	// independent review evidence is provided. The gate must not fail by
	// content, but it must honestly report the missing review as NOT_VERIFIED.
	if report.Result != types.GateNOTVERIFIED {
		t.Fatalf("expected NOT_VERIFIED result due missing independent review, got %s", report.Result)
	}

	for _, hb := range report.HardBlocks {
		if hb.Name == "independent-review" {
			if hb.Passed {
				t.Fatal("independent review must not pass without evidence")
			}
			continue
		}
		if !hb.Passed {
			t.Errorf("hard block %q failed: %s", hb.Name, hb.Evidence)
		}
	}
}

// TestRunInterview verifies that RunInterview returns the assembled spec.
func TestRunInterview(t *testing.T) {
	ie := NewInterviewEngine()

	answer := `Goal: Build a CLI tool

Modules:
- parser: Parse input`

	ie.Ask("Describe the system", answer)

	packet, err := ie.RunInterview()
	if err != nil {
		t.Fatalf("unexpected error from RunInterview: %v", err)
	}
	if packet == nil {
		t.Fatal("expected non-nil packet from RunInterview")
	}
	if packet.Goal != "Build a CLI tool" {
		t.Errorf("expected goal 'Build a CLI tool', got %q", packet.Goal)
	}
	if len(packet.Modules) != 1 {
		t.Fatalf("expected 1 module, got %d", len(packet.Modules))
	}
}

// TestGoStructRecognition verifies that Go struct definitions are recognized.
func TestGoStructRecognition(t *testing.T) {
	ie := NewInterviewEngine()

	answer := "The system has these types: type User struct, type Session struct, type Token struct"

	ie.Ask("What types?", answer)

	entities := ie.Entities()
	found := make(map[string]bool)
	for _, e := range entities {
		if e.Evidence.RuleName == "go_struct" {
			found[e.Name] = true
		}
	}

	if !found["User"] {
		t.Error("expected User struct entity")
	}
	if !found["Session"] {
		t.Error("expected Session struct entity")
	}
	if !found["Token"] {
		t.Error("expected Token struct entity")
	}
}
