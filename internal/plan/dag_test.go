package plan

import (
	"fmt"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

func makeHandoff() *core.SpecHandoffPacket {
	return &core.SpecHandoffPacket{
		Goal: "Test project",
		Modules: []core.ModuleSpec{
			{Name: "core", Purpose: "state machine", Inputs: []string{}, Outputs: []string{"events"}, Interfaces: []string{"EventLogger"}},
			{Name: "memory", Purpose: "event log", Inputs: []string{"events"}, Outputs: []string{"log"}, Interfaces: []string{}},
		},
		AcceptanceCriteria: []string{"state machine transitions", "event log append"},
		Risks:              []string{"concurrency"},
		Assumptions:        []string{"single agent"},
	}
}

func TestBuildDAG(t *testing.T) {
	b := NewDAGBuilder()
	dag, err := b.BuildDAG(makeHandoff())
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}
	if len(dag.Tasks) < 2 {
		t.Errorf("expected >= 2 tasks, got %d", len(dag.Tasks))
	}
	if len(dag.TopoOrder) == 0 {
		t.Error("topo order is empty")
	}
}

func TestBuildDAG_EmptyModules(t *testing.T) {
	b := NewDAGBuilder()
	_, err := b.BuildDAG(&core.SpecHandoffPacket{Goal: "test"})
	if err == nil {
		t.Error("expected error for empty modules")
	}
}

func TestValidateDAG(t *testing.T) {
	b := NewDAGBuilder()
	dag, _ := b.BuildDAG(makeHandoff())
	report := b.ValidateDAG(dag)
	if report.Result != types.GateVERIFIED {
		t.Errorf("validate result = %v, want VERIFIED", report.Result)
	}
}

func TestActiveFrontier(t *testing.T) {
	b := NewDAGBuilder()
	dag, _ := b.BuildDAG(makeHandoff())
	frontier, err := b.ActiveFrontier(dag)
	if err != nil {
		t.Fatalf("ActiveFrontier: %v", err)
	}
	if len(frontier) < 1 {
		t.Error("frontier is empty")
	}
}

func TestActiveFrontier_Multiple(t *testing.T) {
	// Create a DAG with independent tasks (no edges) to test the 3-5 cap
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "A", ModuleArea: "a", Status: types.TaskPending},
			{ID: "T2", Intent: "B", ModuleArea: "b", Status: types.TaskPending},
			{ID: "T3", Intent: "C", ModuleArea: "c", Status: types.TaskPending},
			{ID: "T4", Intent: "D", ModuleArea: "d", Status: types.TaskPending},
		},
	}
	b := NewDAGBuilder()
	frontier, err := b.ActiveFrontier(dag)
	if err != nil {
		t.Fatalf("ActiveFrontier: %v", err)
	}
	if len(frontier) != 4 {
		t.Errorf("expected 4 frontier tasks, got %d", len(frontier))
	}
}

func TestActiveFrontier_EmptyDAG(t *testing.T) {
	b := NewDAGBuilder()
	_, err := b.ActiveFrontier(nil)
	if err == nil {
		t.Error("expected error for nil DAG")
	}
}

func TestTopologicalSort(t *testing.T) {
	tasks := []types.Task{
		{ID: "T1", Intent: "task1"},
		{ID: "T2", Intent: "task2"},
		{ID: "T3", Intent: "task3"},
	}
	edges := []types.Edge{
		{From: "T1", To: "T2", Type: "blocks"},
		{From: "T2", To: "T3", Type: "blocks"},
	}
	order, err := topologicalSort(tasks, edges)
	if err != nil {
		t.Fatalf("topologicalSort: %v", err)
	}
	if len(order) != 3 {
		t.Fatalf("expected 3 tasks in order, got %d", len(order))
	}
	// T1 must come before T2 which must come before T3
	pos := make(map[string]int)
	for i, id := range order {
		pos[id] = i
	}
	if pos["T1"] >= pos["T2"] {
		t.Error("T1 should come before T2")
	}
	if pos["T2"] >= pos["T3"] {
		t.Error("T2 should come before T3")
	}
}

func TestTopologicalSort_Cycle(t *testing.T) {
	tasks := []types.Task{
		{ID: "T1"}, {ID: "T2"}, {ID: "T3"},
	}
	edges := []types.Edge{
		{From: "T1", To: "T2", Type: "blocks"},
		{From: "T2", To: "T3", Type: "blocks"},
		{From: "T3", To: "T1", Type: "blocks"},
	}
	_, err := topologicalSort(tasks, edges)
	if err == nil {
		t.Error("expected error for cyclic DAG")
	}
}

func TestDAGDepthLimits(t *testing.T) {
	b := NewDAGBuilder()
	dag, err := b.BuildDAG(makeHandoff())
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}
	depth := computeDepth(dag)
	if depth > b.MaxLevels {
		t.Errorf("depth %d exceeds max %d", depth, b.MaxLevels)
	}
	cp := criticalPath(dag)
	if cp > b.CriticalPathMax {
		t.Errorf("critical path %d exceeds max %d", cp, b.CriticalPathMax)
	}
}

// TestBuildDAG_ModulesAndCriteria verifies that a spec with modules and
// acceptance criteria produces a valid DAG where each criterion becomes
// a task candidate.
func TestBuildDAG_ModulesAndCriteria(t *testing.T) {
	b := NewDAGBuilder()
	h := makeHandoff()
	// Add explicit acceptance criteria
	h.AcceptanceCriteria = []string{
		"state machine transitions pass",
		"event log append works",
		"concurrent access is safe",
	}
	dag, err := b.BuildDAG(h)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}
	if len(dag.Tasks) == 0 {
		t.Error("expected non-empty DAG")
	}
	if len(dag.TopoOrder) == 0 {
		t.Error("expected topological ordering")
	}

	// Each criterion should have at least one task referencing it
	for _, criterion := range h.AcceptanceCriteria {
		found := false
		for _, task := range dag.Tasks {
			if strings.Contains(task.Intent, criterion) || strings.Contains(task.CompletionCheck, criterion) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("criterion %q not covered by any task", criterion)
		}
	}
}

