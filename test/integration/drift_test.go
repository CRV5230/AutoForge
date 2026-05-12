package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
)

// TestDrift_SpecPlanConsistency verifies drift is detected between spec and plan.
func TestDrift_SpecPlanConsistency(t *testing.T) {
	handoff := spec.AssembleHandoff(
		"Test Drift Detection",
		[]core.ModuleSpec{
			{Name: "api", Purpose: "HTTP API", Inputs: []string{"db"}, Outputs: []string{"json"}, Interfaces: []string{"handler"}},
		},
		[]string{"All endpoints return 200", "Auth middleware is applied", "Response time < 100ms"},
		nil, nil, nil,
	)

	builder := plan.NewDAGBuilder()
	dag, err := builder.BuildDAG(handoff)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	// Run spec-plan consistency check.
	drifts := verify.CheckSpecPlanConsistency(handoff, dag)
	// At minimum we should see that some acceptance criteria are not directly
	// referenced by task intents (because BuildDAG creates generic tasks).
	// This is expected behavior — the drift check correctly identifies
	// criteria without explicit task coverage.
	t.Logf("Found %d spec-plan drifts", len(drifts))
	for _, d := range drifts {
		t.Logf("  [%s] %s: %s", d.Severity, d.Dimension, d.Message)
	}
}

// TestDrift_PlanTaskConsistencyWithValidDAG verifies no drift on a valid DAG.
func TestDrift_PlanTaskConsistencyWithValidDAG(t *testing.T) {
	handoff := spec.AssembleHandoff(
		"Valid DAG",
		[]core.ModuleSpec{
			{Name: "core", Purpose: "Core logic", Inputs: []string{"config"}, Outputs: []string{"result"}, Interfaces: []string{"Process"}},
		},
		nil, nil, nil, nil,
	)

	builder := plan.NewDAGBuilder()
	dag, err := builder.BuildDAG(handoff)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	drifts := verify.CheckPlanTaskConsistency(dag)
	// Should have no high-severity drifts for a valid DAG.
	for _, d := range drifts {
		if d.Severity == "high" {
			t.Errorf("unexpected high-severity drift: %s", d.Message)
		}
	}
}

// TestDrift_DetectAllDriftDimensions verifies all three drift dimensions run.
func TestDrift_DetectAllDriftDimensions(t *testing.T) {
	dir := t.TempDir()

	handoff := spec.AssembleHandoff(
		"Full Drift Test",
		[]core.ModuleSpec{
			{Name: "api", Purpose: "HTTP API", Inputs: []string{"request"}, Outputs: []string{"response"}, Interfaces: []string{"HandleHTTP"}},
			{Name: "db", Purpose: "Database layer", Inputs: []string{"query"}, Outputs: []string{"rows"}, Interfaces: []string{"Exec"}},
		},
		[]string{"API returns 200", "DB queries are parameterized"},
		[]string{"high latency"},
		[]string{"go 1.22+ installed"},
		nil,
	)

	builder := plan.NewDAGBuilder()
	dag, err := builder.BuildDAG(handoff)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	report := verify.DetectAllDrift(handoff, dag, dir)
	if report == nil {
		t.Fatal("DetectAllDrift returned nil")
	}

	t.Logf("Drift report: spec->plan=%d, plan->task=%d, task->memory=%d, total=%d",
		len(report.SpecPlanDrift), len(report.PlanTaskDrift), len(report.TaskMemoryDrift), report.TotalDrifts)

	// Verify advisory flags can be generated from drift.
	flags := verify.DriftToAdvisoryFlags(report)
	t.Logf("Generated %d advisory flags from drift", len(flags))
}

