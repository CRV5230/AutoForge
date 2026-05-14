package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewReleaseCmd creates product-native release evidence and decision commands.
func NewReleaseCmd(rt *Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "release",
		Short: "Record and inspect AutoForge-native release evidence",
		Long: `Record provider-neutral release evidence references, explicit human
release decisions, and release readiness reports under .autoforge.

AutoForge release commands do not read development harness directories, call
GitHub APIs, tag, publish, deploy, or infer release approval from green tests.`,
	}
	cmd.AddCommand(newReleaseEvidenceCmd(rt))
	cmd.AddCommand(newReleaseDecideCmd(rt))
	cmd.AddCommand(newReleaseStatusCmd(rt))
	return cmd
}

func newReleaseEvidenceCmd(rt *Runtime) *cobra.Command {
	var kind, refPath, url, note, id string
	cmd := &cobra.Command{
		Use:   "evidence",
		Short: "Record a release evidence reference",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rt.BindProjectRuntime(true); err != nil {
				return err
			}
			if strings.TrimSpace(kind) == "" {
				return fmt.Errorf("--kind is required")
			}
			if strings.TrimSpace(refPath) == "" && strings.TrimSpace(url) == "" {
				return fmt.Errorf("one of --path or --url is required")
			}
			if strings.TrimSpace(id) == "" {
				generated, err := generateCLIReportID()
				if err != nil {
					return err
				}
				id = strings.TrimPrefix(generated, "gate-")
			}
			now := time.Now().UTC()
			ref := types.ReleaseEvidenceRef{
				ID:         id,
				Kind:       kind,
				Path:       refPath,
				URL:        url,
				Note:       note,
				RecordedAt: now,
			}
			if err := appendReleaseEvent(rt, types.EventReleaseEvidenceRecorded, ref); err != nil {
				return err
			}
			bundle, err := loadReleaseBundle(rt)
			if err != nil {
				return err
			}
			bundle.Evidence = append(bundle.Evidence, ref)
			bundle.UpdatedAt = now
			if err := writeReleaseBundle(rt, bundle); err != nil {
				return err
			}
			cmd.Printf("Release evidence recorded: id=%s kind=%s\n", ref.ID, ref.Kind)
			return nil
		},
	}
	cmd.Flags().StringVar(&kind, "kind", "", "evidence kind (ci, vuln, smoke, review, report, other)")
	cmd.Flags().StringVar(&refPath, "path", "", "local evidence path")
	cmd.Flags().StringVar(&url, "url", "", "external evidence URL/reference")
	cmd.Flags().StringVar(&note, "note", "", "operator note")
	cmd.Flags().StringVar(&id, "id", "", "stable evidence id (generated when omitted)")
	return cmd
}

func newReleaseDecideCmd(rt *Runtime) *cobra.Command {
	var decision, reviewer, note string
	var evidence []string
	cmd := &cobra.Command{
		Use:   "decide",
		Short: "Record an explicit human release decision",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rt.BindProjectRuntime(true); err != nil {
				return err
			}
			value, err := parseReleaseDecision(decision)
			if err != nil {
				return err
			}
			now := time.Now().UTC()
			d := types.ReleaseDecision{
				Decision:   value,
				Reviewer:   reviewer,
				Evidence:   evidence,
				Note:       note,
				RecordedAt: now,
			}
			if err := appendReleaseEvent(rt, types.EventReleaseDecisionRecorded, d); err != nil {
				return err
			}
			bundle, err := loadReleaseBundle(rt)
			if err != nil {
				return err
			}
			bundle.Decision = &d
			bundle.UpdatedAt = now
			if err := writeReleaseBundle(rt, bundle); err != nil {
				return err
			}
			cmd.Printf("Release decision recorded: %s\n", d.Decision)
			return nil
		},
	}
	cmd.Flags().StringVar(&decision, "decision", "", "human decision: pending, approved, approved-with-risks, rejected")
	cmd.Flags().StringVar(&reviewer, "reviewer", "", "human reviewer/approver")
	cmd.Flags().StringArrayVar(&evidence, "evidence", nil, "evidence id/path/url reviewed by the human decision maker")
	cmd.Flags().StringVar(&note, "note", "", "operator note")
	return cmd
}

