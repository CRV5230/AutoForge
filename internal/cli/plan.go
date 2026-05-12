package cli

import (
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/spf13/cobra"
)

// NewPlanCmd creates the "autoforge plan" cobra command.
func NewPlanCmd(rt *Runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "plan",
		Short: "Generate a task DAG from the spec",
		Long:  "Build a dependency-first task DAG from the current SpecHandoffPacket.",
		Run: func(cmd *cobra.Command, args []string) {
			handoff, err := rt.SpecEngine.HandoffPacket()
			if err != nil || handoff == nil || len(handoff.Modules) == 0 {
				cmd.Println("No spec handoff available. Run 'autoforge interview' first.")
				return
			}
			dag, err := rt.PlanEngine.BuildDAG(handoff)
			if err != nil {
				cmd.Printf("Plan build failed: %v\n", err)
				return
			}
			if dag == nil || len(dag.Tasks) == 0 {
				cmd.Println("No DAG produced — check spec modules and acceptance criteria.")
				return
			}
			cmd.Printf("Plan built: %d tasks\n", len(dag.Tasks))
			for _, t := range dag.Tasks {
				cmd.Printf("  %s: %s [risk: %s]\n", t.ID, t.Intent, t.RiskLevel)
			}
			frontier, err := rt.PlanEngine.ActiveFrontier(dag)
			if err == nil {
				cmd.Printf("Active frontier: %d tasks\n", len(frontier))
			}
			report := plan.PlanReadinessGate(dag, handoff)
			cmd.Printf("Plan Readiness Gate: %s\n", report.Result)
		},
	}
}
