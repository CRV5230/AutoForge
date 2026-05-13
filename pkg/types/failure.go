package types

// FailureClass categorizes failures for per-class recovery strategy selection.
type FailureClass int

const (
	FailureTransient            FailureClass = iota + 1 // Class 1: timeout, network, rate limit
	FailureDeterministic                                // Class 2: build fail, test fail, lint error
	FailureTaskDefinition                               // Class 3: vague task, missing context
	FailurePlanStructural                               // Class 4: wrong DAG dep, interface mismatch
	FailureSpecContradiction                            // Class 5: contradictory criteria, missing boundary
	FailureVerificationGap                              // Class 6: code exists but evidence missing
	FailureMemoryCorruption                             // Class 7: event log can't replay, corruption
	FailureHighRiskIrreversible                         // Class 8: db migration, file deletion, security change
)

func (f FailureClass) String() string {
	switch f {
	case FailureTransient:
		return "TRANSIENT"
	case FailureDeterministic:
		return "DETERMINISTIC_CODE"
	case FailureTaskDefinition:
		return "TASK_DEFINITION"
	case FailurePlanStructural:
		return "PLAN_STRUCTURAL"
	case FailureSpecContradiction:
		return "SPEC_CONTRADICTION"
	case FailureVerificationGap:
		return "VERIFICATION_GAP"
	case FailureMemoryCorruption:
		return "MEMORY_CORRUPTION"
	case FailureHighRiskIrreversible:
		return "HIGH_RISK_IRREVERSIBLE"
	default:
		return "UNKNOWN"
	}
}

// RecoveryStrategy defines the action to take for a given failure class.
type RecoveryStrategy struct {
	ClassName     string `json:"class_name"`
	MaxRetries    int    `json:"max_retries"`
	RequiresHuman bool   `json:"requires_human"`
	AutoRecover   bool   `json:"auto_recover"`
	Action        string `json:"action"` // "retry", "fix_task", "block", "replan", "spec_revise", "stop"
	TargetState   string `json:"target_state"`
}