func newReleaseStatusCmd(rt *Runtime) *cobra.Command {
	var reportPath string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Inspect release readiness",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rt.BindProjectRuntime(reportPath != ""); err != nil {
				return err
			}
			state, err := releaseStateFromEvents(rt)
			if err != nil {
				return err
			}
			verdict, missing := releaseReadiness(state)
			cmd.Printf("Release Readiness: %s\n", verdict)
			cmd.Printf("Evidence Refs: %d\n", len(state.Evidence))
			if state.Decision == nil {
				cmd.Println("Human Decision: missing")
			} else {
				cmd.Printf("Human Decision: %s\n", state.Decision.Decision)
				if state.Decision.Reviewer != "" {
					cmd.Printf("Reviewer: %s\n", state.Decision.Reviewer)
				}
			}
			if len(missing) > 0 {
				cmd.Println("Missing:")
				for _, item := range missing {
					cmd.Printf("  - %s\n", item)
				}
			}
			if reportPath != "" {
				report := buildReleaseReadinessReport(cmd, verdict, missing, state)
				if err := writeReleaseReadinessReport(reportPath, report); err != nil {
					return err
				}
				cmd.Printf("Report Path: %s\n", reportPath)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&reportPath, "report", "", "write release readiness report JSON to path")
	return cmd
}

func parseReleaseDecision(value string) (types.ReleaseDecisionValue, error) {
	switch types.ReleaseDecisionValue(strings.TrimSpace(value)) {
	case types.ReleaseDecisionPending:
		return types.ReleaseDecisionPending, nil
	case types.ReleaseDecisionApproved:
		return types.ReleaseDecisionApproved, nil
	case types.ReleaseDecisionApprovedWithRisks:
		return types.ReleaseDecisionApprovedWithRisks, nil
	case types.ReleaseDecisionRejected:
		return types.ReleaseDecisionRejected, nil
	default:
		return "", fmt.Errorf("--decision must be one of pending, approved, approved-with-risks, rejected")
	}
}

func loadReleaseBundle(rt *Runtime) (*types.ReleaseEvidenceBundle, error) {
	path, err := releaseBundlePath(rt)
	if err != nil {
		return nil, err
	}
	bundle := &types.ReleaseEvidenceBundle{SchemaVersion: types.ReleaseEvidenceSchemaVersion}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return bundle, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read release evidence bundle: %w", err)
	}
	if err := json.Unmarshal(data, bundle); err != nil {
		return nil, fmt.Errorf("parse release evidence bundle: %w", err)
	}
	if bundle.SchemaVersion == "" {
		bundle.SchemaVersion = types.ReleaseEvidenceSchemaVersion
	}
	return bundle, nil
}

func writeReleaseBundle(rt *Runtime, bundle *types.ReleaseEvidenceBundle) error {
	path, err := releaseBundlePath(rt)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create release directory: %w", err)
	}
	data, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return fmt.Errorf("encode release evidence bundle: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write release evidence bundle: %w", err)
	}
	return nil
}

func releaseBundlePath(rt *Runtime) (string, error) {
	dir, err := rt.AutoforgeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "release", "evidence.json"), nil
}

func appendReleaseEvent(rt *Runtime, eventType types.EventType, payload any) error {
	if rt.EventLog == nil {
		return nil
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode release event payload: %w", err)
	}
	id, err := generateCLIEventID()
	if err != nil {
		return err
	}
	return rt.EventLog.Append(types.EventLogEntry{
		EventID:   id,
		EventType: eventType,
		Timestamp: time.Now(),
		Payload:   data,
	})
}

