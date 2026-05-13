package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// DriftReport holds the results of multi-dimensional consistency checks.
type DriftReport struct {
	SpecPlanDrift   []DriftEntry `json:"spec_plan_drift"`
	PlanTaskDrift   []DriftEntry `json:"plan_task_drift"`
	TaskMemoryDrift []DriftEntry `json:"task_memory_drift"`
	TotalDrifts     int          `json:"total_drifts"`
	HasHighSeverity bool         `json:"has_high_severity"`
}

// DriftEntry represents a single detected inconsistency.
type DriftEntry struct {
	Dimension string `json:"dimension"` // "spec-plan", "plan-task", "task-memory"
	Severity  string `json:"severity"`  // "low", "medium", "high"
	Message   string `json:"message"`
	Source    string `json:"source"` // The spec criterion, task ID, or memory key
	Target    string `json:"target"` // What was expected or missing
}

// CheckSpecPlanConsistency verifies every acceptance criterion in the spec is
// traced to at least one task in the DAG. Returns a drift report entry for any
// criterion not covered.
func CheckSpecPlanConsistency(handoff *core.SpecHandoffPacket, dag *types.TaskDAG) []DriftEntry {
	var drifts []DriftEntry

	if handoff == nil || dag == nil {
		drifts = append(drifts, DriftEntry{
			Dimension: "spec-plan",
			Severity:  "medium",
			Message:   "Cannot check spec-plan consistency: missing handoff or DAG",
			Source:    "spec",
			Target:    "plan",
		})
		return drifts
	}

	for _, criterion := range handoff.AcceptanceCriteria {
		found := false
		for _, task := range dag.Tasks {
			if strings.Contains(task.Intent, criterion) || strings.Contains(task.CompletionCheck, criterion) {
				found = true
				break
			}
		}
		if !found {
			drifts = append(drifts, DriftEntry{
				Dimension: "spec-plan",
				Severity:  "high",
				Message:   fmt.Sprintf("Acceptance criterion %q not covered by any task", criterion),
				Source:    criterion,
				Target:    "no matching task",
			})
		}
	}

	// Check modules.
	for _, mod := range handoff.Modules {
		hasTask := false
		for _, task := range dag.Tasks {
			if task.ModuleArea == mod.Name {
				hasTask = true
				break
			}
		}
		if !hasTask {
			drifts = append(drifts, DriftEntry{
				Dimension: "spec-plan",
				Severity:  "low",
				Message:   fmt.Sprintf("Module %q has no tasks assigned", mod.Name),
				Source:    mod.Name,
				Target:    "no matching task by ModuleArea",
			})
		}
	}

	return drifts
}

// CheckPlanTaskConsistency verifies that every task in the DAG references valid
// dependencies and has a non-empty intent.
func CheckPlanTaskConsistency(dag *types.TaskDAG) []DriftEntry {
	var drifts []DriftEntry

	if dag == nil || len(dag.Tasks) == 0 {
		drifts = append(drifts, DriftEntry{
			Dimension: "plan-task",
			Severity:  "medium",
			Message:   "Cannot check plan-task consistency: empty or nil DAG",
			Source:    "plan",
			Target:    "tasks",
		})
		return drifts
	}

	taskIDs := make(map[string]bool)
	for _, t := range dag.Tasks {
		if t.ID == "" {
			drifts = append(drifts, DriftEntry{
				Dimension: "plan-task",
				Severity:  "high",
				Message:   "Task with empty ID found",
				Source:    "plan",
				Target:    "task validation",
			})
			continue
		}
		taskIDs[t.ID] = true
	}

	for _, t := range dag.Tasks {
		if t.ID == "" {
			continue
		}
		if t.Intent == "" {
			drifts = append(drifts, DriftEntry{
				Dimension: "plan-task",
				Severity:  "high",
				Message:   fmt.Sprintf("Task %q has empty intent", t.ID),
				Source:    t.ID,
				Target:    "intent required",
			})
		}
		// Edge-based dependency validation.
		for _, e := range dag.Edges {
			if e.To == t.ID {
				if !taskIDs[e.From] {
					drifts = append(drifts, DriftEntry{
						Dimension: "plan-task",
						Severity:  "high",
						Message:   fmt.Sprintf("Task %q depends on unknown task %q", t.ID, e.From),
						Source:    t.ID,
						Target:    e.From,
					})
				}
			}
		}
	}

	return drifts
}

