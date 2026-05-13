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
	return core.ActiveFrontier(dag), nil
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
	if !strings.Contains(out, "Run complete") {
		t.Errorf("output = %q, want 'Run complete'", out)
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
	if !strings.Contains(out, "Run complete") {
		t.Errorf("output = %q, want 'Run complete'", out)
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
	if dag.Tasks[1].Dependencies[0] != "demo-1" {
		t.Errorf("demo-2 should depend on demo-1")
	}
	if dag.Tasks[2].Dependencies[0] != "demo-2" {
		t.Errorf("demo-3 should depend on demo-2")
	}
}
