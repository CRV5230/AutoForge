package spec

import (
	"fmt"
	"strings"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// IndependentReviewArtifact captures the minimal external-review evidence
// needed before readiness gates may claim independent review has passed.
type IndependentReviewArtifact struct {
	Reviewer     string    `json:"reviewer"`
	Source       string    `json:"source"`
	Timestamp    time.Time `json:"timestamp"`
	Result       string    `json:"result"`
	EvidencePath string    `json:"evidence_path"`
	Note         string    `json:"note,omitempty"`
}

// SpecReadinessGate runs 8 checks against the handoff packet and returns a GateReport.
func SpecReadinessGate(handoff *core.SpecHandoffPacket) *types.GateReport {
	return SpecReadinessGateWithReview(handoff, nil)
}

// SpecReadinessGateWithReview runs readiness checks using explicit external-review evidence.
func SpecReadinessGateWithReview(handoff *core.SpecHandoffPacket, review *IndependentReviewArtifact) *types.GateReport {
	report := &types.GateReport{
		HardBlocks:    make([]types.HardBlock, 0),
		AdvisoryFlags: make([]types.AdvisoryFlag, 0),
	}

	allPassed := true

	// Check 1: Goal explicit.
	if handoff.Goal == "" {
		allPassed = false
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "goal-explicit",
			Passed:      false,
			Evidence:    "Goal is empty; a non-empty goal statement is required",
			Enforcement: "advisory",
		})
	} else {
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "goal-explicit",
			Passed:      true,
			Evidence:    "Goal is non-empty",
			Enforcement: "advisory",
		})
	}

	// Check 2: Modules have name and purpose.
	modulesValid := true
	for _, m := range handoff.Modules {
		if m.Name == "" || m.Purpose == "" {
			modulesValid = false
			break
		}
	}
	if !modulesValid || len(handoff.Modules) == 0 {
		allPassed = false
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "modules-defined",
			Passed:      false,
			Evidence:    "Each module must have Name and Purpose; Inputs/Outputs may be empty for leaf modules",
			Enforcement: "advisory",
		})
	} else {
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "modules-defined",
			Passed:      true,
			Evidence:    "All modules have name and purpose defined",
			Enforcement: "advisory",
		})
	}

	// Check 3: External interfaces named.
	interfacesCount := 0
	for _, m := range handoff.Modules {
		interfacesCount += len(m.Interfaces)
	}
	if interfacesCount == 0 {
		allPassed = false
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "external-interfaces-named",
			Passed:      false,
			Evidence:    "No external interfaces specified across modules",
			Enforcement: "advisory",
		})
	} else {
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "external-interfaces-named",
			Passed:      true,
			Evidence:    "External interfaces are named",
			Enforcement: "advisory",
		})
	}

	// Check 4: Acceptance criteria testable.
	acValid := true
	for _, ac := range handoff.AcceptanceCriteria {
		if ac == "" || !startsWithVerb(ac) {
			acValid = false
			break
		}
	}
	if !acValid || len(handoff.AcceptanceCriteria) == 0 {
		allPassed = false
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "acceptance-criteria-testable",
			Passed:      false,
			Evidence:    "Each acceptance criterion must be non-empty and start with a verb",
			Enforcement: "advisory",
		})
	} else {
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "acceptance-criteria-testable",
			Passed:      true,
			Evidence:    "All acceptance criteria are testable",
			Enforcement: "advisory",
		})
	}

	// Check 5: Risks and assumptions recorded.
	if len(handoff.Risks) == 0 && len(handoff.Assumptions) == 0 {
		allPassed = false
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "risks-assumptions-recorded",
			Passed:      false,
			Evidence:    "No risks or assumptions recorded",
			Enforcement: "advisory",
		})
	} else {
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "risks-assumptions-recorded",
			Passed:      true,
			Evidence:    "Risks and assumptions are recorded",
			Enforcement: "advisory",
		})
	}

	// Check 6: P0/P1 traceable — acceptance criteria must map to modules.
	if len(handoff.AcceptanceCriteria) > 0 && len(handoff.Modules) > 0 {
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "p0-p1-traceable",
			Passed:      true,
			Evidence:    "Acceptance criteria present and modules defined",
			Enforcement: "advisory",
		})
	} else if len(handoff.AcceptanceCriteria) > 0 && len(handoff.Modules) == 0 {
		allPassed = false
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "p0-p1-traceable",
			Passed:      false,
			Evidence:    "Acceptance criteria exist but no modules to trace to",
			Enforcement: "advisory",
		})
	} else {
		report.HardBlocks = append(report.HardBlocks, types.HardBlock{
			Name:        "p0-p1-traceable",
			Passed:      true,
			Evidence:    "No acceptance criteria to trace (advisory only)",
			Enforcement: "advisory",
		})
	}

	// Check 7: Independent review. This must never pass by stub; absent
	// or incomplete evidence leaves the gate honestly NOT_VERIFIED.
	independentReview := evaluateIndependentReview(review)
	if !independentReview.Passed {
		allPassed = false
	}
	report.HardBlocks = append(report.HardBlocks, independentReview)

	// Check 8: Unresolved items marked (ADVISORY if non-empty).
	if len(handoff.Unresolved) > 0 {
		report.AdvisoryFlags = append(report.AdvisoryFlags, types.AdvisoryFlag{
			Name:        "unresolved-items-flagged",
			Severity:    "medium",
			Description: "Unresolved items remain: " + strings.Join(handoff.Unresolved, "; "),
		})
	}

	// Set the overall result. Missing independent review evidence is
	// NOT_VERIFIED, while malformed or failing review evidence is FAILED.
	if allPassed {
		if len(report.AdvisoryFlags) > 0 {
			report.Result = types.GateADVISORY
		} else {
			report.Result = types.GateVERIFIED
		}
	} else {
		report.Result = specResultFromHardBlocks(report.HardBlocks)
	}

	return report
}

