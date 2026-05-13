package cli

import (
	"fmt"
	"os"
	"sort"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/memory"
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
		runID, _ := cmd.Flags().GetString("run-id")
		if quality {
			printQualityMetrics(cmd, rt)
		} else if runID != "" {
			if err := printRunStatus(cmd, rt, runID); err != nil {
				return err
			}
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
	cmd.Flags().String("run-id", "", "Show run/attempt status for a run id")
	return cmd
}

func printRunStatus(cmd *cobra.Command, rt *Runtime, runID string) error {
	runsDir, err := rt.RunsDir()
	if err != nil {
		return err
	}
	store := memory.NewRunStore(runsDir)
	run, err := store.LoadRun(runID)
	if err != nil {
		if os.IsNotExist(err) && rt.EventLog != nil {
			entries, replayErr := rt.EventLog.Replay("")
			if replayErr != nil {
				return fmt.Errorf("rebuild run %s from event log: %w", runID, replayErr)
			}
			run, err = store.RebuildFromEvents(runID, entries)
			if err == nil && run.StartedAt.IsZero() {
				return fmt.Errorf("run %s not found", runID)
			}
		}
		if err != nil {
			return fmt.Errorf("load run %s: %w", runID, err)
		}
	}

	cmd.Printf("Run ID: %s\n", run.RunID)
	cmd.Printf("Run Status: %s\n", run.Status)
	cmd.Printf("Machine Status: %s\n", rt.Machine.CurrentState())
	cmd.Printf("Attempts: %d\n", len(run.Attempts))
	counts := map[string]int{}
	var ids []string
	for id, attempt := range run.Attempts {
		counts[string(attempt.Status)]++
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, status := range []string{"started", "completed", "failed", "timed_out", "interrupted", "blocked"} {
		if counts[status] > 0 {
			cmd.Printf("  %s: %d\n", status, counts[status])
		}
	}
	stale := memory.StaleAttempts(run)
	if len(stale) > 0 {
		cmd.Printf("Stale Attempts: %d\n", len(stale))
		for _, attempt := range stale {
			cmd.Printf("  - task=%s attempt=%s status=%s evidence=%s\n", attempt.TaskID, attempt.AttemptID, attempt.Status, attempt.EvidencePath)
		}
		cmd.Println("Recovery: blocked by default; rerun with --stale-policy=retry to create a new attempt")
	}
	for _, id := range ids {
		attempt := run.Attempts[id]
		cmd.Printf("Attempt %s: task=%s status=%s mode=%s evidence=%s\n",
			attempt.AttemptID, attempt.TaskID, attempt.Status, attempt.Mode, attempt.EvidencePath)
		if attempt.ErrorClass != "" || attempt.ErrorMessage != "" {
			cmd.Printf("  error_class=%s error=%s\n", attempt.ErrorClass, attempt.ErrorMessage)
		}
	}
	return nil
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
