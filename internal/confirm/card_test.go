package confirm

import (
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestRenderCard_5LineFormat(t *testing.T) {
	report := types.GateReport{
		Result: types.GateVERIFIED,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true},
			{Name: "test", Passed: true, Enforcement: ""}},
	}
	card := RenderCard(report, types.StateRUNNING)

	lines := []string{card.Gate, card.Changed, card.NeedsReview, card.Risk, card.Decision}
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d", len(lines))
	}

	if !strings.HasPrefix(lines[0], "Gate:") {
		t.Errorf("line 1 = %q, want 'Gate:' prefix", lines[0])
	}
	if !strings.HasPrefix(lines[1], "Changed:") {
		t.Errorf("line 2 = %q, want 'Changed:' prefix", lines[1])
	}
	if !strings.HasPrefix(lines[2], "Needs review:") {
		t.Errorf("line 3 = %q, want 'Needs review:' prefix", lines[2])
	}
	if !strings.HasPrefix(lines[3], "Risk:") {
		t.Errorf("line 4 = %q, want 'Risk:' prefix", lines[3])
	}
	if !strings.HasPrefix(lines[4], "Decision:") {
		t.Errorf("line 5 = %q, want 'Decision:' prefix", lines[4])
	}
}

func TestRenderCard_Verified(t *testing.T) {
	report := types.GateReport{
		Result: types.GateVERIFIED,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true},
			{Name: "test", Passed: true},
			{Name: "build", Passed: true, Enforcement: ""}},
	}
	card := RenderCard(report, types.StateRUNNING)

	if !strings.Contains(card.Gate, "RUNNING → NEXT") {
		t.Errorf("Gate = %q, want 'RUNNING → NEXT'", card.Gate)
	}
	if !strings.Contains(card.Gate, "VERIFIED") {
		t.Errorf("Gate = %q, want 'VERIFIED'", card.Gate)
	}
	if !strings.Contains(card.Gate, "3/3 checks passed") {
		t.Errorf("Gate = %q, want '3/3 checks passed'", card.Gate)
	}

	if !strings.Contains(card.Risk, "Low") {
		t.Errorf("Risk = %q, want 'Low'", card.Risk)
	}
	if !strings.Contains(card.Decision, "Approve transition") {
		t.Errorf("Decision = %q, want 'Approve transition'", card.Decision)
	}
}

func TestRenderCard_Failed(t *testing.T) {
	report := types.GateReport{
		Result: types.GateFAILED,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true},
			{Name: "test", Passed: false, Evidence: "test:23: undefined x"},
			{Name: "build", Passed: false, Evidence: "build timeout", Enforcement: ""}},
	}
	card := RenderCard(report, types.StateRUNNING)

	if !strings.Contains(card.Risk, "High") {
		t.Errorf("Risk = %q, want 'High'", card.Risk)
	}
	if !strings.Contains(card.Gate, "RUNNING → BLOCKED") {
		t.Errorf("Gate = %q, want 'RUNNING → BLOCKED'", card.Gate)
	}
	if !strings.Contains(card.Gate, "1/3 checks passed") {
		t.Errorf("Gate = %q, want '1/3 checks passed'", card.Gate)
	}
	if !strings.Contains(card.Changed, "test") || !strings.Contains(card.Changed, "build") {
		t.Errorf("Changed = %q, want failure names", card.Changed)
	}
	if !strings.Contains(card.Decision, "Fix failures / Request human review / Block transition") {
		t.Errorf("Decision = %q, want 'Fix failures / Request human review / Block transition'", card.Decision)
	}
}

func TestRenderCard_RequiresHuman(t *testing.T) {
	report := types.GateReport{
		Result: types.GateREQUIRESHUMAN,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true, Enforcement: ""}},
		AdvisoryFlags: []types.AdvisoryFlag{
			{Name: "api-change", Severity: "high", Description: "Breaking API change detected"},
		},
	}
	card := RenderCard(report, types.StateHUMAN_REQUIRED)

	if !strings.Contains(card.Risk, "High") {
		t.Errorf("Risk = %q, want 'High'", card.Risk)
	}
	if !strings.Contains(card.Gate, "HUMAN_REQUIRED → BLOCKED") {
		t.Errorf("Gate = %q, want 'HUMAN_REQUIRED → BLOCKED'", card.Gate)
	}
	if !strings.Contains(card.Decision, "Fix failures / Request human review / Block transition") {
		t.Errorf("Decision = %q, want 'Fix failures / Request human review / Block transition'", card.Decision)
	}
}

func TestRenderCard_AdvisoryHasYellowItems(t *testing.T) {
	report := types.GateReport{
		Result: types.GateADVISORY,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true},
			{Name: "test", Passed: true, Enforcement: ""}},
		AdvisoryFlags: []types.AdvisoryFlag{
			{Name: "deprecation", Severity: "medium", Description: "Uses deprecated API"},
			{Name: "perf", Severity: "high", Description: "O(n^2) loop in hot path"},
			{Name: "cosmetic", Severity: "low", Description: "Minor formatting"},
		},
	}
	card := RenderCard(report, types.StateRUNNING)

	// Medium → yellow, High → red, Low should be excluded
	if !strings.Contains(card.NeedsReview, "[yellow] deprecation") {
		t.Errorf("NeedsReview = %q, want '[yellow] deprecation'", card.NeedsReview)
	}
	if !strings.Contains(card.NeedsReview, "[red] perf") {
		t.Errorf("NeedsReview = %q, want '[red] perf'", card.NeedsReview)
	}
	if strings.Contains(card.NeedsReview, "cosmetic") {
		t.Errorf("NeedsReview = %q, should not contain low-severity items", card.NeedsReview)
	}

	if !strings.Contains(card.Decision, "Revise yellow items") {
		t.Errorf("Decision = %q, want 'Revise yellow items / Approve with review'", card.Decision)
	}
	if !strings.Contains(card.Risk, "Medium") {
		t.Errorf("Risk = %q, want 'Medium'", card.Risk)
	}
}