func evaluateIndependentReview(review *IndependentReviewArtifact) types.HardBlock {
	if review == nil {
		return types.HardBlock{
			Name:        "independent-review",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (no independent review artifact provided)",
			Enforcement: "skip_if_missing",
		}
	}

	missing := make([]string, 0)
	if strings.TrimSpace(review.Reviewer) == "" {
		missing = append(missing, "reviewer")
	}
	if strings.TrimSpace(review.Source) == "" {
		missing = append(missing, "source")
	}
	if review.Timestamp.IsZero() {
		missing = append(missing, "timestamp")
	}
	if strings.TrimSpace(review.EvidencePath) == "" {
		missing = append(missing, "evidence_path")
	}
	result := strings.ToLower(strings.TrimSpace(review.Result))
	if result == "" {
		missing = append(missing, "result")
	}
	if len(missing) > 0 {
		return types.HardBlock{
			Name:        "independent-review",
			Passed:      false,
			Evidence:    fmt.Sprintf("NOT_VERIFIED (independent review artifact missing %s)", strings.Join(missing, ", ")),
			Enforcement: "skip_if_missing",
		}
	}

	switch result {
	case "pass", "passed":
		return types.HardBlock{
			Name:        "independent-review",
			Passed:      true,
			Evidence:    fmt.Sprintf("VERIFIED (independent review by %s from %s; evidence: %s)", review.Reviewer, review.Source, review.EvidencePath),
			Enforcement: "advisory",
		}
	case "fail", "failed", "needs-work", "needs_work", "request-changes", "request_changes":
		return types.HardBlock{
			Name:        "independent-review",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (independent review result %q; evidence: %s)", review.Result, review.EvidencePath),
			Enforcement: "hard",
		}
	default:
		return types.HardBlock{
			Name:        "independent-review",
			Passed:      false,
			Evidence:    fmt.Sprintf("NOT_VERIFIED (unsupported independent review result %q)", review.Result),
			Enforcement: "skip_if_missing",
		}
	}
}

func specResultFromHardBlocks(blocks []types.HardBlock) types.GateResult {
	result := types.GateVERIFIED
	for _, block := range blocks {
		if block.Passed {
			continue
		}
		switch block.Enforcement {
		case "skip_if_missing":
			if result == types.GateVERIFIED {
				result = types.GateNOTVERIFIED
			}
		default:
			return types.GateFAILED
		}
	}
	return result
}

// startsWithVerb is a simple heuristic: checks if the string starts with a verb-like word.
func startsWithVerb(s string) bool {
	if s == "" {
		return false
	}
	firstWord := strings.Fields(s)[0]
	// Common verbs used in acceptance criteria.
	verbs := []string{"should", "shall", "must", "will", "can", "verify", "validate",
		"ensure", "check", "test", "confirm", "assert", "expect", "run", "build",
		"deploy", "create", "update", "delete", "add", "remove", "get", "post",
		"send", "receive", "process", "handle", "generate", "produce", "return"}
	for _, v := range verbs {
		if strings.EqualFold(firstWord, v) {
			return true
		}
	}
	return false
}
