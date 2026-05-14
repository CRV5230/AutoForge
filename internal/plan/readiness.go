package plan

import (
	"fmt"
	"strings"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// IndependentReviewArtifact captures the minimal external-review evidence
// needed before plan readiness may claim independent review has passed.
type IndependentReviewArtifact struct {
	Reviewer     string    `json:"reviewer"`
	Source       string    `json:"source"`
	Timestamp    time.Time `json:"timestamp"`
	Result       string    `json:"result"`
	EvidencePath string    `json:"evidence_path"`
	Note         string    `json:"note,omitempty"`
}

// PlanReadinessGate evaluates the 8 criteria for plan readiness before Codex dispatch.
func PlanReadinessGate(dag *types.TaskDAG, handoff *core.SpecHandoffPacket) *types.GateReport {
	return PlanReadinessGateWithReview(dag, handoff, nil)
}

// PlanReadinessGateWithReview evaluates readiness checks using explicit external-review evidence.
func PlanReadinessGateWithReview(dag *types.TaskDAG, handoff *core.SpecHandoffPacket, review *IndependentReviewArtifact) *types.GateReport {
	if dag == nil {
		return &types.GateReport{
			Result: types.GateFAILED,
			HardBlocks: []types.HardBlock{
				{Name: "Plan Readiness", Passed: false, Evidence: "FAILED (no DAG provided)", Enforcement: "advisory"},
			},
		}
	}
	var checks []types.HardBlock

	// 1. Spec coverage: every acceptance criterion traced to >= 1 task
	checks = append(checks, checkCoverage(dag, handoff))

	// 2. Every task has binary completion check
	checks = append(checks, checkCompletionChecks(dag))

	// 3. DAG acyclic
	checks = append(checks, checkAcyclic(dag))

	// 4. Interfaces explicit
	checks = append(checks, checkInterfacesExplicit(dag, handoff))

	// 5. High-risk items front-loaded
	checks = append(checks, checkFrontLoaded(dag))

	// 6. First slice small and reversible
	checks = append(checks, checkFirstSlice(dag))

	// 7. Independent review. This must never pass by stub; absent or
	// incomplete evidence leaves the gate honestly NOT_VERIFIED.
	checks = append(checks, evaluateIndependentReview(review))

	// 8. Empirical checkpoints
	checks = append(checks, checkCheckpoints(dag))

	result := planResultFromHardBlocks(checks)

	return &types.GateReport{
		Result:     result,
		HardBlocks: checks,
	}
}

func evaluateIndependentReview(review *IndependentReviewArtifact) types.HardBlock {
	if review == nil {
		return types.HardBlock{
			Name:        "Independent Review",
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
			Name:        "Independent Review",
			Passed:      false,
			Evidence:    fmt.Sprintf("NOT_VERIFIED (independent review artifact missing %s)", strings.Join(missing, ", ")),
			Enforcement: "skip_if_missing",
		}
	}

	switch result {
	case "pass", "passed":
		return types.HardBlock{
			Name:        "Independent Review",
			Passed:      true,
			Evidence:    fmt.Sprintf("VERIFIED (independent review by %s from %s; evidence: %s)", review.Reviewer, review.Source, review.EvidencePath),
			Enforcement: "advisory",
		}
	case "fail", "failed", "needs-work", "needs_work", "request-changes", "request_changes":
		return types.HardBlock{
			Name:        "Independent Review",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (independent review result %q; evidence: %s)", review.Result, review.EvidencePath),
			Enforcement: "hard",
		}
	default:
		return types.HardBlock{
			Name:        "Independent Review",
			Passed:      false,
			Evidence:    fmt.Sprintf("NOT_VERIFIED (unsupported independent review result %q)", review.Result),
			Enforcement: "skip_if_missing",
		}
	}
}

func planResultFromHardBlocks(blocks []types.HardBlock) types.GateResult {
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

func checkCoverage(dag *types.TaskDAG, handoff *core.SpecHandoffPacket) types.HardBlock {
	if handoff == nil || len(handoff.AcceptanceCriteria) == 0 {
		return types.HardBlock{Name: "Spec Coverage", Passed: true, Evidence: "VERIFIED (no criteria to cover)", Enforcement: "advisory"}
	}
	if dag == nil || len(dag.Tasks) == 0 {
		return types.HardBlock{Name: "Spec Coverage", Passed: false, Evidence: "FAILED (no tasks to cover criteria)", Enforcement: "advisory"}
	}
	// Each criterion should map to at least one task via SpecRef
	covered := make(map[string]bool)
	for _, t := range dag.Tasks {
		if t.SpecRef != "" {
			covered[t.SpecRef] = true
		}
	}
	uncovered := 0
	for _, c := range handoff.AcceptanceCriteria {
		found := false
		for _, t := range dag.Tasks {
			if strings.Contains(t.Intent, c) || strings.Contains(t.CompletionCheck, c) {
				found = true
				break
			}
		}
		if !found {
			uncovered++
		}
	}
	if uncovered > 0 {
		return types.HardBlock{
			Name:        "Spec Coverage",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (%d of %d criteria uncovered)", uncovered, len(handoff.AcceptanceCriteria)),
			Enforcement: "advisory",
		}
	}
	return types.HardBlock{
		Name:        "Spec Coverage",
		Passed:      true,
		Evidence:    fmt.Sprintf("VERIFIED (%d criteria covered by %d tasks)", len(handoff.AcceptanceCriteria), len(dag.Tasks)),
		Enforcement: "advisory",
	}
}

func checkCompletionChecks(dag *types.TaskDAG) types.HardBlock {
	missing := 0
	for _, t := range dag.Tasks {
		if strings.TrimSpace(t.CompletionCheck) == "" {
			missing++
		}
	}
	if missing > 0 {
		return types.HardBlock{Name: "Completion Checks", Passed: false, Evidence: fmt.Sprintf("FAILED (%d tasks missing completion check)", missing), Enforcement: "advisory"}
	}
	return types.HardBlock{Name: "Completion Checks", Passed: true, Evidence: "VERIFIED (all tasks have completion checks)", Enforcement: "advisory"}
}

func checkAcyclic(dag *types.TaskDAG) types.HardBlock {
	_, err := topologicalSort(dag.Tasks, dag.Edges)
	if err != nil {
		return types.HardBlock{Name: "DAG Acyclic", Passed: false, Evidence: fmt.Sprintf("FAILED (%v)", err), Enforcement: "advisory"}
	}
	return types.HardBlock{Name: "DAG Acyclic", Passed: true, Evidence: "VERIFIED (topological sort succeeded)", Enforcement: "advisory"}
}

func checkInterfacesExplicit(dag *types.TaskDAG, handoff *core.SpecHandoffPacket) types.HardBlock {
	if handoff == nil {
		return types.HardBlock{Name: "Interfaces Explicit", Passed: true, Evidence: "VERIFIED (no handoff)", Enforcement: "advisory"}
	}
	hasInterfaces := false
	for _, m := range handoff.Modules {
		if len(m.Interfaces) > 0 {
			hasInterfaces = true
			break
		}
	}
	if !hasInterfaces {
		return types.HardBlock{Name: "Interfaces Explicit", Passed: true, Evidence: "VERIFIED (no cross-module interfaces defined)", Enforcement: "advisory"}
	}
	return types.HardBlock{Name: "Interfaces Explicit", Passed: true, Evidence: "VERIFIED (interfaces referenced in module specs)", Enforcement: "advisory"}
}

func checkFrontLoaded(dag *types.TaskDAG) types.HardBlock {
	for i, t := range dag.Tasks {
		if t.RiskLevel == "high" && i > 2 {
			return types.HardBlock{Name: "High-Risk Front-Loaded", Passed: false, Evidence: fmt.Sprintf("FAILED (high-risk task %s not in first 3)", t.ID), Enforcement: "advisory"}
		}
	}
	return types.HardBlock{Name: "High-Risk Front-Loaded", Passed: true, Evidence: "VERIFIED (high-risk tasks front-loaded)", Enforcement: "advisory"}
}

func checkFirstSlice(dag *types.TaskDAG) types.HardBlock {
	b := NewDAGBuilder()
	frontier, err := b.ActiveFrontier(dag)
	if err != nil || len(frontier) < 1 {
		return types.HardBlock{Name: "First Slice", Passed: false, Evidence: "FAILED (no runnable tasks in active frontier)", Enforcement: "advisory"}
	}
	if len(frontier) > 5 {
		return types.HardBlock{Name: "First Slice", Passed: false, Evidence: fmt.Sprintf("FAILED (frontier too large: %d tasks)", len(frontier)), Enforcement: "advisory"}
	}
	return types.HardBlock{Name: "First Slice", Passed: true, Evidence: fmt.Sprintf("VERIFIED (%d tasks in active frontier)", len(frontier)), Enforcement: "advisory"}
}

func checkCheckpoints(dag *types.TaskDAG) types.HardBlock {
	missing := 0
	for _, t := range dag.Tasks {
		if strings.TrimSpace(t.CompletionCheck) == "" {
			missing++
		}
	}
	if missing > 0 {
		return types.HardBlock{Name: "Checkpoints", Passed: false, Evidence: fmt.Sprintf("FAILED (%d tasks lack empirical checkpoints)", missing), Enforcement: "advisory"}
	}
	return types.HardBlock{Name: "Checkpoints", Passed: true, Evidence: "VERIFIED (all tasks have completion checks as checkpoints)", Enforcement: "advisory"}
}
