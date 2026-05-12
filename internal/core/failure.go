package core

import (
	"strings"

	"github.com/autoforge/autoforge/pkg/types"
)

// FailureInfo describes a classified failure with its class, message, evidence, and task ID.
type FailureInfo struct {
	Class    types.FailureClass
	Message  string
	Evidence string
	TaskID   string
}

// ClassifyFailure categorizes an error into one of the 8 failure classes based on
// keywords found in the error message and evidence string.
func ClassifyFailure(err error, evidence string, taskID string) FailureInfo {
	msg := ""
	if err != nil {
		msg = err.Error()
	}

	combined := msg + " " + evidence
	lower := strings.ToLower(combined)

	switch {
	case containsAny(lower, "corrupt", "cannot replay", "hash chain", "state file mismatch", "log integrity"):
		return FailureInfo{Class: types.FailureMemoryCorruption, Message: msg, Evidence: evidence, TaskID: taskID}
	case containsAny(lower, "migration", "delete", "permission", "security", "irreversible"):
		return FailureInfo{Class: types.FailureHighRiskIrreversible, Message: msg, Evidence: evidence, TaskID: taskID}
	case containsAny(lower, "contradictory", "missing boundary", "requirement cannot", "specification error"):
		return FailureInfo{Class: types.FailureSpecContradiction, Message: msg, Evidence: evidence, TaskID: taskID}
	case containsAny(lower, "dependency", "missing prerequisite", "interface mismatch", "wrong order"):
		return FailureInfo{Class: types.FailurePlanStructural, Message: msg, Evidence: evidence, TaskID: taskID}
	case containsAny(lower, "vague", "missing context", "unclear", "ambiguous"):
		return FailureInfo{Class: types.FailureTaskDefinition, Message: msg, Evidence: evidence, TaskID: taskID}
	case containsAny(lower, "evidence missing", "not proven", "acceptance criteria not met", "verification fail"):
		return FailureInfo{Class: types.FailureVerificationGap, Message: msg, Evidence: evidence, TaskID: taskID}
	case containsAny(lower, "build fail", "test fail", "compile", "type error", "lint"):
		return FailureInfo{Class: types.FailureDeterministic, Message: msg, Evidence: evidence, TaskID: taskID}
	case containsAny(lower, "timeout", "network", "rate limit", "connection refused", "temporary"):
		return FailureInfo{Class: types.FailureTransient, Message: msg, Evidence: evidence, TaskID: taskID}
	default:
		return FailureInfo{Class: types.FailureTransient, Message: msg, Evidence: evidence, TaskID: taskID}
	}
}

// RecoveryStrategyFor returns the recovery strategy for a given failure class.
func RecoveryStrategyFor(class types.FailureClass) types.RecoveryStrategy {
	switch class {
	case types.FailureTransient:
		return types.RecoveryStrategy{
			ClassName: "TRANSIENT", MaxRetries: 3,
			RequiresHuman: false, AutoRecover: true,
			Action: "retry", TargetState: "RUNNING",
		}
	case types.FailureDeterministic:
		return types.RecoveryStrategy{
			ClassName: "DETERMINISTIC_CODE", MaxRetries: 2,
			RequiresHuman: false, AutoRecover: true,
			Action: "fix_task", TargetState: "RUNNING",
		}
	case types.FailureTaskDefinition:
		return types.RecoveryStrategy{
			ClassName: "TASK_DEFINITION", MaxRetries: 0,
			RequiresHuman: true, AutoRecover: false,
			Action: "block", TargetState: "BLOCKED",
		}
	case types.FailurePlanStructural:
		return types.RecoveryStrategy{
			ClassName: "PLAN_STRUCTURAL", MaxRetries: 0,
			RequiresHuman: true, AutoRecover: false,
			Action: "replan", TargetState: "REPLAN_REQUIRED",
		}
	case types.FailureSpecContradiction:
		return types.RecoveryStrategy{
			ClassName: "SPEC_CONTRADICTION", MaxRetries: 0,
			RequiresHuman: true, AutoRecover: false,
			Action: "spec_revise", TargetState: "SPEC_REVISION_REQUIRED",
		}
	case types.FailureVerificationGap:
		return types.RecoveryStrategy{
			ClassName: "VERIFICATION_GAP", MaxRetries: 2,
			RequiresHuman: false, AutoRecover: true,
			Action: "fix_task", TargetState: "RUNNING",
		}
	case types.FailureMemoryCorruption:
		return types.RecoveryStrategy{
			ClassName: "MEMORY_CORRUPTION", MaxRetries: 0,
			RequiresHuman: true, AutoRecover: false,
			Action: "stop", TargetState: "HUMAN_REQUIRED",
		}
	case types.FailureHighRiskIrreversible:
		return types.RecoveryStrategy{
			ClassName: "HIGH_RISK_IRREVERSIBLE", MaxRetries: 0,
			RequiresHuman: true, AutoRecover: false,
			Action: "stop", TargetState: "HUMAN_REQUIRED",
		}
	default:
		return types.RecoveryStrategy{
			ClassName: "UNKNOWN", MaxRetries: 3,
			RequiresHuman: false, AutoRecover: true,
			Action: "retry", TargetState: "RUNNING",
		}
	}
}

// ShouldAutoRecover returns true if the failure class supports automatic recovery
// without human intervention.
func ShouldAutoRecover(class types.FailureClass) bool {
	return RecoveryStrategyFor(class).AutoRecover
}

// RequiresHumanApproval returns true if the failure class needs human intervention
// before proceeding.
func RequiresHumanApproval(class types.FailureClass) bool {
	return RecoveryStrategyFor(class).RequiresHuman
}

// IsRetryable returns true if the failure class can be retried (max retries > 0).
func IsRetryable(class types.FailureClass) bool {
	return RecoveryStrategyFor(class).MaxRetries > 0
}

// containsAny returns true if s contains any of the given substrings.
func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
