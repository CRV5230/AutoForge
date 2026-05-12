package confirm

import (
	"fmt"
	"strings"

	"github.com/autoforge/autoforge/pkg/types"
)

// Surface satisfies the core.ConfirmationSurface interface.
// It is a minimal wrapper that delegates to the standalone RenderCard function.
// RenderCard is pure — no side effects, no event logging.
type Surface struct{}

// RenderCard satisfies core.ConfirmationSurface by delegating to the standalone function.
func (Surface) RenderCard(report *types.GateReport, currentState types.State) *types.DecisionCard {
	if report == nil {
		return nil
	}
	card := RenderCard(*report, currentState)
	return &card
}

// RenderCard creates a 5-line DecisionCard from a GateReport and the current state.
// The from_state is the current State and to_state is derived from the GateResult.
// Pure function — no side effects, no event logging.
func RenderCard(report types.GateReport, currentState types.State) types.DecisionCard {
	passed := 0
	total := len(report.HardBlocks)
	for _, hb := range report.HardBlocks {
		if hb.Passed {
			passed++
		}
	}

	toState := deriveToState(report.Result, currentState)

	// Line 1: Gate transition summary
	gateStr := fmt.Sprintf("Gate: %s → %s | %s | %d/%d checks passed",
		currentState, toState, report.Result, passed, total)

	// Line 2: Changed summary
	changedStr := formatChanged(report)

	// Line 3: Needs review — yellow/red items only
	needsReviewStr := formatNeedsReview(report)

	// Line 4: Risk assessment
	riskStr := formatRisk(report)

	// Line 5: Decision
	decisionStr := formatDecision(report)

	return types.DecisionCard{
		Gate:        gateStr,
		Changed:     changedStr,
		NeedsReview: needsReviewStr,
		Risk:        riskStr,
		Decision:    decisionStr,
	}
}

func deriveToState(result types.GateResult, current types.State) string {
	switch result {
	case types.GateVERIFIED:
		return "NEXT"
	case types.GateFAILED, types.GateREQUIRESHUMAN:
		return "BLOCKED"
	default:
		return current.String()
	}
}

func formatChanged(report types.GateReport) string {
	var parts []string
	if report.DriftDetected {
		parts = append(parts, "drift detected")
	}
	var failed []string
	for _, hb := range report.HardBlocks {
		if !hb.Passed {
			failed = append(failed, hb.Name)
		}
	}
	if len(failed) > 0 {
		parts = append(parts, "failures: "+strings.Join(failed, ", "))
	}
	if len(parts) == 0 {
		parts = append(parts, "no changes")
	}
	return "Changed: " + strings.Join(parts, "; ")
}

func formatNeedsReview(report types.GateReport) string {
	if len(report.AdvisoryFlags) == 0 {
		return "Needs review: none"
	}
	var items []string
	for _, af := range report.AdvisoryFlags {
		if af.Severity == "medium" || af.Severity == "high" {
			label := "yellow"
			if af.Severity == "high" {
				label = "red"
			}
			items = append(items, fmt.Sprintf("[%s] %s: %s", label, af.Name, af.Description))
		}
	}
	if len(items) == 0 {
		return "Needs review: none"
	}
	return "Needs review: " + strings.Join(items, "; ")
}

func formatRisk(report types.GateReport) string {
	switch report.Result {
	case types.GateVERIFIED:
		return "Risk: Low — all checks passed"
	case types.GateFAILED:
		return "Risk: High — gate checks failed"
	case types.GateREQUIRESHUMAN:
		return "Risk: High — human judgment required"
	case types.GateADVISORY:
		return "Risk: Medium — advisory flags present"
	default:
		return "Risk: Unknown"
	}
}

func formatDecision(report types.GateReport) string {
	switch report.Result {
	case types.GateVERIFIED:
		return "Decision: Approve transition"
	case types.GateFAILED:
		return "Decision: Fix failures / Request human review / Block transition"
	case types.GateREQUIRESHUMAN:
		return "Decision: Fix failures / Request human review / Block transition"
	case types.GateADVISORY:
		return "Decision: Revise yellow items / Approve with review"
	default:
		return "Decision: Review required"
	}
}
