package confirm

import (
	"fmt"
	"strings"

	"github.com/autoforge/autoforge/pkg/types"
)

// RenderCardText produces a 5-line human-readable gate report using plain text
// markers ([PASS], [WARN], [FAIL]). Green items (all passed) are collapsed by
// default; yellow/red items are shown with details.
//
// Line 1: Gate name + status
// Line 2: What changed since last approval
// Line 3: Needs review (yellow/red items only)
// Line 4: Overall risk level
// Line 5: Decision (Approve / Revise / Block)
func RenderCardText(report types.GateReport, currentState types.State) string {
	var b strings.Builder

	// Line 1: Gate
	b.WriteString(formatGateLine(report, currentState))
	b.WriteByte('\n')

	// Line 2: Changed
	b.WriteString(formatChangedLine(report))
	b.WriteByte('\n')

	// Line 3: Needs Review
	b.WriteString(formatNeedsReviewLine(report))
	b.WriteByte('\n')

	// Line 4: Risk
	b.WriteString(formatRiskLine(report))
	b.WriteByte('\n')

	// Line 5: Decision
	b.WriteString(formatDecisionLine(report))

	return b.String()
}

func formatGateLine(report types.GateReport, currentState types.State) string {
	toState := deriveToState(report.Result, currentState)
	passed := 0
	total := len(report.HardBlocks)
	for _, hb := range report.HardBlocks {
		if hb.Passed {
			passed++
		}
	}

	marker := "[PASS]"
	switch report.Result {
	case types.GateFAILED, types.GateREQUIRESHUMAN:
		marker = "[FAIL]"
	case types.GateADVISORY:
		marker = "[WARN]"
	case types.GateNOTVERIFIED:
		marker = "[----]"
	}

	return fmt.Sprintf("Gate: %s -> %s | %s | %d/%d checks passed %s",
		currentState, toState, report.Result, passed, total, marker)
}

func formatChangedLine(report types.GateReport) string {
	if report.DriftDetected {
		return "Changed: drift detected [WARN]"
	}

	failed := make([]string, 0)
	for _, hb := range report.HardBlocks {
		if !hb.Passed {
			failed = append(failed, fmt.Sprintf("%s: %s", hb.Name, hb.Evidence))
		}
	}
	if len(failed) > 0 {
		return "Changed: " + strings.Join(failed, "; ") + " [FAIL]"
	}
	return "Changed: no changes [PASS]"
}

func formatNeedsReviewLine(report types.GateReport) string {
	var items []string
	for _, af := range report.AdvisoryFlags {
		if af.Severity == "low" {
			continue
		}
		label := "[WARN]"
		if af.Severity == "high" {
			label = "[FAIL]"
		}
		items = append(items, fmt.Sprintf("%s %s: %s", label, af.Name, af.Description))
	}
	if len(items) == 0 {
		return "Needs Review: none [PASS]"
	}
	return "Needs Review: " + strings.Join(items, "; ")
}

func formatRiskLine(report types.GateReport) string {
	switch report.Result {
	case types.GateVERIFIED:
		return "Risk: Low - all checks passed [PASS]"
	case types.GateFAILED:
		return "Risk: High - gate checks failed [FAIL]"
	case types.GateREQUIRESHUMAN:
		return "Risk: High - human judgment required [FAIL]"
	case types.GateADVISORY:
		return "Risk: Medium - advisory flags present [WARN]"
	default:
		return "Risk: Unknown - review required [----]"
	}
}

func formatDecisionLine(report types.GateReport) string {
	switch report.Result {
	case types.GateVERIFIED:
		return "Decision: Approve transition [PASS]"
	case types.GateFAILED:
		return "Decision: Fix failures / Request human review / Block transition [FAIL]"
	case types.GateREQUIRESHUMAN:
		return "Decision: Fix failures / Request human review / Block transition [FAIL]"
	case types.GateADVISORY:
		return "Decision: Revise yellow items / Approve with review [WARN]"
	default:
		return "Decision: Review required [----]"
	}
}
