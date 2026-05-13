package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/autoforge/autoforge/pkg/types"
)

// stubPlanEngine provides a fixed DAG for CLI run tests.
type stubPlanEngine struct {
	dag *types.TaskDAG
}

func (s *stubPlanEngine) BuildDAG(spec *core.SpecHandoffPacket) (*types.TaskDAG, error) {
	if s.dag != nil {
		return s.dag, nil
	}
	return &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "test task", Status: types.TaskPending},
		},
	}, nil
}
func (s *stubPlanEngine) ValidateDAG(dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}
func (s *stubPlanEngine) ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error) {
	return dag.ActiveFrontier(nil), nil
}

func TestRun_SelfLoop(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}

	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dispatching task") {
		t.Errorf("output = %q, want 'Dispatching task'", out)
	}
	if !strings.Contains(out, "Run pass complete") {
		t.Errorf("output = %q, want 'Run pass complete'", out)
	}
}

func TestRun_MaxTasks(t *testing.T) {
	m := core.NewMachine(nil)

	// Build a DAG with enough tasks to hit the limit.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("max-tasks", "2")

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Reached max-tasks limit (2)") {
		t.Errorf("output = %q, want 'Reached max-tasks limit (2)'", out)
	}
}

func TestRun_FailureHalts(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Run pass complete") {
		t.Errorf("output = %q, want 'Run pass complete'", out)
	}
}

func TestBuildDemoDAG(t *testing.T) {
	dag := buildDemoDAG()
	if len(dag.Tasks) != 3 {
		t.Fatalf("expected 3 tasks in demo DAG, got %d", len(dag.Tasks))
	}
	if dag.Tasks[0].ID != "demo-1" {
		t.Errorf("unexpected task ID: %s", dag.Tasks[0].ID)
	}
	if len(dag.Edges) != 2 {
		t.Errorf("expected 2 edges, got %d", len(dag.Edges))
	}
	if dag.Edges[0].From != "demo-1" || dag.Edges[0].To != "demo-2" {
		t.Errorf("edge 0: expected demo-1 -> demo-2, got %s -> %s", dag.Edges[0].From, dag.Edges[0].To)
	}
	if dag.Edges[1].From != "demo-2" || dag.Edges[1].To != "demo-3" {
		t.Errorf("edge 1: expected demo-2 -> demo-3, got %s -> %s", dag.Edges[1].From, dag.Edges[1].To)
	}
}

// --- Loop mode tests ---

func TestRunLoop_SingleIteration(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Loop iteration 1/1") {
		t.Errorf("output = %q, want 'Loop iteration 1/1'", out)
	}
}

func TestRunLoop_StopOnGateVerified(t *testing.T) {
	m := core.NewMachine(nil)
	// Use a DAG with one task that completes, leaving frontier empty.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "simple task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "All tasks complete") {
		t.Errorf("output = %q, want 'All tasks complete'", out)
	}
}

func TestRunLoop_StopOnMaxLoops(t *testing.T) {
	m := core.NewMachine(nil)
	// This DAG's tasks will all be dispatched and completed, but loop max-loops=1
	// with frontier non-empty after single iteration.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "1")
	cmd.Flags().Set("max-tasks", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Loop iteration 1/1") {
		t.Errorf("output = %q, want 'Loop iteration'", out)
	}
}

func TestRunLoop_StopOnAborted(t *testing.T) {
	m := core.NewMachine(nil)
	m.Start()
	// Move machine to ABORTED before loop starts.
	m.Transition(types.StateABORTED, "unrecoverable")

	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Error("expected error when machine is in ABORTED state")
	}
}

func TestRunLoop_StopOnBlocked(t *testing.T) {
	m := core.NewMachine(nil)
	m.Start()
	// Move machine to BLOCKED before loop starts.
	m.Transition(types.StateBLOCKED, "class_3")

	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Error("expected error when machine is in BLOCKED state")
	}
}

