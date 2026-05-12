package cli

import (
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/spf13/cobra"
)

// NewPlanCmd creates the "autoforge plan" cobra command.
func NewPlanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "plan",
		Short: "Generate a task DAG from the spec",
		Long:  "Build a dependency-first task DAG from the current SpecHandoffPacket.",
		Run: func(cmd *cobra.Command, args []string) {
			engine := spec.NewInterviewEngine()
			handoff, err := engine.HandoffPacket()
			if err != nil || handoff == nil || len(handoff.Modules) == 0 {
				cmd.Println("No spec handoff available. Run 'autoforge interview' first.")
				return
			}
			builder := plan.NewDAGBuilder()
			dag, err := builder.BuildDAG(handoff)
			if err != nil {
				cmd.Printf("Plan build failed: %v\n", err)
				return
			}
			cmd.Printf("Plan built: %d tasks\n", len(dag.Tasks))
			for _, t := range dag.Tasks {
				cmd.Printf("  %s: %s [risk: %s]\n", t.ID, t.Intent, t.RiskLevel)
			}
			frontier, err := builder.ActiveFrontier(dag)
			if err == nil {
				cmd.Printf("Active frontier: %d tasks\n", len(frontier))
			}
			report := plan.PlanReadinessGate(dag, handoff)
			cmd.Printf("Plan Readiness Gate: %s\n", report.Result)
		},
	}
}
