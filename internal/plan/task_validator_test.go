package plan

import "testing"

func TestValidTask(t *testing.T) {
	task := NewTask("Implement state machine", "core", "spec:core")
	task.CompletionCheck = "go test ./internal/core passes"
	violations := ValidateTask(task)
	if len(violations) != 0 {
		t.Errorf("expected 0 violations, got %v", violations)
	}
}

func TestEmptyIntent(t *testing.T) {
	task := NewTask("", "core", "spec:core")
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if v == "Rule 1: intent is empty" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 1 violation, got %v", violations)
	}
}

func TestCompoundIntent(t *testing.T) {
	task := NewTask("Implement core and add tests", "core", "spec:core")
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if len(v) > 0 && v[:7] == "Rule 1:" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 1 compound violation, got %v", violations)
	}
}

func TestMissingCompletionCheck(t *testing.T) {
	task := NewTask("Implement core", "core", "spec:core")
	task.CompletionCheck = ""
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if len(v) > 0 && v[:7] == "Rule 2:" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 2 violation, got %v", violations)
	}
}

func TestNoTestsIncluded(t *testing.T) {
	task := NewTask("Implement core", "core", "spec:core")
	task.CompletionCheck = "build passes"
	task.TestsIncluded = false
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if len(v) > 0 && v[:7] == "Rule 5:" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 5 violation, got %v", violations)
	}
}

func TestHighRiskReversible(t *testing.T) {
	task := NewTask("Database migration", "core", "spec:core")
	task.RiskLevel = "high"
	task.Reversible = true
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if len(v) > 0 && v[:7] == "Rule 7:" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 7 violation, got %v", violations)
	}
}

func TestNoSpecRef(t *testing.T) {
	task := NewTask("Implement core", "core", "")
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if len(v) > 0 && v[:7] == "Rule 8:" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 8 violation, got %v", violations)
	}
}

func TestInvalidIntent(t *testing.T) {
	// Empty intent
	task1 := NewTask("", "core", "spec:core")
	v := ValidateTask(task1)
	hasEmpty := false
	hasCompound := false
	for _, vi := range v {
		if vi == "Rule 1: intent is empty" {
			hasEmpty = true
		}
		if len(vi) > 0 && vi[:7] == "Rule 1:" {
			hasCompound = true
		}
	}
	if !hasEmpty {
		t.Errorf("expected empty-intent violation, got %v", v)
	}

	// Compound intent (contains " and ")
	task2 := NewTask("Implement core and add tests", "core", "spec:core")
	v = ValidateTask(task2)
	hasCompound = false
	for _, vi := range v {
		if len(vi) > 0 && vi[:7] == "Rule 1:" {
			hasCompound = true
		}
	}
	if !hasCompound {
		t.Errorf("expected compound intent violation, got %v", v)
	}
}

func TestAll8Rules(t *testing.T) {
	task := NewTask("", "core", "")
	task.CompletionCheck = ""
	task.ReviewableDiffEstimate = 10
	task.TestsIncluded = false
	task.RiskLevel = "high"

	violations := ValidateTask(task)

	rules := make(map[string]bool)
	for _, v := range violations {
		if len(v) >= 7 {
			rules[v[:7]] = true
		}
	}

	// Rule 1: empty intent
	if !rules["Rule 1:"] {
		t.Error("expected Rule 1 violation (empty intent)")
	}
	// Rule 2: empty completion check
	if !rules["Rule 2:"] {
		t.Error("expected Rule 2 violation (empty completion check)")
	}
	// Rule 4: diff estimate > 5
	if !rules["Rule 4:"] {
		t.Error("expected Rule 4 violation (diff estimate > 5)")
	}
	// Rule 5: tests not included
	if !rules["Rule 5:"] {
		t.Error("expected Rule 5 violation (tests not included)")
	}
	// Rule 7: high risk + reversible
	if !rules["Rule 7:"] {
		t.Error("expected Rule 7 violation (high risk + reversible)")
	}
	// Rule 8: empty spec ref
	if !rules["Rule 8:"] {
		t.Error("expected Rule 8 violation (empty spec ref)")
	}
}

func TestLargeDiffEstimate(t *testing.T) {
	task := NewTask("Implement core", "core", "spec:core")
	task.CompletionCheck = "build passes"
	task.ReviewableDiffEstimate = 10
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if len(v) > 0 && v[:7] == "Rule 4:" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 4 violation, got %v", violations)
	}
}

func TestMissingRiskLevel(t *testing.T) {
	task := NewTask("Implement core", "core", "spec:core")
	task.CompletionCheck = "build passes"
	task.RiskLevel = ""
	violations := ValidateTask(task)
	found := false
	for _, v := range violations {
		if len(v) > 0 && v[:7] == "Rule 6:" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected Rule 6 violation, got %v", violations)
	}
}
