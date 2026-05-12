package plan

import "github.com/autoforge/autoforge/pkg/types"

// PlanTask extends types.Task with additional plan-level metadata for validation.
type PlanTask struct {
	types.Task
	ReviewableDiffEstimate int    `json:"reviewable_diff_estimate"` // estimated files touched
	TestsIncluded          bool   `json:"tests_included"`
	IntentClarity          string `json:"intent_clarity"` // "clear", "vague", "ambiguous"
	FrontLoaded            bool   `json:"front_loaded"`
}

// NewTask creates a PlanTask with defaults for all 8 validity rule fields.
func NewTask(intent, moduleArea, specRef string) *PlanTask {
	return &PlanTask{
		Task: types.Task{
			Intent:          intent,
			ModuleArea:      moduleArea,
			SpecRef:         specRef,
			Status:          types.TaskPending,
			CompletionCheck: "",
			RiskLevel:       "low",
			Reversible:      true,
		},
		ReviewableDiffEstimate: 3,
		TestsIncluded:          true,
		IntentClarity:          "clear",
	}
}
