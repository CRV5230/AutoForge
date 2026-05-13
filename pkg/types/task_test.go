package types

import "testing"

func TestActiveFrontier_AllPendingNoEdges(t *testing.T) {
	dag := &TaskDAG{
		Tasks: []Task{
			{ID: "T1", Intent: "task 1", Status: TaskPending},
			{ID: "T2", Intent: "task 2", Status: TaskPending},
			{ID: "T3", Intent: "task 3", Status: TaskPending},
		},
	}
	frontier := dag.ActiveFrontier(nil)
	if len(frontier) != 3 {
		t.Errorf("expected 3 frontier tasks, got %d", len(frontier))
	}
}

func TestActiveFrontier_BlockedByEdge(t *testing.T) {
	dag := &TaskDAG{
		Tasks: []Task{
			{ID: "T1", Intent: "task 1", Status: TaskPending},
			{ID: "T2", Intent: "task 2", Status: TaskPending},
		},
		Edges: []Edge{
			{From: "T1", To: "T2", Type: "blocks"},
		},
	}
	frontier := dag.ActiveFrontier(nil)
	if len(frontier) != 1 {
		t.Errorf("expected 1 frontier task, got %d", len(frontier))
	}
	if frontier[0].ID != "T1" {
		t.Errorf("expected T1 in frontier, got %s", frontier[0].ID)
	}
}

func TestActiveFrontier_CompletedUnblocks(t *testing.T) {
	dag := &TaskDAG{
		Tasks: []Task{
			{ID: "T1", Intent: "task 1", Status: TaskCompleted},
			{ID: "T2", Intent: "task 2", Status: TaskPending},
		},
		Edges: []Edge{
			{From: "T1", To: "T2", Type: "blocks"},
		},
	}
	// T1 is both completed in status and in the completed list
	frontier := dag.ActiveFrontier([]string{"T1"})
	if len(frontier) != 1 {
		t.Errorf("expected 1 frontier task after T1 completed, got %d", len(frontier))
	}
	if frontier[0].ID != "T2" {
		t.Errorf("expected T2 in frontier after T1 completed, got %s", frontier[0].ID)
	}
}

func TestActiveFrontier_SkipCompleted(t *testing.T) {
	dag := &TaskDAG{
		Tasks: []Task{
			{ID: "T1", Intent: "task 1", Status: TaskCompleted},
			{ID: "T2", Intent: "task 2", Status: TaskPending},
		},
	}
	frontier := dag.ActiveFrontier(nil)
	if len(frontier) != 1 {
		t.Errorf("expected 1 frontier task, got %d", len(frontier))
	}
}

func TestActiveFrontier_NilDAG(t *testing.T) {
	var dag *TaskDAG
	frontier := dag.ActiveFrontier(nil)
	if frontier != nil {
		t.Error("expected nil frontier for nil DAG")
	}
}

func TestActiveFrontier_EmptyDAG(t *testing.T) {
	dag := &TaskDAG{}
	frontier := dag.ActiveFrontier(nil)
	if frontier != nil {
		t.Error("expected nil frontier for empty DAG")
	}
}

func TestActiveFrontier_DiamondDependency(t *testing.T) {
	dag := &TaskDAG{
		Tasks: []Task{
			{ID: "T1", Intent: "start", Status: TaskPending},
			{ID: "T2", Intent: "left", Status: TaskPending},
			{ID: "T3", Intent: "right", Status: TaskPending},
			{ID: "T4", Intent: "merge", Status: TaskPending},
		},
		Edges: []Edge{
			{From: "T1", To: "T2", Type: "blocks"},
			{From: "T1", To: "T3", Type: "blocks"},
			{From: "T2", To: "T4", Type: "blocks"},
			{From: "T3", To: "T4", Type: "blocks"},
		},
	}
	// Initially only T1 is runnable
	frontier := dag.ActiveFrontier(nil)
	if len(frontier) != 1 || frontier[0].ID != "T1" {
		t.Errorf("expected only T1, got %d tasks", len(frontier))
	}
	// After T1 completes, T2 and T3 both runnable
	dag.Tasks[0].Status = TaskCompleted
	frontier = dag.ActiveFrontier([]string{"T1"})
	if len(frontier) != 2 {
		t.Errorf("expected 2 tasks after T1, got %d", len(frontier))
	}
	// After T1+T2 completes, T3 is still runnable (T4 blocked by T3)
	dag.Tasks[1].Status = TaskCompleted
	frontier = dag.ActiveFrontier([]string{"T1", "T2"})
	if len(frontier) != 1 || frontier[0].ID != "T3" {
		t.Errorf("expected only T3, got %d tasks", len(frontier))
	}
	// All three complete -> T4 available
	dag.Tasks[2].Status = TaskCompleted
	frontier = dag.ActiveFrontier([]string{"T1", "T2", "T3"})
	if len(frontier) != 1 || frontier[0].ID != "T4" {
		t.Errorf("expected only T4, got %d tasks", len(frontier))
	}
}