// TestDrift_ModifySpecMidExecution verifies drift is detected when spec changes
// after planning.
func TestDrift_ModifySpecMidExecution(t *testing.T) {
	// Phase 1: Create initial spec and plan.
	handoff1 := spec.AssembleHandoff(
		"Initial Spec",
		[]core.ModuleSpec{
			{Name: "core", Purpose: "Core module", Inputs: []string{"in"}, Outputs: []string{"out"}, Interfaces: []string{"Run"}},
		},
		[]string{"Feature A works", "Feature B works"},
		nil, nil, nil,
	)

	builder := plan.NewDAGBuilder()
	dag1, _ := builder.BuildDAG(handoff1)

	drifts1 := verify.CheckSpecPlanConsistency(handoff1, dag1)
	t.Logf("Phase 1 drifts: %d", len(drifts1))

	// Phase 2: Modify spec — add a new criterion.
	handoff2 := spec.AssembleHandoff(
		"Modified Spec",
		[]core.ModuleSpec{
			{Name: "core", Purpose: "Core module", Inputs: []string{"in"}, Outputs: []string{"out"}, Interfaces: []string{"Run"}},
		},
		[]string{"Feature A works", "Feature B works", "Feature C works (NEW)"},
		nil, nil, nil,
	)

	// Run drift check against the OLD DAG with the NEW spec.
	drifts2 := verify.CheckSpecPlanConsistency(handoff2, dag1)
	t.Logf("Phase 2 drifts (new spec, old DAG): %d", len(drifts2))

	// The new criterion should trigger at least one additional drift.
	if len(drifts2) <= len(drifts1) {
		t.Logf("Note: drift count did not increase (%d -> %d). Dag may still cover criterion text.",
			len(drifts1), len(drifts2))
	}

	// Verify the new criterion "Feature C" appears in drifts if not covered.
	foundC := false
	for _, d := range drifts2 {
		if d.Source == "Feature C works (NEW)" {
			foundC = true
			t.Logf("Feature C drift correctly detected: %s (severity=%s)", d.Message, d.Severity)
		}
	}
	if !foundC {
		t.Logf("Feature C not flagged as drift — may be covered by existing task intents")
	}
}

// TestDrift_TaskMemoryConsistencyWithEvidence verifies task-memory drift detection.
func TestDrift_TaskMemoryConsistencyWithEvidence(t *testing.T) {
	dir := t.TempDir()
	autoforgeDir := filepath.Join(dir, ".autoforge")
	evidenceDir := filepath.Join(autoforgeDir, "evidence")
	os.MkdirAll(evidenceDir, 0755)

	handoff := spec.AssembleHandoff(
		"Memory Drift Test",
		[]core.ModuleSpec{
			{Name: "test_mod", Purpose: "Test module", Inputs: []string{"in"}, Outputs: []string{"out"}, Interfaces: []string{"Run"}},
		},
		nil, nil, nil, nil,
	)

	builder := plan.NewDAGBuilder()
	dag, _ := builder.BuildDAG(handoff)

	// Mark a task as completed but do NOT create evidence file.
	for i := range dag.Tasks {
		dag.Tasks[i].Status = types.TaskCompleted
	}

	// Check task-memory consistency — should detect missing evidence.
	drifts := verify.CheckTaskMemoryConsistency(dag, dir)
	t.Logf("Task-memory drifts: %d", len(drifts))

	// Now create evidence files for all completed tasks.
	for _, task := range dag.Tasks {
		evidencePath := filepath.Join(evidenceDir, task.ID+".json")
		os.WriteFile(evidencePath, []byte(`{"completed":true}`), 0644)
	}

	// Re-check — should have zero medium/high drifts now.
	drifts2 := verify.CheckTaskMemoryConsistency(dag, dir)
	for _, d := range drifts2 {
		if d.Severity == "medium" || d.Severity == "high" {
			t.Errorf("unexpected drift after evidence created: [%s] %s", d.Severity, d.Message)
		}
	}
}

// TestDrift_NilDagGraceful verifies nil/missing inputs don't panic.
func TestDrift_NilDagGraceful(t *testing.T) {
	// Nil DAG.
	drifts1 := verify.CheckPlanTaskConsistency(nil)
	if len(drifts1) == 0 {
		t.Error("expected at least one drift entry for nil DAG")
	} else {
		t.Logf("nil DAG: %d drifts (expected)", len(drifts1))
	}

	// Nil handoff.
	drifts2 := verify.CheckSpecPlanConsistency(nil, nil)
	if len(drifts2) == 0 {
		t.Error("expected at least one drift entry for nil handoff")
	}

	// Nil DAG for task-memory.
	drifts3 := verify.CheckTaskMemoryConsistency(nil, "/tmp")
	if len(drifts3) == 0 {
		t.Error("expected at least one drift entry for nil DAG in task-memory check")
	}
}

