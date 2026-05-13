package cli

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

func buildCLIGateReportEnvelope(cmd *cobra.Command, report *types.GateReport, machineState string) (*types.GateReportEnvelope, error) {
	reportID, err := generateCLIReportID()
	if err != nil {
		return nil, err
	}
	if machineState == "" {
		machineState = "UNKNOWN"
	}
	return verify.BuildGateReportEnvelope(report, verify.ReportMetadata{
		ReportID:            reportID,
		MachineState:        machineState,
		Timestamp:           time.Now().UTC(),
		SourceEvidencePaths: collectGateEvidencePaths(report),
		Invocation: types.GateInvocation{
			Command: commandName(cmd),
			Args:    commandArgs(cmd),
			CWD:     commandCWD(),
		},
	})
}

func writeGateReportEnvelope(path string, envelope *types.GateReportEnvelope) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report file: %w", err)
	}
	defer f.Close()
	return encodeGateReportEnvelope(f, envelope)
}

func encodeGateReportEnvelope(w io.Writer, envelope *types.GateReportEnvelope) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(envelope)
}

func collectGateEvidencePaths(report *types.GateReport) []string {
	if report == nil {
		return nil
	}
	paths := make([]string, 0, len(report.HardBlocks))
	for _, hb := range report.HardBlocks {
		if hb.Evidence != "" {
			paths = append(paths, hb.Evidence)
		}
	}
	return paths
}

func commandName(cmd *cobra.Command) string {
	if cmd == nil || cmd.Name() == "" {
		return "unknown"
	}
	return cmd.Name()
}

func commandArgs(cmd *cobra.Command) []string {
	if cmd == nil {
		return nil
	}
	return append([]string(nil), cmd.Flags().Args()...)
}

func commandCWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return cwd
}

func generateCLIReportID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate report id: %w", err)
	}
	return "gate-" + hex.EncodeToString(b), nil
}