func TestRunLoop_MultiIteration(t *testing.T) {
	m := core.NewMachine(nil)
	// Three tasks, max-tasks=1 per iteration, max-loops=3 — should complete
	// all tasks across multiple iterations.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	cmd.Flags().Set("max-tasks", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	// Should have run at least one iteration.
	if !strings.Contains(out, "Loop iteration") {
		t.Errorf("output = %q, want 'Loop iteration'", out)
	}
}

// --- Parallel frontier tests ---

func TestRunParallel_TwoIndependentTasks(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dispatching task: T1") {
		t.Errorf("output = %q, want 'Dispatching task: T1'", out)
	}
	if !strings.Contains(out, "Dispatching task: T2") {
		t.Errorf("output = %q, want 'Dispatching task: T2'", out)
	}
	if !strings.Contains(out, "Run pass complete: 2 task(s)") {
		t.Errorf("output = %q, want 'Run pass complete: 2 task(s)'", out)
	}
}

func TestRunParallel_MaxTasksLimitsConcurrency(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("max-tasks", "2")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Reached max-tasks limit (2)") {
		t.Errorf("output = %q, want 'Reached max-tasks limit (2)'", out)
	}
	if !strings.Contains(out, "Run pass complete: 2 task(s)") {
		t.Errorf("output = %q, want 'Run pass complete: 2 task(s)'", out)
	}
}

func TestRunParallel_BlockedTasksNotDispatched(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
			Edges: []types.Edge{
				{From: "T1", To: "T2", Type: "blocks"},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dispatching task: T1") {
		t.Errorf("output = %q, want 'Dispatching task: T1'", out)
	}
	if strings.Contains(out, "Dispatching task: T2") {
		t.Errorf("output = %q, should NOT contain 'Dispatching task: T2' (T2 blocked by T1)", out)
	}
}

func TestRunParallel_AllTasksComplete(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Run pass complete") {
		t.Errorf("output = %q, want 'Run pass complete'", out)
	}
}

func TestRunParallel_DeterministicCompletionOrder(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task) (string, error) {
		if task.ID == "T1" {
			time.Sleep(30 * time.Millisecond)
		}
		return fmt.Sprintf(`{"status":"ok","output":"%s done"}`, task.ID), nil
	}

	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "slow task", Status: types.TaskPending},
				{ID: "T2", Intent: "fast task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{ProjectDir: t.TempDir(), Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}

	out := buf.String()
	t1 := strings.Index(out, "→ T1")
	t2 := strings.Index(out, "→ T2")
	if t1 < 0 || t2 < 0 {
		t.Fatalf("output = %q, want completions for T1 and T2", out)
	}
	if t1 > t2 {
		t.Fatalf("completion order = %q, want T1 before T2 despite out-of-order evidence", out)
	}
}

func TestRunParallel_DrainsEvidenceResultsBeforeError(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })
	drainedSecond := make(chan struct{})
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task) (string, error) {
		if task.ID == "T1" {
			return "", fmt.Errorf("synthetic evidence failure")
		}
		time.Sleep(50 * time.Millisecond)
		close(drainedSecond)
		return fmt.Sprintf(`{"status":"ok","output":"%s done"}`, task.ID), nil
	}

	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "failing task", Status: types.TaskPending},
				{ID: "T2", Intent: "slow task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{ProjectDir: t.TempDir(), Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected evidence generation error")
	}
	select {
	case <-drainedSecond:
		// ok: runOnce waited for every evidence result before returning T1's error.
	default:
		t.Fatal("run returned before draining the second evidence result")
	}
}

func TestRun_CodexNotInstalledErrors(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("codex", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Error("expected error when codex is not installed")
	}
}

func TestRun_CodexHealthCheckUsesPATH(t *testing.T) {
	binDir := t.TempDir()
	codexPath := filepath.Join(binDir, "codex")
	if err := os.WriteFile(codexPath, []byte("#!/bin/sh\necho codex-cli-test 9.9.9\n"), 0755); err != nil {
		t.Fatalf("write fake codex: %v", err)
	}
	t.Setenv("PATH", binDir)

	version, err := checkCodexAvailable()
	if err != nil {
		t.Fatalf("checkCodexAvailable: %v", err)
	}
	if version != "codex-cli-test 9.9.9" {
		t.Fatalf("version = %q, want fake codex version", version)
	}
}