// CheckTaskMemoryConsistency verifies that task states in the DAG align with
// evidence found in the event log and evidence directory.
func CheckTaskMemoryConsistency(dag *types.TaskDAG, root string) []DriftEntry {
	var drifts []DriftEntry

	if dag == nil || len(dag.Tasks) == 0 {
		drifts = append(drifts, DriftEntry{
			Dimension: "task-memory",
			Severity:  "low",
			Message:   "No DAG tasks to check against memory",
			Source:    "DAG",
			Target:    "memory",
		})
		return drifts
	}

	evidencePath := filepath.Join(root, ".autoforge", "evidence")
	evidenceEntries, _ := os.ReadDir(evidencePath)
	evidenceMap := make(map[string]bool)
	for _, e := range evidenceEntries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			evidenceMap[strings.TrimSuffix(e.Name(), ".json")] = true
		}
	}

	for _, t := range dag.Tasks {
		if t.Status == types.TaskCompleted {
			if _, ok := evidenceMap[t.ID]; !ok {
				drifts = append(drifts, DriftEntry{
					Dimension: "task-memory",
					Severity:  "medium",
					Message:   fmt.Sprintf("Task %q marked COMPLETED but no evidence file found", t.ID),
					Source:    t.ID,
					Target:    "evidence file",
				})
			}
		}
	}

	return drifts
}

// DetectAllDrift runs all three drift detection dimensions and returns a
// consolidated DriftReport.
func DetectAllDrift(handoff *core.SpecHandoffPacket, dag *types.TaskDAG, root string) *DriftReport {
	report := &DriftReport{}

	report.SpecPlanDrift = CheckSpecPlanConsistency(handoff, dag)
	report.PlanTaskDrift = CheckPlanTaskConsistency(dag)
	report.TaskMemoryDrift = CheckTaskMemoryConsistency(dag, root)

	report.TotalDrifts = len(report.SpecPlanDrift) + len(report.PlanTaskDrift) + len(report.TaskMemoryDrift)

	for _, d := range report.SpecPlanDrift {
		if d.Severity == "high" {
			report.HasHighSeverity = true
		}
	}
	for _, d := range report.PlanTaskDrift {
		if d.Severity == "high" {
			report.HasHighSeverity = true
		}
	}
	for _, d := range report.TaskMemoryDrift {
		if d.Severity == "high" {
			report.HasHighSeverity = true
		}
	}

	return report
}

// DriftToAdvisoryFlags converts a DriftReport into advisory flags for a GateReport.
func DriftToAdvisoryFlags(report *DriftReport) []types.AdvisoryFlag {
	var flags []types.AdvisoryFlag
	for _, d := range report.SpecPlanDrift {
		flags = append(flags, types.AdvisoryFlag{
			Name:        "Spec-Plan Drift: " + d.Source,
			Severity:    d.Severity,
			Description: d.Message,
		})
	}
	for _, d := range report.PlanTaskDrift {
		flags = append(flags, types.AdvisoryFlag{
			Name:        "Plan-Task Drift: " + d.Source,
			Severity:    d.Severity,
			Description: d.Message,
		})
	}
	for _, d := range report.TaskMemoryDrift {
		flags = append(flags, types.AdvisoryFlag{
			Name:        "Task-Memory Drift: " + d.Source,
			Severity:    d.Severity,
			Description: d.Message,
		})
	}
	return flags
}
