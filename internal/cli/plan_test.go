package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// testSpecEngine implements core.SpecEngine for plan CLI tests.
type testSpecEngine struct {
	handoff *core.SpecHandoffPacket
}

func (s *testSpecEngine) RunInterview() (*core.SpecHandoffPacket, error) { return s.handoff, nil }
func (s *testSpecEngine) ReadinessGate(sp *core.SpecHandoffPacket) *types.GateReport {
	return &types.GateReport{}
}
func (s *testSpecEngine) HandoffPacket() (*core.SpecHandoffPacket, error) { return s.handoff, nil }
func (s *testSpecEngine) Ask(q, a string) bool                            { return false }
func (s *testSpecEngine) RoundCount() int                                 { return 0 }
func (s *testSpecEngine) Convergence() bool                               { return false }

// testPlanEngine implements core.PlanEngine for plan CLI tests.
type testPlanEngine struct {
	dag     *types.TaskDAG
	buildOK bool
}

func (p *testPlanEngine) BuildDAG(sp *core.SpecHandoffPacket) (*types.TaskDAG, error) {
	if p.buildOK {
		return p.dag, nil
	}
	return nil, nil
}
func (p *testPlanEngine) ValidateDAG(dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}
func (p *testPlanEngine) ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error) {
	return nil, nil
}

func TestPlanCmd_NoHandoff(t *testing.T) {
	rt := &Runtime{
		SpecEngine: &testSpecEngine{handoff: nil},
		PlanEngine: &testPlanEngine{},
	}
	cmd := NewPlanCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No spec handoff available") {
		t.Errorf("expected 'No spec handoff', got: %s", out)
	}
}

func TestPlanCmd_BuildsDAG(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "test task", Status: types.TaskPending},
			{ID: "T2", Intent: "second task", Status: types.TaskPending},
		},
	}
	handoff := &core.SpecHandoffPacket{
		Goal: "test",
		Modules: []core.ModuleSpec{
			{Name: "core", Purpose: "test module"},
		},
	}
	rt := &Runtime{
		SpecEngine: &testSpecEngine{handoff: handoff},
		PlanEngine: &testPlanEngine{buildOK: true, dag: dag},
	}
	cmd := NewPlanCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Plan built") {
		t.Errorf("expected 'Plan built', got: %s", out)
	}
	if !strings.Contains(out, "2 tasks") {
		t.Errorf("expected '2 tasks', got: %s", out)
	}
}

func TestPlanCmd_BuildFails(t *testing.T) {
	handoff := &core.SpecHandoffPacket{
		Goal: "test",
		Modules: []core.ModuleSpec{
			{Name: "core", Purpose: "test"},
		},
	}
	rt := &Runtime{
		SpecEngine: &testSpecEngine{handoff: handoff},
		PlanEngine: &testPlanEngine{buildOK: false, dag: nil},
	}
	cmd := NewPlanCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No DAG produced") && !strings.Contains(out, "Plan build failed") {
		t.Errorf("expected 'No DAG produced' or 'Plan build failed', got: %s", out)
	}
}
