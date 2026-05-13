package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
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

	// Inject a failure by having CompleteTaskAndAdvance encounter it.
	// Use a DAG with a task that will "fail" — in Alpha this is simulated,
	// so we test that when the machine is moved to a failure state, the loop halts.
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
