package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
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
		reportPath, _ := cmd.Flags().GetString("report")
		latestReport, _ := cmd.Flags().GetBool("latest-report")
		switch {
		case quality:
			printQualityMetrics(cmd, rt)
		case runID != "":
			if err := printRunStatus(cmd, rt, runID); err != nil {
				return err
			}
		case reportPath != "":
			if err := printGateReport(cmd, reportPath); err != nil {
				return err
			}
		case latestReport:
			path, err := latestGateReportPath(rt)
			if err != nil {
				return err
			}
			if err := printGateReport(cmd, path); err != nil {
				return err
			}
		default:
			cmd.Printf("Status: %s\n", rt.Machine.CurrentState())
		}
		return nil
	}
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show the current project state",
		Long:  "Display the state machine's current state, active tasks, pending decisions, and gate report summaries.",
		Run: func(cmd *cobra.Command, args []string) {
			_ = runStatus(cmd, args)
		},
		RunE: runStatus,
	}
	cmd.Flags().Bool("quality", false, "Show quality tracking metrics")
	cmd.Flags().String("run-id", "", "Show run/attempt status for a run id")
	cmd.Flags().String("report", "", "Inspect a gate verification report JSON file")
	cmd.Flags().Bool("latest-report", false, "Inspect the newest gate verification report in .autoforge/reports")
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

type inspectedGateReport struct {
	Path          string
	ReportID      string
	Result        string
	HardBlocks    int
	Advisories    int
	EvidencePaths []string
}

func latestGateReportPath(rt *Runtime) (string, error) {
	root, err := rt.ProjectRoot()
	if err != nil {
		return "", err
	}
	reportsDir := filepath.Join(root, ".autoforge", "reports")
	entries, err := os.ReadDir(reportsDir)
	if err != nil {
		return "", fmt.Errorf("read reports dir %s: %w", reportsDir, err)
	}
	var latestPath string
	var latestMod int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return "", err
		}
		mod := info.ModTime().UnixNano()
		path := filepath.Join(reportsDir, entry.Name())
		if latestPath == "" || mod > latestMod || (mod == latestMod && path > latestPath) {
			latestPath = path
			latestMod = mod
		}
	}
	if latestPath == "" {
		return "", fmt.Errorf("no JSON gate reports found in %s", reportsDir)
	}
	return latestPath, nil
}

func printGateReport(cmd *cobra.Command, path string) error {
	report, err := inspectGateReport(path)
	if err != nil {
		return err
	}
	cmd.Printf("Report Path: %s\n", report.Path)
	cmd.Printf("Report ID: %s\n", valueOrUnknown(report.ReportID))
	cmd.Printf("Result: %s\n", valueOrUnknown(report.Result))
	cmd.Printf("Hard Blocks: %d\n", report.HardBlocks)
	cmd.Printf("Advisories: %d\n", report.Advisories)
	if len(report.EvidencePaths) == 0 {
		cmd.Println("Evidence Paths: none")
		return nil
	}
	cmd.Println("Evidence Paths:")
	for _, p := range report.EvidencePaths {
		cmd.Printf("  - %s\n", p)
	}
	return nil
}

func inspectGateReport(path string) (*inspectedGateReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read gate report %s: %w", path, err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse gate report %s: %w", path, err)
	}
	out := &inspectedGateReport{Path: path}
	out.ReportID = firstString(raw, "report_id", "id")
	out.Result = normalizeReportResult(firstNonNil(raw, "gate_result", "result"))
	out.HardBlocks = len(arrayValue(raw["hard_blocks"]))
	out.Advisories = len(arrayValue(raw["advisory_flags"]))
	out.EvidencePaths = collectEvidencePaths(raw)
	return out, nil
}

func firstNonNil(raw map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := raw[key]; ok && value != nil {
			return value
		}
	}
	return nil
}

func normalizeReportResult(v any) string {
	switch value := v.(type) {
	case string:
		return value
	case float64:
		return types.GateResult(int(value)).String()
	case int:
		return types.GateResult(value).String()
	case json.Number:
		i, err := strconv.Atoi(value.String())
		if err == nil {
			return types.GateResult(i).String()
		}
	}
	return ""
}

func firstString(raw map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := raw[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

func arrayValue(v any) []any {
	arr, _ := v.([]any)
	return arr
}

func collectEvidencePaths(raw map[string]any) []string {
	seen := map[string]bool{}
	var paths []string
	add := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		paths = append(paths, path)
	}
	for _, key := range []string{"evidence_path", "evidence_dir"} {
		if value, ok := raw[key].(string); ok {
			add(value)
		}
	}
	for _, key := range []string{"evidence", "evidence_paths", "evidence_refs"} {
		for _, item := range arrayValue(raw[key]) {
			switch v := item.(type) {
			case string:
				add(v)
			case map[string]any:
				add(firstString(v, "path", "uri", "evidence"))
			}
		}
	}
	for _, item := range arrayValue(raw["hard_blocks"]) {
		if block, ok := item.(map[string]any); ok {
			add(firstString(block, "evidence", "evidence_path"))
		}
	}
	sort.Strings(paths)
	return paths
}

func valueOrUnknown(value string) string {
	if value == "" {
		return "unknown"
	}
	return value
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