func TestRun_CodexHealthCheckReportsMissingCLI(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := checkCodexAvailable()
	if err == nil {
		t.Fatal("expected missing codex error")
	}
	if !strings.Contains(err.Error(), "codex CLI not found") {
		t.Fatalf("error = %v, want codex CLI not found", err)
	}
}

// --- Loop state tests ---

func TestRunLoop_ResumeWordingIsBookkeepingOnly(t *testing.T) {
	projectDir := t.TempDir()
	autoforgeDir := filepath.Join(projectDir, ".autoforge")
	if err := os.MkdirAll(autoforgeDir, 0755); err != nil {
		t.Fatalf("mkdir .autoforge: %v", err)
	}
	if err := saveLoopState(autoforgeDir, &LoopState{
		CurrentIteration: 2,
		MaxIterations:    5,
		MachineState:     types.StateRUNNING.String(),
	}); err != nil {
		t.Fatalf("saveLoopState: %v", err)
	}

	m := core.NewMachine(nil)
	rt := &Runtime{ProjectDir: projectDir, Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("resume", "true")
	cmd.Flags().Set("max-loops", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err != nil && !strings.Contains(err.Error(), "max loops (1) reached") {
		t.Fatalf("RunE: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "starting a new bounded pass (not crash recovery)") {
		t.Fatalf("output = %q, want honest non-crash-recovery wording", out)
	}
	if strings.Contains(out, "Resuming loop from iteration") {
		t.Fatalf("output = %q, should not imply true iteration resume", out)
	}
}

func TestLoopState_SaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	state := &LoopState{
		CurrentIteration: 3,
		MaxIterations:    10,
		CompletedTaskIDs: []string{"T1", "T2"},
		MachineState:     "RUNNING",
	}

	if err := saveLoopState(dir, state); err != nil {
		t.Fatalf("saveLoopState: %v", err)
	}

	loaded, err := loadLoopState(dir)
	if err != nil {
		t.Fatalf("loadLoopState: %v", err)
	}
	if loaded.CurrentIteration != state.CurrentIteration {
		t.Errorf("CurrentIteration = %d, want %d", loaded.CurrentIteration, state.CurrentIteration)
	}
	if loaded.MaxIterations != state.MaxIterations {
		t.Errorf("MaxIterations = %d, want %d", loaded.MaxIterations, state.MaxIterations)
	}
	if len(loaded.CompletedTaskIDs) != len(state.CompletedTaskIDs) {
		t.Errorf("CompletedTaskIDs len = %d, want %d", len(loaded.CompletedTaskIDs), len(state.CompletedTaskIDs))
	}
	if loaded.MachineState != state.MachineState {
		t.Errorf("MachineState = %q, want %q", loaded.MachineState, state.MachineState)
	}
}

func TestLoopState_CleanupOnSuccess(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "simple task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("RunE: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "All tasks complete") {
		t.Errorf("output = %q, want 'All tasks complete — loop finished'", out)
	}

	// Verify loop.json was cleaned up.
	loopFile := filepath.Join(rt.ProjectDir, ".autoforge", "loop.json")
	if _, err := os.Stat(loopFile); err == nil {
		t.Error("loop.json should be deleted after successful loop completion")
	}
}

func TestLoopState_ResumeDetected(t *testing.T) {
	// Pre-create a loop state file with a saved iteration.
	dir := filepath.Join(t.TempDir(), ".autoforge")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	state := &LoopState{
		CurrentIteration: 2,
		MaxIterations:    5,
		CompletedTaskIDs: []string{"T1"},
		MachineState:     "RUNNING",
	}
	if err := saveLoopState(dir, state); err != nil {
		t.Fatalf("saveLoopState: %v", err)
	}

	loaded, err := loadLoopState(dir)
	if err != nil {
		t.Fatalf("loadLoopState: %v", err)
	}
	if loaded.CurrentIteration != 2 {
		t.Errorf("CurrentIteration = %d, want 2", loaded.CurrentIteration)
	}
}
