package plan

import "strings"

// ValidateTask checks a PlanTask against all 8 validity rules.
// Returns a list of violation messages (empty = valid).
func ValidateTask(task *PlanTask) []string {
	var violations []string

	// 1. One primary intent — non-empty, not a compound "and" task
	if strings.TrimSpace(task.Intent) == "" {
		violations = append(violations, "Rule 1: intent is empty")
	} else if strings.Contains(strings.ToLower(task.Intent), " and ") {
		violations = append(violations, "Rule 1: intent appears compound (contains 'and') — split into separate tasks")
	}

	// 2. Fits one Codex dispatch / has one completion check
	if strings.TrimSpace(task.CompletionCheck) == "" {
		violations = append(violations, "Rule 2: completion check is empty")
	}

	// 3. Explicit dependencies — tasks in different module areas without deps are suspicious
	// (only flag if module area differs from dependencies' areas — checked at DAG level)

	// 4. Reviewable diff estimate — should not touch >5 files
	if task.ReviewableDiffEstimate > 5 {
		violations = append(violations, "Rule 4: estimated diff touches >5 files — consider splitting")
	}

	// 5. Tests/evidence included
	if !task.TestsIncluded {
		violations = append(violations, "Rule 5: tests or evidence not included")
	}

	// 6. Risk level set
	if strings.TrimSpace(task.RiskLevel) == "" {
		violations = append(violations, "Rule 6: risk level not set")
	}

	// 7. Reversible unless high-risk
	if task.RiskLevel == "high" && task.Reversible {
		violations = append(violations, "Rule 7: high-risk task marked reversible — consider gating")
	}

	// 8. Traceable to spec
	if strings.TrimSpace(task.SpecRef) == "" {
		violations = append(violations, "Rule 8: not traceable to spec (SpecRef empty)")
	}

	return violations
}
