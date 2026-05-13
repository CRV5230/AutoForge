package verify

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// --- CheckSpecPlanConsistency -------------------------------------------------

func TestSpecPlanConsistency_NilInputs(t *testing.T) {
	drifts := CheckSpecPlanConsistency(nil, nil)
	if len(drifts) == 0 {
		t.Error("expected drift entries for nil inputs")
	}
}

func TestSpecPlanConsistency_UncoveredCriteria(t *testing.T) {
	handoff := &core.SpecHandoffPacket{
		AcceptanceCriteria: []string{"login", "payment"},
		Modules:            []core.ModuleSpec{{Name: "auth", Purpose: "auth module"}},
	}
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "implement login", ModuleArea: "auth"},
		},
	}
	drifts := CheckSpecPlanConsistency(handoff, dag)
	if len(drifts) == 0 {
		t.Error("expected drift for uncovered criterion 'payment'")
	}
	// Check that 'payment' is reported as uncovered.
	found := false
	for _, d := range drifts {
		if d.Source == "payment" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected a drift entry for the 'payment' criterion")
	}
}

func TestSpecPlanConsistency_AllCovered(t *testing.T) {
	handoff := &core.SpecHandoffPacket{
		AcceptanceCriteria: []string{"login"},
		Modules:            []core.ModuleSpec{{Name: "auth", Purpose: "auth"}},
	}
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "implement login", ModuleArea: "auth"},
		},
	}
	drifts := CheckSpecPlanConsistency(handoff, dag)
	if len(drifts) != 0 {
		t.Errorf("expected no drifts, got %d", len(drifts))
	}
}

func TestSpecPlanConsistency_UnassignedModule(t *testing.T) {
	handoff := &core.SpecHandoffPacket{
		Modules: []core.ModuleSpec{
			{Name: "auth", Purpose: "auth"},
			{Name: "db", Purpose: "database"},
		},
	}
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "auth task", ModuleArea: "auth"},
		},
	}
	drifts := CheckSpecPlanConsistency(handoff, dag)
	found := false
	for _, d := range drifts {
		if d.Source == "db" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected drift entry for unassigned 'db' module")
	}
}

// --- CheckPlanTaskConsistency -------------------------------------------------

func TestPlanTaskConsistency_NilDAG(t *testing.T) {
	drifts := CheckPlanTaskConsistency(nil)
	if len(drifts) == 0 {
		t.Error("expected drift entries for nil DAG")
	}
}

func TestPlanTaskConsistency_EmptyDAG(t *testing.T) {
	drifts := CheckPlanTaskConsistency(&types.TaskDAG{})
	if len(drifts) == 0 {
		t.Error("expected drift entries for empty DAG")
	}
}

func TestPlanTaskConsistency_ValidDAG(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "first task"},
			{ID: "t2", Intent: "second task"},
		},
		Edges: []types.Edge{
			{From: "t1", To: "t2", Type: "blocks"},
		},
	}
	drifts := CheckPlanTaskConsistency(dag)
	if len(drifts) != 0 {
		t.Errorf("expected no drifts, got %d: %+v", len(drifts), drifts)
	}
}

func TestPlanTaskConsistency_EmptyIntent(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: ""},
		},
	}
	drifts := CheckPlanTaskConsistency(dag)
	if len(drifts) == 0 {
		t.Error("expected drift for empty intent")
	}
}

func TestPlanTaskConsistency_UnknownDependency(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "task"},
		},
		Edges: []types.Edge{
			{From: "t99", To: "t1", Type: "blocks"},
		},
	}
	drifts := CheckPlanTaskConsistency(dag)
	if len(drifts) == 0 {
		t.Error("expected drift for unknown dependency")
	}
}

func TestPlanTaskConsistency_EmptyTaskID(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "", Intent: "no-id"},
		},
	}
	drifts := CheckPlanTaskConsistency(dag)
	if len(drifts) == 0 {
		t.Error("expected drift for empty task ID")
	}
}

// --- CheckTaskMemoryConsistency ------------------------------------------------

func TestTaskMemoryConsistency_NilDAG(t *testing.T) {
	dir := t.TempDir()
	drifts := CheckTaskMemoryConsistency(nil, dir)
	if len(drifts) == 0 {
		t.Error("expected drift entries for nil DAG")
	}
}

func TestTaskMemoryConsistency_CompletedTaskNoEvidence(t *testing.T) {
	dir := t.TempDir()
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Status: types.TaskCompleted, Intent: "done task"},
		},
	}
	drifts := CheckTaskMemoryConsistency(dag, dir)
	found := false
	for _, d := range drifts {
		if d.Source == "t1" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected drift for completed task without evidence file")
	}
}

func TestTaskMemoryConsistency_CompletedTaskWithEvidence(t *testing.T) {
	dir := t.TempDir()
	evidenceDir := filepath.Join(dir, ".autoforge", "evidence")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(evidenceDir, "t1.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}

	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Status: types.TaskCompleted, Intent: "done task"},
		},
	}
	drifts := CheckTaskMemoryConsistency(dag, dir)
	if len(drifts) != 0 {
		t.Errorf("expected no drifts when evidence exists, got: %+v", drifts)
	}
}

// --- DetectAllDrift ------------------------------------------------------------

func TestDetectAllDrift_Empty(t *testing.T) {
	dir := t.TempDir()
	handoff := &core.SpecHandoffPacket{
		AcceptanceCriteria: []string{"login"},
		Modules:            []core.ModuleSpec{{Name: "auth", Purpose: "auth"}},
	}
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "login task", ModuleArea: "auth"},
		},
	}
	report := DetectAllDrift(handoff, dag, dir)
	if report.TotalDrifts != 0 {
		t.Errorf("expected 0 drifts, got %d", report.TotalDrifts)
	}
	if report.HasHighSeverity {
		t.Error("expected no high severity drifts")
	}
}

func TestDetectAllDrift_WithDrifts(t *testing.T) {
	dir := t.TempDir()
	handoff := &core.SpecHandoffPacket{
		AcceptanceCriteria: []string{"missing-feature"},
	}
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "something else"},
		},
	}
	report := DetectAllDrift(handoff, dag, dir)
	if report.TotalDrifts == 0 {
		t.Error("expected drift entries")
	}
	if !report.HasHighSeverity {
		t.Error("expected high severity for uncovered criterion")
	}
}

// --- DriftToAdvisoryFlags ------------------------------------------------------

func TestDriftToAdvisoryFlags(t *testing.T) {
	report := &DriftReport{
		SpecPlanDrift: []DriftEntry{
			{Dimension: "spec-plan", Severity: "high", Message: "criterion missing", Source: "login", Target: "no task"},
		},
		PlanTaskDrift: []DriftEntry{
			{Dimension: "plan-task", Severity: "medium", Message: "unknown dep", Source: "t2", Target: "t99"},
		},
	}
	flags := DriftToAdvisoryFlags(report)
	if len(flags) != 2 {
		t.Errorf("expected 2 advisory flags, got %d", len(flags))
	}
}

// --- DriftReport structure -----------------------------------------------------

func TestDriftReport_ZeroValue(t *testing.T) {
	report := &DriftReport{}
	if report.HasHighSeverity {
		t.Error("zero-value report should not have high severity")
	}
	if report.TotalDrifts != 0 {
		t.Errorf("zero-value report should have 0 drifts, got %d", report.TotalDrifts)
	}
}
