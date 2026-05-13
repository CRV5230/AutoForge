package confirm

import (
	"strings"
	"testing"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestRenderCardText_VerifiedGate(t *testing.T) {
	report := types.GateReport{
		Result: types.GateVERIFIED,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true},
			{Name: "test", Passed: true},
			{Name: "build", Passed: true, Enforcement: ""}},
	}

	text := RenderCardText(report, types.StateRUNNING)
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d:\n%s", len(lines), text)
	}

	// Line 1: Gate
	if !strings.Contains(lines[0], "Gate:") {
		t.Errorf("line 1 missing 'Gate:': %s", lines[0])
	}
	if !strings.Contains(lines[0], "RUNNING -> NEXT") {
		t.Errorf("line 1 missing state transition: %s", lines[0])
	}
	if !strings.Contains(lines[0], "VERIFIED") {
		t.Errorf("line 1 missing VERIFIED: %s", lines[0])
	}
	if !strings.Contains(lines[0], "3/3") {
		t.Errorf("line 1 missing check count: %s", lines[0])
	}
	if !strings.Contains(lines[0], "[PASS]") {
		t.Errorf("line 1 missing [PASS] marker: %s", lines[0])
	}

	// Line 2: Changed
	if !strings.Contains(lines[1], "Changed:") {
		t.Errorf("line 2 missing 'Changed:': %s", lines[1])
	}
	if !strings.Contains(lines[1], "no changes") {
		t.Errorf("line 2 should say 'no changes': %s", lines[1])
	}

	// Line 3: Needs Review
	if !strings.Contains(lines[2], "Needs Review:") {
		t.Errorf("line 3 missing 'Needs Review:': %s", lines[2])
	}
	if !strings.Contains(lines[2], "none") {
		t.Errorf("line 3 should say 'none': %s", lines[2])
	}

	// Line 4: Risk
	if !strings.Contains(lines[3], "Risk:") {
		t.Errorf("line 4 missing 'Risk:': %s", lines[3])
	}
	if !strings.Contains(lines[3], "Low") {
		t.Errorf("line 4 should say Low: %s", lines[3])
	}

	// Line 5: Decision
	if !strings.Contains(lines[4], "Decision:") {
		t.Errorf("line 5 missing 'Decision:': %s", lines[4])
	}
	if !strings.Contains(lines[4], "Approve transition") {
		t.Errorf("line 5 missing 'Approve transition': %s", lines[4])
	}
}

func TestRenderCardText_FailedGate(t *testing.T) {
	report := types.GateReport{
		Result: types.GateFAILED,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true},
			{Name: "test", Passed: false, Evidence: "test:23: undefined x"},
			{Name: "build", Passed: false, Evidence: "build timeout", Enforcement: ""}},
	}

	text := RenderCardText(report, types.StateRUNNING)
	lines := strings.Split(strings.TrimSpace(text), "\n")

	if !strings.Contains(lines[0], "FAILED") {
		t.Errorf("line 1 should show FAILED: %s", lines[0])
	}
	if !strings.Contains(lines[0], "1/3 checks passed") {
		t.Errorf("line 1 should show 1/3: %s", lines[0])
	}
	if !strings.Contains(lines[0], "[FAIL]") {
		t.Errorf("line 1 should have [FAIL] marker: %s", lines[0])
	}
	if !strings.Contains(lines[0], "RUNNING -> BLOCKED") {
		t.Errorf("line 1 should show blocked transition: %s", lines[0])
	}
	if !strings.Contains(lines[1], "test") || !strings.Contains(lines[1], "build") {
		t.Errorf("line 2 should mention failed checks: %s", lines[1])
	}
	if !strings.Contains(lines[3], "High") {
		t.Errorf("line 4 should say High risk: %s", lines[3])
	}
	if !strings.Contains(lines[3], "[FAIL]") {
		t.Errorf("line 4 should have [FAIL] marker: %s", lines[3])
	}
}

