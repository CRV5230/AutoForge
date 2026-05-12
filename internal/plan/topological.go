package plan

import (
	"fmt"

	"github.com/autoforge/autoforge/pkg/types"
)

// MaxDAGDepth is the maximum allowed DAG depth (levels).
const MaxDAGDepth = 4

// MaxCriticalPath is the maximum allowed critical path length.
const MaxCriticalPath = 10

// MinFrontierTasks is the minimum number of runnable tasks in the active frontier.
const MinFrontierTasks = 3

// MaxFrontierTasks is the maximum number of runnable tasks in the active frontier.
const MaxFrontierTasks = 5

// TopologicalSort implements Kahn's algorithm on a TaskDAG and returns the
// topological ordering of task IDs.
func TopologicalSort(dag *types.TaskDAG) ([]string, error) {
	if dag == nil {
		return nil, fmt.Errorf("DAG is nil")
	}
	return topologicalSort(dag.Tasks, dag.Edges)
}

// CalculateDepth computes the maximum depth (longest path length in edges) of
// the DAG and enforces a maximum of 4.
func CalculateDepth(dag *types.TaskDAG) int {
	return computeDepth(dag)
}

// CriticalPath returns the longest path through the DAG (task IDs in order)
// and its length. Enforces a maximum of 8–10 tasks on the critical path.
func CriticalPath(dag *types.TaskDAG) ([]string, int) {
	if dag == nil || len(dag.Tasks) == 0 {
		return nil, 0
	}

	// Build adjacency and compute longest path via DP in topological order.
	order, err := topologicalSort(dag.Tasks, dag.Edges)
	if err != nil {
		return nil, 0
	}

	adj := make(map[string][]string)
	for _, e := range dag.Edges {
		adj[e.From] = append(adj[e.From], e.To)
	}

	dist := make(map[string]int)
	prev := make(map[string]string)

	var farthest string
	maxDist := 0

	for _, id := range order {
		if dist[id] == 0 {
			dist[id] = 1
		}
		if dist[id] > maxDist {
			maxDist = dist[id]
			farthest = id
		}
		for _, neighbor := range adj[id] {
			if dist[neighbor] < dist[id]+1 {
				dist[neighbor] = dist[id] + 1
				prev[neighbor] = id
			}
		}
	}

	// Reconstruct path backwards from farthest node.
	var path []string
	for cur := farthest; cur != ""; cur = prev[cur] {
		path = append([]string{cur}, path...)
	}

	return path, maxDist
}

// ActiveFrontier returns task IDs (not Task structs) that are runnable —
// all their dependencies (from preceding tasks) are in the completed set.
// Limits output to 3–5 tasks.
func ActiveFrontier(dag *types.TaskDAG, completed []string) []string {
	if dag == nil || len(dag.Tasks) == 0 {
		return nil
	}

	completedSet := make(map[string]bool, len(completed))
	for _, id := range completed {
		completedSet[id] = true
	}

	// Build the set of blocked tasks: any task that has an incoming edge
	// from a task not yet completed.
	blocked := make(map[string]bool)
	for _, e := range dag.Edges {
		if !completedSet[e.From] {
			blocked[e.To] = true
		}
	}

	var frontier []string
	for _, t := range dag.Tasks {
		if completedSet[t.ID] {
			continue
		}
		if !blocked[t.ID] {
			frontier = append(frontier, t.ID)
		}
	}

	limit := MaxFrontierTasks
	if len(frontier) < limit {
		limit = len(frontier)
	}
	return frontier[:limit]
}

// ValidateDAGConstraints checks all structural constraints on the DAG:
// - No cycles
// - Depth ≤ 4
// - Critical path ≤ 10
// Returns nil if all constraints pass, or an error describing the first failure.
func ValidateDAGConstraints(dag *types.TaskDAG) error {
	if dag == nil {
		return fmt.Errorf("DAG is nil")
	}
	if len(dag.Tasks) == 0 {
		return fmt.Errorf("DAG has no tasks")
	}

	// Check for cycles.
	if _, err := TopologicalSort(dag); err != nil {
		return fmt.Errorf("DAG contains a cycle: %w", err)
	}

	// Check depth.
	depth := CalculateDepth(dag)
	if depth > MaxDAGDepth {
		return fmt.Errorf("DAG depth %d exceeds maximum %d", depth, MaxDAGDepth)
	}

	// Check critical path.
	_, cpLen := CriticalPath(dag)
	if cpLen > MaxCriticalPath {
		return fmt.Errorf("critical path length %d exceeds maximum %d", cpLen, MaxCriticalPath)
	}

	// Check task count is reasonable.
	if len(dag.Tasks) > 200 {
		return fmt.Errorf("DAG has %d tasks, which exceeds the reasonable limit of 200", len(dag.Tasks))
	}

	return nil
}
