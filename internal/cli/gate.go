package cli

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewGateCmd creates the "autoforge gate" cobra command.
func NewGateCmd(rt *Runtime) *cobra.Command {
	var reportPath string
	var noLog bool
	cmd := &cobra.Command{
		Use:   "gate",
		Short: "Evaluate and display a gate summary",
		Long:  "Run gate checks and display a 5-line DecisionCard summary for the current state.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.HasParent() {
				if err := rt.BindProjectRuntime(false); err != nil {
					return err
				}
			}
			root, err := rt.ProjectRoot()
			if err != nil {
				return err
			}
			evidenceDir, err := rt.EvidenceDir()
			if err != nil {
				return err
			}
			handoff, dag, err := rt.LoadGateContext()
			if err != nil {
				return err
			}
			g := &verify.Gateway{RootDir: root, EvidenceDir: evidenceDir}
			report := g.RunChecks(handoff, dag)
			linkage := gateResultEventLinkage{}
			if reportPath != "" {
				envelope, err := buildCLIGateReportEnvelope(cmd, report, rt.Machine.CurrentState().String())
				if err != nil {
					return err
				}
				if err := writeGateReportEnvelope(reportPath, envelope); err != nil {
					return err
				}
				linkage.ReportID = envelope.ReportID
				linkage.ReportPath = reportPath
			}
			if rt.EventLog != nil && !noLog {
				if err := appendGateResultEventWithLinkage(rt.EventLog, report, evidenceDir, linkage); err != nil {
					return err
				}
			}
			card := confirm.RenderCard(*report, rt.Machine.CurrentState())
			cmd.Println(card.Gate)
			cmd.Println(card.Changed)
			cmd.Println(card.NeedsReview)
			cmd.Println(card.Risk)
			cmd.Println(card.Decision)
			return nil
		},
	}
	cmd.Flags().StringVar(&reportPath, "report", "", "write machine-readable gate report JSON to path")
	cmd.Flags().BoolVar(&noLog, "no-log", false, "evaluate gate without appending a gate-result event")
	return cmd
}

func generateCLIEventID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type gateResultEventLinkage struct {
	ReportID   string
	ReportPath string
}

func appendGateResultEvent(log interface {
	Append(types.EventLogEntry) error
}, report *types.GateReport, evidenceDir string) error {
	return appendGateResultEventWithLinkage(log, report, evidenceDir, gateResultEventLinkage{})
}

func appendGateResultEventWithLinkage(log interface {
	Append(types.EventLogEntry) error
}, report *types.GateReport, evidenceDir string, linkage gateResultEventLinkage) error {
	evidence := make([]string, 0, len(report.HardBlocks))
	for _, hb := range report.HardBlocks {
		if hb.Evidence != "" {
			evidence = append(evidence, hb.Evidence)
		}
	}
	payloadFields := map[string]any{
		"result":         report.Result.String(),
		"evidence_dir":   evidenceDir,
		"evidence":       evidence,
		"drift_detected": report.DriftDetected,
	}
	if linkage.ReportID != "" {
		payloadFields["report_id"] = linkage.ReportID
	}
	if linkage.ReportPath != "" {
		payloadFields["report_path"] = linkage.ReportPath
	}
	payload, err := json.Marshal(payloadFields)
	if err != nil {
		return err
	}
	id, err := generateCLIEventID()
	if err != nil {
		return err
	}
	return log.Append(types.EventLogEntry{
		EventID:   id,
		EventType: types.EventGateResult,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}
