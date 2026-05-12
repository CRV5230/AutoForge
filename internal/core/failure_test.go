package core

import (
	"errors"
	"testing"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestClassifyFailure_Class1_Transient(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"request timeout", ""},
		{"", "network error occurred"},
		{"rate limit exceeded", ""},
		{"connection refused", ""},
		{"temporary failure", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t1")
		if fi.Class != types.FailureTransient {
			t.Errorf("expected TRANSIENT for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Class2_Deterministic(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"build fail", ""},
		{"test fail in module", ""},
		{"compile error", ""},
		{"type error in function", ""},
		{"lint: unused variable", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t2")
		if fi.Class != types.FailureDeterministic {
			t.Errorf("expected DETERMINISTIC for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Class3_TaskDefinition(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"vague requirement", ""},
		{"", "missing context in task description"},
		{"unclear objective", ""},
		{"ambiguous specification", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t3")
		if fi.Class != types.FailureTaskDefinition {
			t.Errorf("expected TASK_DEFINITION for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Class4_PlanStructural(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"dependency cycle", ""},
		{"missing prerequisite: build step not found", ""},
		{"interface mismatch between modules", ""},
		{"wrong order of operations", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t4")
		if fi.Class != types.FailurePlanStructural {
			t.Errorf("expected PLAN_STRUCTURAL for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Class5_SpecContradiction(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"contradictory acceptance criteria", ""},
		{"missing boundary definition", ""},
		{"requirement cannot be satisfied", ""},
		{"specification error in module", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t5")
		if fi.Class != types.FailureSpecContradiction {
			t.Errorf("expected SPEC_CONTRADICTION for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Class6_VerificationGap(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"evidence missing for claim", ""},
		{"", "not proven by any test"},
		{"acceptance criteria not met", ""},
		{"verification fail on module", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t6")
		if fi.Class != types.FailureVerificationGap {
			t.Errorf("expected VERIFICATION_GAP for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Class7_MemoryCorruption(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"corrupt event log", ""},
		{"cannot replay events from eventID 42", ""},
		{"hash chain validation failed", ""},
		{"state file mismatch detected", ""},
		{"log integrity check failed", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t7")
		if fi.Class != types.FailureMemoryCorruption {
			t.Errorf("expected MEMORY_CORRUPTION for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Class8_HighRisk(t *testing.T) {
	cases := []struct {
		msg      string
		evidence string
	}{
		{"database migration failed", ""},
		{"file delete operation", ""},
		{"permission denied for resource", ""},
		{"security vulnerability detected", ""},
		{"irreversible operation attempted", ""},
	}
	for _, c := range cases {
		var err error
		if c.msg != "" {
			err = errors.New(c.msg)
		}
		fi := ClassifyFailure(err, c.evidence, "t8")
		if fi.Class != types.FailureHighRiskIrreversible {
			t.Errorf("expected HIGH_RISK for %q/%q, got %v", c.msg, c.evidence, fi.Class)
		}
	}
}

func TestClassifyFailure_Default_Unknown_To_Transient(t *testing.T) {
	fi := ClassifyFailure(errors.New("something completely unknown"), "", "t9")
	if fi.Class != types.FailureTransient {
		t.Errorf("expected default TRANSIENT for unknown error, got %v", fi.Class)
	}
}

func TestClassifyFailure_EmptyNilError(t *testing.T) {
	fi := ClassifyFailure(nil, "", "t10")
	if fi.Class != types.FailureTransient {
		t.Errorf("expected default TRANSIENT for nil/empty error, got %v", fi.Class)
	}
	if fi.Message != "" {
		t.Errorf("expected empty message for nil error, got %q", fi.Message)
	}
}

func TestRecoveryStrategyFor_TargetStates(t *testing.T) {
	tests := []struct {
		class       types.FailureClass
		wantTarget  string
		wantAction  string
		wantRetries int
		wantHuman   bool
		wantAuto    bool
	}{
		{types.FailureTransient, "RUNNING", "retry", 3, false, true},
		{types.FailureDeterministic, "RUNNING", "fix_task", 2, false, true},
		{types.FailureTaskDefinition, "BLOCKED", "block", 0, true, false},
		{types.FailurePlanStructural, "REPLAN_REQUIRED", "replan", 0, true, false},
		{types.FailureSpecContradiction, "SPEC_REVISION_REQUIRED", "spec_revise", 0, true, false},
		{types.FailureVerificationGap, "RUNNING", "fix_task", 2, false, true},
		{types.FailureMemoryCorruption, "HUMAN_REQUIRED", "stop", 0, true, false},
		{types.FailureHighRiskIrreversible, "HUMAN_REQUIRED", "stop", 0, true, false},
	}
	for _, tt := range tests {
		got := RecoveryStrategyFor(tt.class)
		if got.TargetState != tt.wantTarget {
			t.Errorf("RecoveryStrategyFor(%v).TargetState = %q, want %q", tt.class, got.TargetState, tt.wantTarget)
		}
		if got.Action != tt.wantAction {
			t.Errorf("RecoveryStrategyFor(%v).Action = %q, want %q", tt.class, got.Action, tt.wantAction)
		}
		if got.MaxRetries != tt.wantRetries {
			t.Errorf("RecoveryStrategyFor(%v).MaxRetries = %d, want %d", tt.class, got.MaxRetries, tt.wantRetries)
		}
		if got.RequiresHuman != tt.wantHuman {
			t.Errorf("RecoveryStrategyFor(%v).RequiresHuman = %v, want %v", tt.class, got.RequiresHuman, tt.wantHuman)
		}
		if got.AutoRecover != tt.wantAuto {
			t.Errorf("RecoveryStrategyFor(%v).AutoRecover = %v, want %v", tt.class, got.AutoRecover, tt.wantAuto)
		}
	}
}

func TestRecoveryStrategyFor_UnknownClass(t *testing.T) {
	got := RecoveryStrategyFor(0) // unknown class
	if got.TargetState != "RUNNING" {
		t.Errorf("expected default RUNNING target, got %q", got.TargetState)
	}
	if got.AutoRecover != true {
		t.Errorf("expected default auto_recover=true, got %v", got.AutoRecover)
	}
	if got.MaxRetries != 3 {
		t.Errorf("expected default max_retries=3, got %d", got.MaxRetries)
	}
}

func TestShouldAutoRecover(t *testing.T) {
	tests := []struct {
		class types.FailureClass
		want  bool
	}{
		{types.FailureTransient, true},
		{types.FailureDeterministic, true},
		{types.FailureTaskDefinition, false},
		{types.FailurePlanStructural, false},
		{types.FailureSpecContradiction, false},
		{types.FailureVerificationGap, true},
		{types.FailureMemoryCorruption, false},
		{types.FailureHighRiskIrreversible, false},
	}
	for _, tt := range tests {
		got := ShouldAutoRecover(tt.class)
		if got != tt.want {
			t.Errorf("ShouldAutoRecover(%v) = %v, want %v", tt.class, got, tt.want)
		}
	}
}

func TestRequiresHumanApproval(t *testing.T) {
	tests := []struct {
		class types.FailureClass
		want  bool
	}{
		{types.FailureTransient, false},
		{types.FailureDeterministic, false},
		{types.FailureTaskDefinition, true},
		{types.FailurePlanStructural, true},
		{types.FailureSpecContradiction, true},
		{types.FailureVerificationGap, false},
		{types.FailureMemoryCorruption, true},
		{types.FailureHighRiskIrreversible, true},
	}
	for _, tt := range tests {
		got := RequiresHumanApproval(tt.class)
		if got != tt.want {
			t.Errorf("RequiresHumanApproval(%v) = %v, want %v", tt.class, got, tt.want)
		}
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		class types.FailureClass
		want  bool
	}{
		{types.FailureTransient, true},
		{types.FailureDeterministic, true},
		{types.FailureTaskDefinition, false},
		{types.FailurePlanStructural, false},
		{types.FailureSpecContradiction, false},
		{types.FailureVerificationGap, true},
		{types.FailureMemoryCorruption, false},
		{types.FailureHighRiskIrreversible, false},
	}
	for _, tt := range tests {
		got := IsRetryable(tt.class)
		if got != tt.want {
			t.Errorf("IsRetryable(%v) = %v, want %v", tt.class, got, tt.want)
		}
	}
}