// TestBuildDAG_CrossModuleDeps verifies that modules with cross-module
// interfaces (Inputs/Outputs) produce correct dependency edges.
func TestBuildDAG_CrossModuleDeps(t *testing.T) {
	b := NewDAGBuilder()
	h := &core.SpecHandoffPacket{
		Goal: "Test cross-module deps",
		Modules: []core.ModuleSpec{
			{Name: "producer", Purpose: "produce data", Inputs: []string{}, Outputs: []string{"data"}, Interfaces: []string{}},
			{Name: "consumer", Purpose: "consume data", Inputs: []string{"data"}, Outputs: []string{}, Interfaces: []string{}},
		},
	}
	dag, err := b.BuildDAG(h)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	// There should be at least one edge from a producer task to a consumer task
	hasCrossEdge := false
	for _, e := range dag.Edges {
		// Check if From is a producer task and To is a consumer task
		fromProducer := false
		toConsumer := false
		for _, t := range dag.Tasks {
			if t.ID == e.From && t.ModuleArea == "producer" {
				fromProducer = true
			}
			if t.ID == e.To && t.ModuleArea == "consumer" {
				toConsumer = true
			}
		}
		if fromProducer && toConsumer {
			hasCrossEdge = true
			break
		}
	}
	if !hasCrossEdge {
		t.Error("expected at least one cross-module edge from producer to consumer")
	}
}

// TestBuildDAG_VagueSpec verifies that a spec with unresolved/vague risks
// produces spike or human-decision tasks.
func TestBuildDAG_VagueSpec(t *testing.T) {
	b := NewDAGBuilder()
	h := &core.SpecHandoffPacket{
		Goal: "Vague project",
		Modules: []core.ModuleSpec{
			{Name: "core", Purpose: "unknown", Inputs: []string{}, Outputs: []string{}, Interfaces: []string{}},
		},
		// One vague risk (→ spike), one generic risk (→ human-decision),
		// one high-risk keyword (→ gated)
		Risks: []string{
			"uncertain performance impact",       // vague → spike
			"user acceptance unclear",            // vague → spike
			"team bandwidth availability",        // generic → human-decision
		},
		Unresolved: []string{"What database to use"},
	}
	dag, err := b.BuildDAG(h)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	hasSpike := false
	hasDecision := false
	for _, task := range dag.Tasks {
		if strings.Contains(task.Intent, "[SPIKE]") || strings.Contains(task.Intent, "Spike:") {
			hasSpike = true
		}
		if strings.Contains(task.Intent, "[DECISION]") {
			hasDecision = true
		}
	}
	if !hasSpike {
		t.Error("expected at least one spike task for vague risks")
	}
	if !hasDecision {
		t.Error("expected at least one human-decision task for generic risks")
	}
}

// TestBuildDAG_CycleRejected verifies that a DAG with cycles is rejected.
// This is tested via topologicalSort directly (which is the cycle-detection
// mechanism used by BuildDAG).
func TestBuildDAG_CycleRejected(t *testing.T) {
	// The existing TestTopologicalSort_Cycle already tests topologicalSort.
	// Verify that ValidateDAG rejects a cyclic DAG.
	b := NewDAGBuilder()
	cyclic := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "task1", CompletionCheck: "ok", RiskLevel: "low"},
			{ID: "T2", Intent: "task2", CompletionCheck: "ok", RiskLevel: "low"},
			{ID: "T3", Intent: "task3", CompletionCheck: "ok", RiskLevel: "low"},
		},
		Edges: []types.Edge{
			{From: "T1", To: "T2", Type: "blocks"},
			{From: "T2", To: "T3", Type: "blocks"},
			{From: "T3", To: "T1", Type: "blocks"}, // cycle
		},
	}
	report := b.ValidateDAG(cyclic)
	// ValidateDAG should fail on a cyclic DAG
	found := false
	for _, c := range report.HardBlocks {
		if !c.Passed {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected ValidateDAG to reject cyclic DAG")
	}
}

// TestDAGExceedsDepthOrCriticalPath verifies that a DAG exceeding depth or
// critical path limits is flagged by ValidateDAG.
func TestDAGExceedsDepthOrCriticalPath(t *testing.T) {
	b := NewDAGBuilder()
	// Build a deep, linear DAG with 6 tasks (depth 5) to exceed MaxDAGDepth=4
	var tasks []types.Task
	var edges []types.Edge
	for i := 1; i <= 6; i++ {
		tasks = append(tasks, types.Task{
			ID:              fmt.Sprintf("T%d", i),
			Intent:          fmt.Sprintf("task%d", i),
			CompletionCheck: "check",
			RiskLevel:       "low",
		})
		if i > 1 {
			edges = append(edges, types.Edge{
				From: fmt.Sprintf("T%d", i-1),
				To:   fmt.Sprintf("T%d", i),
				Type: "blocks",
			})
		}
	}
	dag := &types.TaskDAG{Tasks: tasks, Edges: edges}
	report := b.ValidateDAG(dag)

	// ValidateDAG delegates to ValidateDAGConstraints which returns
	// a single "DAG Constraints" block on failure.
	hasFailure := false
	for _, c := range report.HardBlocks {
		if !c.Passed {
			hasFailure = true
			break
		}
	}
	if !hasFailure {
		t.Error("expected DAG to be flagged for exceeding constraints")
	}
}
