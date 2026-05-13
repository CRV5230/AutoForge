package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewPlanCmd creates the "autoforge plan" cobra command.
func NewPlanCmd(rt *Runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "plan",
		Short: "Generate a task DAG from the spec",
		Long:  "Build a dependency-first task DAG from the current SpecHandoffPacket.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.HasParent() {
				if err := rt.BindProjectRuntime(true); err != nil {
					return err
				}
			}
			specPath, err := rt.SpecPath()
			if err != nil {
				return err
			}
			planPath, err := rt.PlanPath()
			if err != nil {
				return err
			}
			handoff, err := rt.SpecEngine.HandoffPacket()
			if err != nil || handoff == nil || len(handoff.Modules) == 0 {
				// Fallback: try to load spec from file.
				data, readErr := os.ReadFile(specPath)
				if readErr != nil {
					cmd.Println("No spec handoff available. Run 'autoforge interview' first.")
					return fmt.Errorf("no spec handoff available — run 'autoforge interview' first")
				}
				handoff = &core.SpecHandoffPacket{}
				if err := json.Unmarshal(data, handoff); err != nil {
					cmd.Println("No spec handoff available. Run 'autoforge interview' first.")
					return fmt.Errorf("no spec handoff available — run 'autoforge interview' first")
				}
				if len(handoff.Modules) == 0 {
					cmd.Println("No spec handoff available. Run 'autoforge interview' first.")
					return fmt.Errorf("no spec handoff available — run 'autoforge interview' first")
				}
			}
			dag, err := rt.PlanEngine.BuildDAG(handoff)
			if err != nil {
				cmd.PrintErrf("Plan build failed: %v\n", err)
				return fmt.Errorf("plan build failed: %w", err)
			}
			if dag == nil || len(dag.Tasks) == 0 {
				cmd.Println("No DAG produced — check spec modules and acceptance criteria.")
				return fmt.Errorf("no DAG produced — check spec modules and acceptance criteria")
			}
			cmd.Printf("Plan built: %d tasks\n", len(dag.Tasks))
			for _, t := range dag.Tasks {
				cmd.Printf("  %s: %s [risk: %s]\n", t.ID, t.Intent, t.RiskLevel)
			}
			frontier := dag.ActiveFrontier(nil)
			cmd.Printf("Active frontier: %d tasks\n", len(frontier))
			report := plan.PlanReadinessGate(dag, handoff)
			cmd.Printf("Plan Readiness Gate: %s\n", report.Result)
			if report.Result != types.GateVERIFIED {
				return fmt.Errorf("plan readiness gate FAILED")
			}

			// Persist plan snapshot.
			if err := os.MkdirAll(filepath.Dir(planPath), 0755); err != nil {
				return fmt.Errorf("create .autoforge dir: %w", err)
			}
			data, err := json.MarshalIndent(dag, "", "  ")
			if err != nil {
				return fmt.Errorf("marshal plan: %w", err)
			}
			if err := os.WriteFile(planPath, data, 0644); err != nil {
				return fmt.Errorf("write plan.json: %w", err)
			}
			cmd.Printf("Plan persisted to %s\n", planPath)
			return nil
		},
	}
}