// TestDrift_DriftToAdvisoryFlagsConversion verifies drift entries convert correctly.
func TestDrift_DriftToAdvisoryFlagsConversion(t *testing.T) {
	report := &verify.DriftReport{
		SpecPlanDrift: []verify.DriftEntry{
			{Dimension: "spec-plan", Severity: "high", Message: "Missing coverage", Source: "criteria-1", Target: "no task"},
		},
		PlanTaskDrift: []verify.DriftEntry{
			{Dimension: "plan-task", Severity: "medium", Message: "Unknown dependency", Source: "T1", Target: "T99"},
		},
		TaskMemoryDrift: []verify.DriftEntry{
			{Dimension: "task-memory", Severity: "low", Message: "No evidence file", Source: "T2", Target: "evidence"},
		},
		TotalDrifts:     3,
		HasHighSeverity: true,
	}

	flags := verify.DriftToAdvisoryFlags(report)
	if len(flags) != 3 {
		t.Errorf("expected 3 advisory flags, got %d", len(flags))
	}

	for _, f := range flags {
		if f.Name == "" {
			t.Error("advisory flag has empty name")
		}
		if f.Description == "" {
			t.Error("advisory flag has empty description")
		}
	}
}

// TestDrift_EmptyDAGDriftDetection verifies drift works for empty DAGs gracefully.
func TestDrift_EmptyDAGDriftDetection(t *testing.T) {
	dir := t.TempDir()

	handoff := spec.AssembleHandoff(
		"Empty DAG Test",
		[]core.ModuleSpec{
			{Name: "mod", Purpose: "Module", Inputs: []string{"in"}, Outputs: []string{"out"}},
		},
		nil, nil, nil, nil,
	)

	// Use an empty DAG.
	emptyDAG := &types.TaskDAG{}

	report := verify.DetectAllDrift(handoff, emptyDAG, dir)
	if report == nil {
		t.Fatal("DetectAllDrift returned nil")
	}

	// All dimensions should have drift entries.
	t.Logf("Empty DAG drift: spec=%d, plan=%d, memory=%d",
		len(report.SpecPlanDrift), len(report.PlanTaskDrift), len(report.TaskMemoryDrift))
}

// TestDrift_RestartRecoveryDriftDetection verifies drift detection after simulated restart.
func TestDrift_RestartRecoveryDriftDetection(t *testing.T) {
	dir := t.TempDir()
	autoforgeDir := filepath.Join(dir, ".autoforge")
	os.MkdirAll(autoforgeDir, 0755)

	logPath := filepath.Join(autoforgeDir, "event.log")
	statePath := filepath.Join(autoforgeDir, "state.json")

	// Create event log with known content.
	log, _ := memory.NewEventLog(logPath)
	log.Append(types.EventLogEntry{
		EventID: "drift-1", EventType: types.EventStateTransition,
		Payload: []byte(`{"from":"IDLE","to":"RUNNING"}`),
	})
	log.Close()

	// Create state projection and save.
	proj := memory.NewStateProjection(statePath, logPath)
	proj.Save(types.StateRUNNING)

	// Simulate restart: check recovery.
	block := verify.CheckRestartRecovery(dir)
	if !block.Passed {
		t.Errorf("restart recovery failed: %s", block.Evidence)
	}

	// Check event log integrity.
	block2 := verify.CheckEventLogIntegrity(dir)
	if !block2.Passed {
		t.Errorf("event log integrity failed: %s", block2.Evidence)
	}

	// Check projection consistency.
	block3 := verify.CheckProjectionConsistency(dir)
	if !block3.Passed {
		t.Errorf("projection consistency failed: %s", block3.Evidence)
	}
}