type releaseState struct {
	Evidence  []types.ReleaseEvidenceRef
	Decision  *types.ReleaseDecision
	EventRefs []types.GateEvidenceRef
}

func releaseStateFromEvents(rt *Runtime) (*releaseState, error) {
	state := &releaseState{}
	if rt.EventLog != nil {
		entries, err := rt.EventLog.Replay("")
		if err != nil {
			return nil, fmt.Errorf("replay release events: %w", err)
		}
		for _, entry := range entries {
			switch entry.EventType {
			case types.EventReleaseEvidenceRecorded:
				var ref types.ReleaseEvidenceRef
				if err := json.Unmarshal(entry.Payload, &ref); err != nil {
					return nil, fmt.Errorf("parse release evidence event %s: %w", entry.EventID, err)
				}
				state.Evidence = append(state.Evidence, ref)
				state.EventRefs = append(state.EventRefs, types.GateEvidenceRef{Kind: "event_log", ID: entry.EventID})
			case types.EventReleaseDecisionRecorded:
				var decision types.ReleaseDecision
				if err := json.Unmarshal(entry.Payload, &decision); err != nil {
					return nil, fmt.Errorf("parse release decision event %s: %w", entry.EventID, err)
				}
				state.Decision = &decision
				state.EventRefs = append(state.EventRefs, types.GateEvidenceRef{Kind: "event_log", ID: entry.EventID})
			}
		}
	}
	if len(state.Evidence) == 0 && state.Decision == nil {
		bundle, err := loadReleaseBundle(rt)
		if err != nil {
			if os.IsNotExist(err) {
				return state, nil
			}
			return nil, err
		}
		state.Evidence = append(state.Evidence, bundle.Evidence...)
		state.Decision = bundle.Decision
	}
	return state, nil
}

func releaseReadiness(state *releaseState) (types.ReleaseReadinessVerdict, []string) {
	var missing []string
	if state == nil || len(state.Evidence) == 0 {
		missing = append(missing, "release evidence")
	}
	if state == nil || state.Decision == nil || state.Decision.Decision == types.ReleaseDecisionPending {
		missing = append(missing, "human release decision")
		return types.ReleaseReadinessRequiresHuman, missing
	}
	switch state.Decision.Decision {
	case types.ReleaseDecisionRejected:
		return types.ReleaseReadinessNotReady, missing
	case types.ReleaseDecisionApprovedWithRisks:
		if len(missing) > 0 {
			return types.ReleaseReadinessRequiresHuman, missing
		}
		return types.ReleaseReadinessReadyWithRisks, nil
	case types.ReleaseDecisionApproved:
		if len(missing) > 0 {
			return types.ReleaseReadinessRequiresHuman, missing
		}
		return types.ReleaseReadinessReady, nil
	default:
		missing = append(missing, "recognized human release decision")
		return types.ReleaseReadinessRequiresHuman, missing
	}
}

func buildReleaseReadinessReport(cmd *cobra.Command, verdict types.ReleaseReadinessVerdict, missing []string, state *releaseState) *types.ReleaseReadinessReport {
	reportID, err := generateCLIReportID()
	if err != nil {
		reportID = "release-unknown"
	} else {
		reportID = strings.Replace(reportID, "gate-", "release-", 1)
	}
	return &types.ReleaseReadinessReport{
		SchemaVersion: types.ReleaseReadinessSchemaVersion,
		ReportID:      reportID,
		Timestamp:     time.Now().UTC(),
		Verdict:       verdict,
		Decision:      state.Decision,
		Evidence:      state.Evidence,
		Missing:       missing,
		EventRefs:     state.EventRefs,
		Invocation:    buildGateInvocation(cmd),
	}
}

func writeReleaseReadinessReport(path string, report *types.ReleaseReadinessReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create release report directory: %w", err)
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode release readiness report: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write release readiness report: %w", err)
	}
	return nil
}
