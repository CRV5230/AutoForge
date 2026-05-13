package cli

import (
	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/spf13/cobra"
)

// NewStatusCmd creates the "autoforge status" cobra command.
func NewStatusCmd(rt *Runtime) *cobra.Command {
	runStatus := func(cmd *cobra.Command, args []string) error {
		if cmd.HasParent() {
			if err := rt.BindProjectRuntime(false); err != nil {
				return err
			}
		}
		quality, _ := cmd.Flags().GetBool("quality")
		if quality {
			printQualityMetrics(cmd, rt)
		} else {
			cmd.Printf("Status: %s\n", rt.Machine.CurrentState())
		}
		return nil
	}
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show the current project state",
		Long:  "Display the state machine's current state, active tasks, and pending decisions.",
		Run: func(cmd *cobra.Command, args []string) {
			_ = runStatus(cmd, args)
		},
		RunE: runStatus,
	}
	cmd.Flags().Bool("quality", false, "Show quality tracking metrics")
	return cmd
}

func printQualityMetrics(cmd *cobra.Command, rt *Runtime) {
	s, ok := rt.ConfirmSurface.(*confirm.Surface)
	if !ok || s.Tracker == nil {
		cmd.Println("Quality tracking not enabled")
		return
	}

	m := s.Tracker.Compute()
	total := s.Tracker.TotalDecisions()
	if total == 0 {
		cmd.Println("No decisions recorded yet")
		return
	}

	cmd.Printf("Quality Metrics (%d decisions):\n", total)
	cmd.Printf("  Regret Rate:         %.0f%%\n", m.RegretRate*100)
	cmd.Printf("  Surprise Rate:       %.0f%%\n", m.SurpriseRate*100)
	cmd.Printf("  Intervention Rate:   %.0f%%\n", m.InterventionRate*100)
	cmd.Printf("  Audit Pass Rate:     %.0f%%\n", m.AuditPassRate*100)
	cmd.Printf("  Avg Decision Latency: %v\n", m.AvgLatencyLowRisk+m.AvgLatencyHighRisk)

	if !s.Tracker.IsHealthy() {
		cmd.Println("  WARNING: Unhealthy patterns detected")
	}
	for _, w := range s.Tracker.WarningSignals() {
		cmd.Printf("  %s\n", w)
	}

}