func TestRenderCard_DriftDetected(t *testing.T) {
	report := types.GateReport{
		Result:        types.GateADVISORY,
		DriftDetected: true,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true, Enforcement: ""}},
	}
	card := RenderCard(report, types.StateIDLE)

	if !strings.Contains(card.Changed, "drift detected") {
		t.Errorf("Changed = %q, want 'drift detected'", card.Changed)
	}
}

func TestRenderCard_NoHardBlocks(t *testing.T) {
	report := types.GateReport{
		Result: types.GateNOTVERIFIED,
	}
	card := RenderCard(report, types.StateIDLE)

	if !strings.Contains(card.Gate, "0/0 checks passed") {
		t.Errorf("Gate = %q, want '0/0 checks passed'", card.Gate)
	}
	if !strings.Contains(card.Risk, "Unknown") {
		t.Errorf("Risk = %q, want 'Unknown'", card.Risk)
	}
	if !strings.Contains(card.Decision, "Review required") {
		t.Errorf("Decision = %q, want 'Review required'", card.Decision)
	}
}

func TestSurfaceRenderCard(t *testing.T) {
	s := &Surface{}
	report := &types.GateReport{
		Result: types.GateVERIFIED,
		HardBlocks: []types.HardBlock{
			{Name: "build", Passed: true, Evidence: "ok", Enforcement: ""}},
	}
	card := s.RenderCard(report, types.StateRUNNING)
	if card == nil {
		t.Fatal("expected card, got nil")
	}
	if card.Status != types.CardCREATED {
		t.Errorf("expected CREATED, got %s", card.Status)
	}
}

func TestDecisionCard_Lifecycle(t *testing.T) {
	s := &Surface{}
	report := &types.GateReport{
		Result: types.GateVERIFIED,
		HardBlocks: []types.HardBlock{
			{Name: "build", Passed: true, Enforcement: ""}},
	}

	// CREATED
	card := s.RenderCard(report, types.StateRUNNING)
	if card == nil {
		t.Fatal("expected card, got nil")
	}
	if card.Status != types.CardCREATED {
		t.Fatalf("expected CREATED, got %s", card.Status)
	}

	// CREATED → PRESENTED
	_, err := s.PresentCard(card.ID, time.Hour)
	if err != nil {
		t.Fatalf("PresentCard failed: %v", err)
	}
	if s.pendingCard.Status != types.CardPRESENTED {
		t.Errorf("expected PRESENTED, got %s", s.pendingCard.Status)
	}

	// PRESENTED → PENDING
	_, err = s.ActivateCard(card.ID)
	if err != nil {
		t.Fatalf("ActivateCard failed: %v", err)
	}
	if s.pendingCard.Status != types.CardPENDING {
		t.Errorf("expected PENDING, got %s", s.pendingCard.Status)
	}

	// PENDING → RESOLVED
	_, err = s.ResolveCard(card.ID, types.ResolutionAPPROVED)
	if err != nil {
		t.Fatalf("ResolveCard failed: %v", err)
	}
	if s.pendingCard.Status != types.CardRESOLVED {
		t.Errorf("expected RESOLVED, got %s", s.pendingCard.Status)
	}
	if s.pendingCard.Resolution != types.ResolutionAPPROVED {
		t.Errorf("expected APPROVED resolution, got %s", s.pendingCard.Resolution)
	}
}

func TestDecisionCard_TimeoutExpiry(t *testing.T) {
	s := &Surface{}
	report := &types.GateReport{
		Result: types.GateREQUIRESHUMAN,
		HardBlocks: []types.HardBlock{
			{Name: "check", Passed: false, Enforcement: ""}},
	}

	card := s.RenderCard(report, types.StateRUNNING)
	if card == nil {
		t.Fatal("expected card, got nil")
	}
	_, err := s.PresentCard(card.ID, 1*time.Millisecond)
	if err != nil {
		t.Fatalf("PresentCard failed: %v", err)
	}
	_, err = s.ActivateCard(card.ID)
	if err != nil {
		t.Fatalf("ActivateCard failed: %v", err)
	}

	time.Sleep(5 * time.Millisecond)

	if !s.CheckExpiry() {
		t.Error("expected CheckExpiry to return true after timeout")
	}
	if s.pendingCard.Status != types.CardEXPIRED {
		t.Errorf("expected EXPIRED, got %s", s.pendingCard.Status)
	}
}

func TestDecisionCard_SingleCardEnforced(t *testing.T) {
	s := &Surface{}
	report := &types.GateReport{
		Result: types.GateREQUIRESHUMAN,
		HardBlocks: []types.HardBlock{
			{Name: "check", Passed: false, Enforcement: ""}},
	}

	card1 := s.RenderCard(report, types.StateRUNNING)
	if card1 == nil {
		t.Fatal("expected first card, got nil")
	}
	_, err := s.PresentCard(card1.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.ActivateCard(card1.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Second RenderCard while one is PENDING should return nil.
	card2 := s.RenderCard(report, types.StateRUNNING)
	if card2 != nil {
		t.Error("expected nil from RenderCard when card already pending (single-card enforcement)")
	}
}