func TestRenderCardText_AdvisoryWithYellowRed(t *testing.T) {
	report := types.GateReport{
		Result: types.GateADVISORY,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true},
			{Name: "test", Passed: true, Enforcement: ""}},
		AdvisoryFlags: []types.AdvisoryFlag{
			{Name: "deprecation", Severity: "medium", Description: "Uses deprecated API"},
			{Name: "perf", Severity: "high", Description: "O(n^2) loop in hot path"},
			{Name: "cosmetic", Severity: "low", Description: "Minor formatting issue"},
		},
	}

	text := RenderCardText(report, types.StateRUNNING)
	lines := strings.Split(strings.TrimSpace(text), "\n")

	// Line 3 should show yellow for medium, red for high, not low.
	if !strings.Contains(lines[2], "[WARN] deprecation") {
		t.Errorf("line 3 missing [WARN] for medium severity: %s", lines[2])
	}
	if !strings.Contains(lines[2], "[FAIL] perf") {
		t.Errorf("line 3 missing [FAIL] for high severity: %s", lines[2])
	}
	if strings.Contains(lines[2], "cosmetic") {
		t.Errorf("line 3 should not contain low-severity items: %s", lines[2])
	}

	// Line 0 should show advisory.
	if !strings.Contains(lines[0], "ADVISORY") {
		t.Errorf("line 1 should show ADVISORY: %s", lines[0])
	}
	if !strings.Contains(lines[0], "[WARN]") {
		t.Errorf("line 1 should have [WARN] marker: %s", lines[0])
	}

	// Line 4 should say Medium risk.
	if !strings.Contains(lines[3], "Medium") {
		t.Errorf("line 4 should say Medium risk: %s", lines[3])
	}

	// Line 5 should advise revision.
	if !strings.Contains(lines[4], "Revise") {
		t.Errorf("line 5 should suggest Revise: %s", lines[4])
	}
}

func TestRenderCardText_DriftDetected(t *testing.T) {
	report := types.GateReport{
		Result:        types.GateADVISORY,
		DriftDetected: true,
		HardBlocks: []types.HardBlock{
			{Name: "lint", Passed: true, Enforcement: ""}},
	}

	text := RenderCardText(report, types.StateIDLE)
	lines := strings.Split(strings.TrimSpace(text), "\n")

	if !strings.Contains(lines[1], "drift detected") {
		t.Errorf("line 2 should say drift detected: %s", lines[1])
	}
	if !strings.Contains(lines[1], "[WARN]") {
		t.Errorf("line 2 should have [WARN] for drift: %s", lines[1])
	}
}

func TestRenderCardText_RequiresHuman(t *testing.T) {
	report := types.GateReport{
		Result: types.GateREQUIRESHUMAN,
		HardBlocks: []types.HardBlock{
			{Name: "security", Passed: true, Enforcement: ""}},
		AdvisoryFlags: []types.AdvisoryFlag{
			{Name: "auth-change", Severity: "high", Description: "Auth middleware modified"},
		},
	}

	text := RenderCardText(report, types.StateHUMAN_REQUIRED)
	lines := strings.Split(strings.TrimSpace(text), "\n")

	if !strings.Contains(lines[0], "REQUIRES_HUMAN") {
		t.Errorf("line 1 should show REQUIRES_HUMAN: %s", lines[0])
	}
	if !strings.Contains(lines[0], "[FAIL]") {
		t.Errorf("line 1 should have [FAIL]: %s", lines[0])
	}
	if !strings.Contains(lines[2], "[FAIL] auth-change") {
		t.Errorf("line 3 should show high-severity item: %s", lines[2])
	}
}

func TestRenderCardText_AllLinesExist(t *testing.T) {
	report := types.GateReport{
		Result: types.GateNOTVERIFIED,
	}

	text := RenderCardText(report, types.StateIDLE)
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d:\n%s", len(lines), text)
	}

	expectedPrefixes := []string{"Gate:", "Changed:", "Needs Review:", "Risk:", "Decision:"}
	for i, prefix := range expectedPrefixes {
		if !strings.HasPrefix(strings.TrimSpace(lines[i]), prefix) {
			t.Errorf("line %d: expected prefix %q, got %q", i+1, prefix, lines[i])
		}
	}
}
